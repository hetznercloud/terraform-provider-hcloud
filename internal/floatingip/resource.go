package floatingip

import (
	"context"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework-validators/resourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/hcloudutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/resourceutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/validateutil"
)

const ResourceType = "hcloud_floating_ip"

var _ resource.Resource = (*Resource)(nil)
var _ resource.ResourceWithConfigure = (*Resource)(nil)
var _ resource.ResourceWithConfigValidators = (*Resource)(nil)
var _ resource.ResourceWithModifyPlan = (*Resource)(nil)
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
Provides a Hetzner Cloud Floating IP resource.

See the [Floating IP API documentation](https://docs.hetzner.cloud/reference/cloud#tag/floating-ips) for more details.
`)

	resp.Schema.Attributes = map[string]schema.Attribute{
		"id": schema.Int64Attribute{
			MarkdownDescription: "ID of the Floating IP.",
			Computed:            true,
			PlanModifiers: []planmodifier.Int64{
				int64planmodifier.UseStateForUnknown(),
			},
		},
		"name": schema.StringAttribute{
			MarkdownDescription: "Name of the Floating IP.",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"description": schema.StringAttribute{
			MarkdownDescription: "Description of the Floating IP.",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"type": schema.StringAttribute{
			MarkdownDescription: "Type of the Floating IP (`ipv4` or `ipv6`).",
			Required:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
		"home_location": schema.StringAttribute{
			MarkdownDescription: "Name of the Location for the Floating IP (routing is optimized for that location). Optional if `server_id` attribute is passed. See the [Hetzner Docs](https://docs.hetzner.com/cloud/general/locations/#what-locations-are-there) for more details about locations.",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
				stringplanmodifier.RequiresReplace(),
			},
		},
		"labels": resourceutil.LabelsSchema(),
		"delete_protection": schema.BoolAttribute{
			MarkdownDescription: "Whether delete protection is enabled.",
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
		},
		"ip_address": schema.StringAttribute{
			MarkdownDescription: "IP address of the Floating IP.",
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"ip_network": schema.StringAttribute{
			MarkdownDescription: "IP network of the Floating IP for IPv6 addresses. Only set if `type` is `ipv6`.",
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"server_id": schema.Int64Attribute{
			MarkdownDescription: "ID of the Server the Floating IP should be assigned to. Optional if the `home_location` attribute is passed.",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Int64{
				int64planmodifier.UseStateForUnknown(),
			},
			Validators: []validator.Int64{
				validateutil.IsZeroDeprecated(
					"Using 0 to unassign the Floating IP is deprecated and will be removed in the next major release. " +
						"Remove the attribute or set it to null instead.",
				),
			},
		},
	}
}

func (r *Resource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{
		resourcevalidator.AtLeastOneOf(
			path.MatchRoot("home_location"),
			path.MatchRoot("server_id"),
		),
	}
}

func (r *Resource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data model

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	opts := hcloud.FloatingIPCreateOpts{
		Type: hcloud.FloatingIPType(data.Type.ValueString()),
	}

	if !data.Name.IsUnknown() && !data.Name.IsNull() {
		opts.Name = data.Name.ValueStringPointer()
	}
	if !data.Description.IsUnknown() && !data.Description.IsNull() {
		opts.Description = data.Description.ValueStringPointer()
	}
	if !data.HomeLocation.IsUnknown() && !data.HomeLocation.IsNull() {
		opts.HomeLocation = &hcloud.Location{Name: data.HomeLocation.ValueString()}
	}
	if !data.ServerID.IsUnknown() && !data.ServerID.IsNull() {
		opts.Server = &hcloud.Server{ID: data.ServerID.ValueInt64()}
	}
	if isZero(data.ServerID) {
		opts.Server = nil
	}

	resp.Diagnostics.Append(hcloudutil.TerraformLabelsToHCloud(ctx, data.Labels, &opts.Labels)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Create in API
	result, _, err := r.client.FloatingIP.Create(ctx, opts)
	if err != nil {
		resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
		return
	}

	// Make sure to save the ID immediately so we can recover if the process stops after
	// this call. Terraform marks the resource as "tainted", so it can be deleted and no
	// surprise "duplicate resource" errors happen.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.Int64Value(result.FloatingIP.ID))...)

	resp.Diagnostics.Append(hcloudutil.SettleActions(ctx, &r.client.Action, result.Action)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !data.DeleteProtection.IsUnknown() && !data.DeleteProtection.IsNull() && data.DeleteProtection.ValueBool() {
		action, _, err := r.client.FloatingIP.ChangeProtection(ctx, result.FloatingIP, hcloud.FloatingIPChangeProtectionOpts{
			Delete: data.DeleteProtection.ValueBoolPointer(),
		})
		if err != nil {
			resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
			return
		}

		resp.Diagnostics.Append(hcloudutil.SettleActions(ctx, &r.client.Action, action)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	// Fetch fresh data from the API
	in, _, err := r.client.FloatingIP.GetByID(ctx, result.FloatingIP.ID)
	if err != nil {
		resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
		return
	}

	prior := data.ServerID

	resp.Diagnostics.Append(data.FromAPI(ctx, in)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Keep a configured `server_id = 0` since the API returns no server when none is assigned.
	data.ServerID = serverIDFromAPI(prior, in)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *Resource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data model

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	in, _, err := r.client.FloatingIP.GetByID(ctx, data.ID.ValueInt64())
	if err != nil {
		resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
		return
	}

	if in == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	prior := data.ServerID

	resp.Diagnostics.Append(data.FromAPI(ctx, in)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Keep a configured `server_id = 0` since the API returns no server when none is assigned.
	data.ServerID = serverIDFromAPI(prior, in)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *Resource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, plan model

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	floatingIP := &hcloud.FloatingIP{ID: data.ID.ValueInt64()}

	// Action: Delete Protection
	if !plan.DeleteProtection.IsUnknown() && !plan.DeleteProtection.Equal(data.DeleteProtection) {
		action, _, err := r.client.FloatingIP.ChangeProtection(ctx, floatingIP, hcloud.FloatingIPChangeProtectionOpts{
			Delete: plan.DeleteProtection.ValueBoolPointer(),
		})
		if err != nil {
			resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
			return
		}

		resp.Diagnostics.Append(hcloudutil.SettleActions(ctx, &r.client.Action, action)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	// Action: Server ID
	if !plan.ServerID.IsUnknown() && !plan.ServerID.Equal(data.ServerID) {
		serverID := plan.ServerID

		if isZero(serverID) {
			serverID = types.Int64Null()
		}

		var action *hcloud.Action
		var err error

		switch {
		case !serverID.IsNull():
			action, _, err = r.client.FloatingIP.Assign(ctx, floatingIP, &hcloud.Server{ID: serverID.ValueInt64()})
		case !data.ServerID.IsNull() && data.ServerID.ValueInt64() != 0:
			action, _, err = r.client.FloatingIP.Unassign(ctx, floatingIP)
		}
		if err != nil {
			resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
			return
		}

		resp.Diagnostics.Append(hcloudutil.SettleActions(ctx, &r.client.Action, action)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	// Update fields on resource
	opts := hcloud.FloatingIPUpdateOpts{}

	if !plan.Name.IsUnknown() && !plan.Name.Equal(data.Name) {
		opts.Name = plan.Name.ValueString()
	}
	if !plan.Description.IsUnknown() && !plan.Description.Equal(data.Description) {
		opts.Description = plan.Description.ValueString()
	}
	if !plan.Labels.IsUnknown() && !plan.Labels.Equal(data.Labels) {
		resp.Diagnostics.Append(hcloudutil.TerraformLabelsToHCloud(ctx, plan.Labels, &opts.Labels)...)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	// Always perform the update call last, even when empty, to populate the state with fresh data returned by
	// the update.
	in, _, err := r.client.FloatingIP.Update(ctx, floatingIP, opts)
	if err != nil {
		resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
		return
	}

	// Write data to state
	resp.Diagnostics.Append(data.FromAPI(ctx, in)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Keep a configured `server_id = 0` since the API returns no server when none is assigned.
	data.ServerID = serverIDFromAPI(plan.ServerID, in)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *Resource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data model

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	floatingIP, _, err := r.client.FloatingIP.GetByID(ctx, data.ID.ValueInt64())
	if err != nil {
		resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
		return
	}
	if floatingIP == nil {
		// Floating IP was already deleted
		return
	}

	// Unassign Floating IP before deletion
	if floatingIP.Server != nil {
		action, _, err := r.client.FloatingIP.Unassign(ctx, floatingIP)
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

	_, err = r.client.FloatingIP.Delete(ctx, floatingIP)
	if err != nil {
		if hcloud.IsError(err, hcloud.ErrorCodeNotFound) {
			// Floating IP was already deleted
			return
		}

		resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
		return
	}
}

func (r *Resource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.Append(util.InvalidImportID("$FLOATING_IP_ID", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}

func (r *Resource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if !req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	var homeLocation types.String
	var serverID types.Int64
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("home_location"), &homeLocation)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("server_id"), &serverID)...)
	if resp.Diagnostics.HasError() {
		return
	}

	hasNoServer := serverID.IsNull() || (!serverID.IsUnknown() && serverID.ValueInt64() == 0)
	if homeLocation.IsNull() && hasNoServer {
		resp.Diagnostics.AddAttributeError(
			path.Root("home_location"),
			"Missing location",
			"Either home_location or server_id must be set when creating a Floating IP.",
		)
	}
}

// serverIDFromAPI returns the server_id to store in state.
func serverIDFromAPI(prior types.Int64, in *hcloud.FloatingIP) types.Int64 {
	if in.Server != nil {
		return types.Int64Value(in.Server.ID)
	}

	// Keep the configured 0 in the state, so `server_id = 0` does not produce a diff.
	if isZero(prior) {
		return types.Int64Value(0)
	}

	return types.Int64Null()
}

// isZero reports whether the deprecated 0 value is used to unassign the Floating IP.
func isZero(val types.Int64) bool {
	return !val.IsUnknown() && !val.IsNull() && val.ValueInt64() == 0
}
