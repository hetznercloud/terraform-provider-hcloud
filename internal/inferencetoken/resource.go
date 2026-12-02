package inferencetoken

import (
	"context"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/deprecationutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/experimental"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/hcloudutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/resourceutil"
)

const ResourceType = "hcloud_inference_token"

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
	experimental.Inference.AppendDiagnostic(&resp.Diagnostics)

	var newDiags diag.Diagnostics

	r.client, newDiags = hcloudutil.ConfigureClient(req.ProviderData)
	resp.Diagnostics.Append(newDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *Resource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema.MarkdownDescription = `
Provides a Hetzner Inference Token resource.

This can be used to create, modify, and delete Inference Tokens.

If the Inference Token resource was imported, the key value will be null because it is only returned by the API during creation.

The Inference Token per-model usage details are not supported in this provider.

See the [Inference Tokens API documentation](https://docs.hetzner.cloud/reference/hetzner#tag/inference-tokens) for more details.
`

	experimental.Inference.AppendNotice(&resp.Schema.MarkdownDescription)

	resp.Schema.Attributes = map[string]schema.Attribute{
		"id": schema.Int64Attribute{
			MarkdownDescription: "ID of the Inference Token.",
			Computed:            true,
			PlanModifiers: []planmodifier.Int64{
				int64planmodifier.UseStateForUnknown(),
			},
		},
		"name": schema.StringAttribute{
			MarkdownDescription: "Name of the Inference Token.",
			Required:            true,
		},
		"inference_token_type": schema.StringAttribute{
			MarkdownDescription: "Name of the Inference Token Type.",
			Required:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
		"labels": resourceutil.LabelsSchema(),
		"key_prefix": schema.StringAttribute{
			MarkdownDescription: "Prefix of the Inference Token key.",
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"key": schema.StringAttribute{
			MarkdownDescription: "Key of the Inference Token.",
			Computed:            true,
			Sensitive:           true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"cost_cap": schema.SingleNestedAttribute{
			MarkdownDescription: "Monthly cost cap of the Inference Token.",
			Optional:            true,
			Computed:            true,
			Attributes: map[string]schema.Attribute{
				"net": schema.StringAttribute{
					MarkdownDescription: "Amount without VAT as a decimal string.",
					Required:            true,
				},
			},
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier.UseStateForUnknown(),
			},
		},
	}
}

type resourceModel struct {
	model

	Key types.String `tfsdk:"key"`
}

func (r *Resource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data resourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	opts := hcloud.InferenceTokenCreateOpts{
		Name: data.Name.ValueString(),
	}

	{
		inferenceTokenType, _, err := r.client.InferenceTokenType.GetByName(ctx, data.InferenceTokenType.ValueString())
		if err != nil {
			resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
			return
		}
		if inferenceTokenType == nil {
			resp.Diagnostics.Append(hcloudutil.NotFoundDiagnostic("inference token type", "name", data.InferenceTokenType.ValueString()))
			return
		}

		if message, unavailable := deprecationutil.Message(inferenceTokenType, "Inference Token Type", data.InferenceTokenType.ValueString()); message != "" {
			if unavailable {
				resp.Diagnostics.AddWarning("Inference Token Type unavailable", message+".")
			} else {
				resp.Diagnostics.AddWarning("Inference Token Type deprecated", message+".")
			}
		}

		opts.InferenceTokenType = inferenceTokenType
	}

	if !data.CostCap.IsUnknown() && !data.CostCap.IsNull() {
		m := modelCostCap{}
		resp.Diagnostics.Append(m.FromTerraform(ctx, data.CostCap)...)

		opts.CostCap = &hcloud.InferenceTokenOptsCostCap{
			Net: m.Net.ValueString(),
		}
	}

	resp.Diagnostics.Append(hcloudutil.TerraformLabelsToHCloud(ctx, data.Labels, &opts.Labels)...)

	if resp.Diagnostics.HasError() {
		return
	}

	result, _, err := r.client.InferenceToken.Create(ctx, opts)
	if err != nil {
		resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
		return
	}
	// Make sure to save the ID immediately so we can recover if the process stops after
	// this call. Terraform marks the resource as "tainted", so it can be deleted and no
	// surprise "duplicate resource" errors happen.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.Int64Value(result.InferenceToken.ID))...)

	resp.Diagnostics.Append(data.FromAPI(ctx, result.InferenceToken)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Key is only returned once during create
	data.Key = types.StringValue(result.Key)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *Resource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data resourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	in, _, err := r.client.InferenceToken.GetByID(ctx, data.ID.ValueInt64())
	if err != nil {
		resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
		return
	}

	if in == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(data.FromAPI(ctx, in)...)
	if resp.Diagnostics.HasError() {
		return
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

	inferenceToken := &hcloud.InferenceToken{ID: data.ID.ValueInt64()}

	opts := hcloud.InferenceTokenUpdateOpts{}

	if !plan.Name.Equal(data.Name) {
		opts.Name = plan.Name.ValueString()
	}

	if !plan.CostCap.IsUnknown() && !plan.CostCap.Equal(data.CostCap) {
		m := modelCostCap{}
		resp.Diagnostics.Append(m.FromTerraform(ctx, plan.CostCap)...)

		opts.CostCap = &hcloud.InferenceTokenOptsCostCap{
			Net: m.Net.ValueString(),
		}
	}

	if !plan.Labels.IsUnknown() && !plan.Labels.Equal(data.Labels) {
		resp.Diagnostics.Append(hcloudutil.TerraformLabelsToHCloud(ctx, plan.Labels, &opts.Labels)...)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	// Always perform the update call last, even when empty, to populate the state with fresh data returned by
	// the update.
	in, _, err := r.client.InferenceToken.Update(ctx, inferenceToken, opts)
	if err != nil {
		resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
		return
	}

	resp.Diagnostics.Append(data.FromAPI(ctx, in)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *Resource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data resourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.InferenceToken.Delete(ctx, &hcloud.InferenceToken{ID: data.ID.ValueInt64()})
	if err != nil {
		if hcloudutil.APIErrorIsNotFound(err) {
			return
		}

		resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
		return
	}
}

func (r *Resource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if id, err := strconv.ParseInt(req.ID, 10, 64); err == nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
		return
	}

	in, _, err := r.client.InferenceToken.GetByName(ctx, req.ID)
	if err != nil {
		resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
		return
	}

	if in == nil {
		resp.Diagnostics.Append(hcloudutil.NotFoundDiagnostic("inference token", "name", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), in.ID)...)
	// The key is only returned in an Inference Token create response, we cannot retrieve it during an import.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("key"), types.StringNull())...)
}
