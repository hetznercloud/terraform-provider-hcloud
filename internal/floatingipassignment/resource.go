package floatingipassignment

import (
	"context"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/hcloudutil"
)

const ResourceType = "hcloud_floating_ip_assignment"

var _ resource.Resource = (*Resource)(nil)
var _ resource.ResourceWithConfigure = (*Resource)(nil)

var _ resource.ResourceWithImportState = (*Resource)(nil)

type Resource struct {
	client *hcloud.Client
}

func NewResource() resource.Resource {
	return &Resource{}
}

func (r *Resource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = ResourceType
}

func (r *Resource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	var newDiags diag.Diagnostics

	r.client, newDiags = hcloudutil.ConfigureClient(req.ProviderData)
	resp.Diagnostics.Append(newDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *Resource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema.MarkdownDescription = util.MarkdownDescription(`
Provides a Hetzner Cloud Floating IP Assignment resource.

See the [Floating IP API documentation](https://docs.hetzner.cloud/reference/cloud#tag/floating-ips) for more details.
`)

	resp.Schema.Attributes = map[string]schema.Attribute{
		"id": schema.StringAttribute{
			MarkdownDescription: "ID of the Floating IP Assignment.",
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"floating_ip_id": schema.Int64Attribute{
			MarkdownDescription: "ID of the Floating IP.",
			Required:            true,
			PlanModifiers: []planmodifier.Int64{
				int64planmodifier.RequiresReplace(),
			},
		},
		"server_id": schema.Int64Attribute{
			MarkdownDescription: "ID of the Server the Floating IP is assigned to.",
			Required:            true,
		},
	}
}

func (r *Resource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data model

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	floatingIP := &hcloud.FloatingIP{ID: data.FloatingIPID.ValueInt64()}
	serverID := &hcloud.Server{ID: data.ServerID.ValueInt64()}

	action, _, err := r.client.FloatingIP.Assign(ctx, floatingIP, serverID)
	if err != nil {
		resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
		return
	}

	resp.Diagnostics.Append(hcloudutil.SettleActions(ctx, &r.client.Action, action)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Since a floating ip can only be assigned to one server
	// we can use the floating ip id as id in state
	data.ID = types.StringValue(strconv.FormatInt(data.FloatingIPID.ValueInt64(), 10))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *Resource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data model

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	dataID, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse ID attribute", err.Error())
		return
	}

	floatingIP, _, err := r.client.FloatingIP.GetByID(ctx, dataID)
	if err != nil {
		resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
		return
	}

	if floatingIP == nil || floatingIP.Server == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(data.FromAPI(ctx, floatingIP)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *Resource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, plan model

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// On failure, keep the prior state rather than the plan.
	resp.State.Raw = req.State.Raw.Copy()

	floatingIP := &hcloud.FloatingIP{ID: data.FloatingIPID.ValueInt64()}
	server := &hcloud.Server{ID: plan.ServerID.ValueInt64()}

	if !plan.ServerID.IsUnknown() && !plan.ServerID.Equal(data.ServerID) {
		if plan.ServerID.ValueInt64() == 0 {
			action, _, err := r.client.FloatingIP.Unassign(ctx, floatingIP)
			if err != nil {
				resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
				return
			}

			resp.Diagnostics.Append(hcloudutil.SettleActions(ctx, &r.client.Action, action)...)
			if resp.Diagnostics.HasError() {
				return
			}
		} else {
			action, _, err := r.client.FloatingIP.Assign(ctx, floatingIP, server)
			if err != nil {
				resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
				return
			}

			resp.Diagnostics.Append(hcloudutil.SettleActions(ctx, &r.client.Action, action)...)
			if resp.Diagnostics.HasError() {
				return
			}
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *Resource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data model

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !data.ServerID.IsNull() {
		action, _, err := r.client.FloatingIP.Unassign(ctx, &hcloud.FloatingIP{ID: data.FloatingIPID.ValueInt64()})
		if err != nil {
			if hcloud.IsError(err, hcloud.ErrorCodeNotFound) {
				// Floating IP was already deleted
				return
			}

			resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
			return
		}

		resp.Diagnostics.Append(hcloudutil.SettleActions(ctx, &r.client.Action, action)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
}

func (r *Resource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.Append(util.InvalidImportID("$FLOATING_IP_ID", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("floating_ip_id"), id)...)
}
