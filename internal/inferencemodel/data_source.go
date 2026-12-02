package inferencemodel

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/deprecationutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/deprecation"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/experimental"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/hcloudutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/merge"
)

func getCommonDataSourceSchema(readOnly bool) map[string]schema.Attribute {
	return merge.Maps(map[string]schema.Attribute{
		"id": schema.Int64Attribute{
			MarkdownDescription: "ID of the Inference Model.",
			Optional:            !readOnly,
			Computed:            readOnly,
		},
		"name": schema.StringAttribute{
			MarkdownDescription: "Name of the Inference Model.",
			Optional:            !readOnly,
			Computed:            readOnly,
		},
		"description": schema.StringAttribute{
			MarkdownDescription: "Display name of the Inference Model.",
			Computed:            true,
		},
		"category": schema.StringAttribute{
			MarkdownDescription: "Category of the Inference Model.",
			Computed:            true,
		},
		"quantization": schema.StringAttribute{
			MarkdownDescription: "Quantization of the Inference Model.",
			Computed:            true,
		},
		"parameter_size": schema.StringAttribute{
			MarkdownDescription: "Parameter size of the Inference Model.",
			Computed:            true,
		},
		"context_size": schema.Int64Attribute{
			MarkdownDescription: "Context window of the Inference Model in tokens.",
			Computed:            true,
		},
		"tasks": schema.ListAttribute{
			MarkdownDescription: "Tasks of the Inference Model.",
			ElementType:         types.StringType,
			Computed:            true,
		},
	},
		deprecation.DataSourceSchema("Inference Model"),
	)
}

// Single

const DataSourceType = "hcloud_inference_model"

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
Provides details about a Hetzner Inference Model.

See the [Inference Models API documentation](https://docs.hetzner.cloud/reference/hetzner#tag/inference-models) for more details.
`

	experimental.Inference.AppendNotice(&resp.Schema.MarkdownDescription)

	resp.Schema.Attributes = getCommonDataSourceSchema(false)
}

func (d *DataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("id"),
			path.MatchRoot("name"),
		),
	}
}

func (d *DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data model

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var result *hcloud.InferenceModel
	var err error

	switch {
	case !data.ID.IsNull():
		result, _, err = d.client.InferenceModel.GetByID(ctx, data.ID.ValueInt64())
		if err != nil {
			resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
			return
		}
		if result == nil {
			resp.Diagnostics.Append(hcloudutil.NotFoundDiagnostic("inference model", "id", data.ID.String()))
			return
		}
	case !data.Name.IsNull():
		result, _, err = d.client.InferenceModel.GetByName(ctx, data.Name.ValueString())
		if err != nil {
			resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
			return
		}
		if result == nil {
			resp.Diagnostics.Append(hcloudutil.NotFoundDiagnostic("inference model", "name", data.Name.String()))
			return
		}
	}

	if message, unavailable := deprecationutil.Message(result, "Inference Model", result.Name); message != "" {
		if unavailable {
			resp.Diagnostics.AddWarning("Inference Model unavailable", message+".")
		} else {
			resp.Diagnostics.AddWarning("Inference Model deprecated", message+".")
		}
	}

	resp.Diagnostics.Append(data.FromAPI(ctx, result)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
