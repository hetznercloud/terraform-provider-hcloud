package volume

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
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/kit/sliceutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/datasourceutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/hcloudutil"
)

func getCommonDataSourceSchema(readOnly bool) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.Int64Attribute{
			MarkdownDescription: "ID of the Volume.",
			Optional:            !readOnly,
			Computed:            readOnly,
		},
		"name": schema.StringAttribute{
			MarkdownDescription: "Name of the Volume.",
			Optional:            !readOnly,
			Computed:            readOnly,
		},
		"size": schema.Int64Attribute{
			MarkdownDescription: "Size of the Volume (in GB).",
			Computed:            true,
		},
		"location": schema.StringAttribute{
			MarkdownDescription: "Name of the Location of the Volume.",
			Computed:            true,
		},
		"labels": datasourceutil.LabelsSchema(),
		"delete_protection": schema.BoolAttribute{
			MarkdownDescription: "Whether delete protection is enabled.",
			Computed:            true,
		},
		"linux_device": schema.StringAttribute{
			MarkdownDescription: "Linux device path on the file system for the Volume.",
			Computed:            true,
		},
		"server_id": schema.Int64Attribute{
			MarkdownDescription: "ID of the Server the Volume is attached to.",
			Computed:            true,
		},
	}
}

// Single
const DataSourceType = "hcloud_volume"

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
	var newDiags diag.Diagnostics

	d.client, newDiags = hcloudutil.ConfigureClient(req.ProviderData)
	resp.Diagnostics.Append(newDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (d *DataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema.MarkdownDescription = util.MarkdownDescription(`
Provides details about a Hetzner Cloud Volume.

See the [Volumes API documentation](https://docs.hetzner.cloud/reference/cloud#tag/volumes) for more details.
`)

	resp.Schema.Attributes = getCommonDataSourceSchema(false)
	maps.Copy(resp.Schema.Attributes, map[string]schema.Attribute{
		"selector": schema.StringAttribute{
			MarkdownDescription: "Filter results using a [Label Selector](https://docs.hetzner.cloud/reference/cloud#label-selector).",
			Optional:            true,
			DeprecationMessage:  "Please use the with_selector property instead.",
		},
		"with_selector": schema.StringAttribute{
			MarkdownDescription: "Filter results using a [Label Selector](https://docs.hetzner.cloud/reference/cloud#label-selector).",
			Optional:            true,
		},
		"with_status": schema.ListAttribute{
			MarkdownDescription: "Filter results by statuses (`creating` or `available`).",
			ElementType:         types.StringType,
			Optional:            true,
		},
	})
}

type dataSourceModel struct {
	model

	Selector     types.String `tfsdk:"selector"`
	WithSelector types.String `tfsdk:"with_selector"`
	WithStatus   types.List   `tfsdk:"with_status"`
}

func (d *DataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("id"),
			path.MatchRoot("name"),
			path.MatchRoot("selector"),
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

	var result *hcloud.Volume
	var err error

	switch {
	case !data.ID.IsNull():
		result, _, err = d.client.Volume.GetByID(ctx, data.ID.ValueInt64())
		if err != nil {
			resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
			return
		}
		if result == nil {
			resp.Diagnostics.Append(hcloudutil.NotFoundDiagnostic("volume", "id", data.ID.String()))
			return
		}
	case !data.Name.IsNull():
		result, _, err = d.client.Volume.GetByName(ctx, data.Name.ValueString())
		if err != nil {
			resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
			return
		}
		if result == nil {
			resp.Diagnostics.Append(hcloudutil.NotFoundDiagnostic("volume", "name", data.Name.String()))
			return
		}
	case !data.WithSelector.IsNull() || !data.Selector.IsNull():
		opts := hcloud.VolumeListOpts{}

		if !data.WithSelector.IsNull() {
			opts.LabelSelector = data.WithSelector.ValueString()
		} else {
			opts.LabelSelector = data.Selector.ValueString()
		}

		if !data.WithStatus.IsNull() {
			values := make([]string, 0, len(data.WithStatus.Elements()))
			resp.Diagnostics.Append(data.WithStatus.ElementsAs(ctx, &values, false)...)

			opts.Status = sliceutil.Transform(values, func(o string) hcloud.VolumeStatus {
				return hcloud.VolumeStatus(o)
			})
		}

		if resp.Diagnostics.HasError() {
			return
		}

		all, err := d.client.Volume.AllWithOpts(ctx, opts)
		if err != nil {
			resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
			return
		}

		var newDiag diag.Diagnostic
		result, newDiag = hcloudutil.GetOne(all,
			hcloudutil.WithResourceName("volume"),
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
