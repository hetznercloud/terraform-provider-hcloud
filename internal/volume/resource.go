package volume

import (
	"context"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/actionutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/hcloudutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/resourceutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/typeutil"
)

const ResourceType = "hcloud_volume"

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
Provides a Hetzner Cloud Volume resource.

See the [Volumes API documentation](https://docs.hetzner.cloud/reference/cloud#tag/volumes) for more details.

!> Using the ''hcloud_volume_attachment'' resource is preferred over using the ''server_id'' attribute in this resource.
`)

	resp.Schema.Attributes = map[string]schema.Attribute{
		"id": schema.StringAttribute{
			MarkdownDescription: "ID of the Volume.",
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"name": schema.StringAttribute{
			MarkdownDescription: "Name of the Volume.",
			Required:            true,
		},
		"size": schema.Int64Attribute{
			MarkdownDescription: "Size of the Volume (in GB).",
			Required:            true,
		},
		"location": schema.StringAttribute{
			MarkdownDescription: "Name of the Location for the Volume, not allowed if `server_id` is set. See the [Hetzner Docs](https://docs.hetzner.com/cloud/general/locations/#what-locations-are-there) for more details about locations.",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"labels": resourceutil.LabelsSchema(),
		"delete_protection": schema.BoolAttribute{
			MarkdownDescription: "Whether delete protection is enabled.",
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
		},
		"linux_device": schema.StringAttribute{
			MarkdownDescription: "Linux device path on the file system for the Volume.",
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"format": schema.StringAttribute{
			MarkdownDescription: "Format the Volume after creation (`xfs` or `ext4`).",
			Optional:            true,
		},
		"server_id": schema.Int64Attribute{
			MarkdownDescription: "ID of the Server to attach the Volume to, not allowed if `location` is set. Use `0` to detach the Volume.",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Int64{
				int64planmodifier.UseStateForUnknown(),
			},
		},
		"automount": schema.BoolAttribute{
			MarkdownDescription: "Whether to auto mount the Volume upon attaching it (`server_id` must be set).",
			Optional:            true,
		},
	}
}

type resourceModel struct {
	modelStr

	Format    types.String `tfsdk:"format"`
	Automount types.Bool   `tfsdk:"automount"`
}

func (r *Resource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data resourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	opts := hcloud.VolumeCreateOpts{
		Name: data.Name.ValueString(),
		Size: int(data.Size.ValueInt64()),
	}
	if !data.Location.IsUnknown() && !data.Location.IsNull() {
		opts.Location = &hcloud.Location{Name: data.Location.ValueString()}
	}
	if !data.Format.IsUnknown() && !data.Format.IsNull() {
		opts.Format = data.Format.ValueStringPointer()
	}
	if !data.ServerID.IsUnknown() && !data.ServerID.IsNull() && data.ServerID.ValueInt64() != 0 {
		opts.Server = &hcloud.Server{ID: data.ServerID.ValueInt64()}
	}
	if !data.Automount.IsUnknown() && !data.Automount.IsNull() {
		opts.Automount = data.Automount.ValueBoolPointer()
	}

	resp.Diagnostics.Append(hcloudutil.TerraformLabelsToHCloud(ctx, data.Labels, &opts.Labels)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Create in API
	result, _, err := r.client.Volume.Create(ctx, opts)
	if err != nil {
		resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
		return
	}

	// Make sure to save the ID immediately so we can recover if the process stops after
	// this call. Terraform marks the resource as "tainted", so it can be deleted and no
	// surprise "duplicate resource" errors happen.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), typeutil.IDStringValue(result.Volume.ID))...)

	resp.Diagnostics.Append(hcloudutil.SettleActions(ctx, &r.client.Action, actionutil.AppendNext(result.Action, result.NextActions)...)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !data.DeleteProtection.IsUnknown() && !data.DeleteProtection.IsNull() && data.DeleteProtection.ValueBool() {
		action, _, err := r.client.Volume.ChangeProtection(ctx, result.Volume, hcloud.VolumeChangeProtectionOpts{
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
	in, _, err := r.client.Volume.GetByID(ctx, result.Volume.ID)
	if err != nil {
		resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
		return
	}

	planServerID := data.ServerID

	resp.Diagnostics.Append(data.FromAPI(ctx, in)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A server_id of 0 is used to detach a volume, and is equivalent to a null server_id.
	if data.ServerID.IsNull() && !planServerID.IsUnknown() && !planServerID.IsNull() && planServerID.ValueInt64() == 0 {
		data.ServerID = types.Int64Value(0)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *Resource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data resourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, newDiags := typeutil.ParseID(data.ID)
	resp.Diagnostics.Append(newDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	in, _, err := r.client.Volume.GetByID(ctx, id)
	if err != nil {
		resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
		return
	}

	if in == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	planServerID := data.ServerID

	resp.Diagnostics.Append(data.FromAPI(ctx, in)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A server_id of 0 is used to detach a volume, and is equivalent to a null server_id.
	if data.ServerID.IsNull() && !planServerID.IsUnknown() && !planServerID.IsNull() && planServerID.ValueInt64() == 0 {
		data.ServerID = types.Int64Value(0)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *Resource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, plan resourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, newDiags := typeutil.ParseID(data.ID)
	resp.Diagnostics.Append(newDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	volume := &hcloud.Volume{ID: id}

	// Action: Delete Protection
	if !plan.DeleteProtection.IsUnknown() && !plan.DeleteProtection.Equal(data.DeleteProtection) {
		action, _, err := r.client.Volume.ChangeProtection(ctx, volume, hcloud.VolumeChangeProtectionOpts{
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
		if plan.ServerID.ValueInt64() == 0 {
			action, _, err := r.client.Volume.Detach(ctx, volume)
			if err != nil {
				resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
				return
			}

			resp.Diagnostics.Append(hcloudutil.SettleActions(ctx, &r.client.Action, action)...)
			if resp.Diagnostics.HasError() {
				return
			}
		} else {
			action, _, err := r.client.Volume.Detach(ctx, volume)
			if err != nil {
				resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
				return
			}

			resp.Diagnostics.Append(hcloudutil.SettleActions(ctx, &r.client.Action, action)...)
			if resp.Diagnostics.HasError() {
				return
			}

			opts := hcloud.VolumeAttachOpts{
				Server: &hcloud.Server{ID: plan.ServerID.ValueInt64()},
			}
			if !plan.Automount.IsUnknown() {
				opts.Automount = plan.Automount.ValueBoolPointer()
			}

			action, _, err = r.client.Volume.AttachWithOpts(ctx, volume, opts)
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

	// Action: Size
	if !plan.Size.IsUnknown() && !plan.Size.Equal(data.Size) {
		action, _, err := r.client.Volume.Resize(ctx, volume, int(plan.Size.ValueInt64()))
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
	opts := hcloud.VolumeUpdateOpts{}

	if !plan.Name.IsUnknown() && !plan.Name.Equal(data.Name) {
		opts.Name = plan.Name.ValueString()
	}

	if !plan.Labels.IsUnknown() && !plan.Labels.Equal(data.Labels) {
		resp.Diagnostics.Append(hcloudutil.TerraformLabelsToHCloud(ctx, plan.Labels, &opts.Labels)...)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	// Always perform the update call last, even when empty, to populate the state with fresh data returned by
	// the update.
	in, _, err := r.client.Volume.Update(ctx, volume, opts)
	if err != nil {
		resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
		return
	}

	planServerID := plan.ServerID

	// Write data to state
	resp.Diagnostics.Append(data.FromAPI(ctx, in)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A server_id of 0 is used to detach a volume, and is equivalent to a null server_id.
	if data.ServerID.IsNull() && !planServerID.IsUnknown() && !planServerID.IsNull() && planServerID.ValueInt64() == 0 {
		data.ServerID = types.Int64Value(0)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *Resource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data resourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, newDiags := typeutil.ParseID(data.ID)
	resp.Diagnostics.Append(newDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The data in the state could be outdated after hcloud_volume_attachment was deleted.
	volume, _, err := r.client.Volume.GetByID(ctx, id)
	if err != nil {
		resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
		return
	}
	if volume == nil {
		// Volume was already deleted
		return
	}

	// Detach Volume before deletion
	if volume.Server != nil {
		action, _, err := r.client.Volume.Detach(ctx, volume)
		if err != nil {
			resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
			return
		}

		resp.Diagnostics.Append(hcloudutil.SettleActions(ctx, &r.client.Action, action)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	_, err = r.client.Volume.Delete(ctx, volume)
	if err != nil {
		if hcloud.IsError(err, hcloud.ErrorCodeNotFound) {
			// Volume was already deleted
			return
		}

		resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
		return
	}
}

func (r *Resource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	_, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.Append(util.InvalidImportID("$VOLUME_ID", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}
