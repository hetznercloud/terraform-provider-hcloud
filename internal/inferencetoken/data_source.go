package inferencetoken

import (
	"context"
	"maps"

	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/datasourceutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/experimental"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/hcloudutil"
)

func getCommonDataSourceSchema(readOnly bool) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.Int64Attribute{
			MarkdownDescription: "ID of the Inference Token.",
			Optional:            !readOnly,
			Computed:            readOnly,
		},
		"name": schema.StringAttribute{
			MarkdownDescription: "Name of the Inference Token.",
			Optional:            !readOnly,
			Computed:            readOnly,
		},
		"inference_token_type": schema.StringAttribute{
			MarkdownDescription: "Name of the Inference Token Type.",
			Computed:            true,
		},
		"labels": datasourceutil.LabelsSchema(),
		"key_prefix": schema.StringAttribute{
			MarkdownDescription: "Prefix of the Inference Token key.",
			Computed:            true,
		},
		"cost_cap": schema.SingleNestedAttribute{
			MarkdownDescription: "Monthly cost cap of the Inference Token.",
			Computed:            true,
			Attributes: map[string]schema.Attribute{
				"net": schema.StringAttribute{
					MarkdownDescription: "Amount without VAT as a decimal string.",
					Computed:            true,
				},
			},
		},
	}
}

// Single

const DataSourceType = "hcloud_inference_token"

var _ datasource.DataSource = (*DataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*DataSource)(nil)
var _ datasource.DataSourceWithConfigValidators = (*DataSource)(nil)

type DataSource struct {
	client *hcloud.Client
}

func NewDataSource() datasource.DataSource {
	return &DataSource{}
}

func (d *DataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = DataSourceType
}

func (d *DataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	experimental.Inference.AppendDiagnostic(&resp.Diagnostics)

	var newDiags diag.Diagnostics

	d.client, newDiags = hcloudutil.ConfigureClient(req.ProviderData)
	resp.Diagnostics.Append(newDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (d *DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema.MarkdownDescription = `
Provides details about a Hetzner Inference Token.

The Inference Token per-model usage details are not supported in this provider.

See the [Inference Tokens API documentation](https://docs.hetzner.cloud/reference/hetzner#tag/inference-tokens) for more details.
`

	experimental.Inference.AppendNotice(&resp.Schema.MarkdownDescription)

	resp.Schema.Attributes = getCommonDataSourceSchema(false)
	maps.Copy(resp.Schema.Attributes, map[string]schema.Attribute{
		"with_selector": schema.StringAttribute{
			MarkdownDescription: "Filter results using a [Label Selector](https://docs.hetzner.cloud/reference/hetzner#label-selector).",
			Optional:            true,
		},
	})
}

type dataSourceModel struct {
	model

	WithSelector types.String `tfsdk:"with_selector"`
}

var _ util.ModelFromAPI[*hcloud.InferenceToken] = &dataSourceModel{}

func (m *dataSourceModel) FromAPI(ctx context.Context, in *hcloud.InferenceToken) diag.Diagnostics {
	var diags diag.Diagnostics

	diags.Append(m.model.FromAPI(ctx, in)...)

	return diags
}

func (d *DataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("id"),
			path.MatchRoot("name"),
			path.MatchRoot("with_selector"),
		),
	}
}

func (d *DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data dataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var result *hcloud.InferenceToken
	var err error

	switch {
	case !data.ID.IsNull():
		result, _, err = d.client.InferenceToken.GetByID(ctx, data.ID.ValueInt64())
		if err != nil {
			resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
			return
		}
		if result == nil {
			resp.Diagnostics.Append(hcloudutil.NotFoundDiagnostic("inference token", "id", data.ID.String()))
			return
		}
	case !data.Name.IsNull():
		result, _, err = d.client.InferenceToken.GetByName(ctx, data.Name.ValueString())
		if err != nil {
			resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
			return
		}
		if result == nil {
			resp.Diagnostics.Append(hcloudutil.NotFoundDiagnostic("inference token", "name", data.Name.String()))
			return
		}
	case !data.WithSelector.IsNull():
		opts := hcloud.InferenceTokenListOpts{}
		opts.LabelSelector = data.WithSelector.ValueString()

		all, err := d.client.InferenceToken.AllWithOpts(ctx, opts)
		if err != nil {
			resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
			return
		}

		var newDiag diag.Diagnostic
		result, newDiag = hcloudutil.GetOne(all,
			hcloudutil.WithResourceName("inference token"),
			hcloudutil.WithUsing("label selector", opts.LabelSelector),
			hcloudutil.WithListOpts(opts),
		)
		if newDiag != nil {
			resp.Diagnostics.Append(newDiag)
			return
		}
	}

	resp.Diagnostics.Append(data.FromAPI(ctx, result)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
