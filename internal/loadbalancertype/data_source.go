package loadbalancertype

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/deprecationutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/deprecation"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/hcloudutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/merge"
)

func getCommonDataSchema(readOnly bool) map[string]schema.Attribute {
	return merge.Maps(map[string]schema.Attribute{
		"id": schema.Int64Attribute{
			MarkdownDescription: "ID of the Load Balancer Type.",
			Optional:            !readOnly,
			Computed:            readOnly,
		},
		"name": schema.StringAttribute{
			MarkdownDescription: "Name of the Load Balancer Type.",
			Optional:            !readOnly,
			Computed:            readOnly,
		},
		"description": schema.StringAttribute{
			MarkdownDescription: "Description of the Load Balancer Type.",
			Computed:            true,
		},
		"max_assigned_certificates": schema.Int64Attribute{
			MarkdownDescription: "Maximum number of certificates that can be assigned for the Load Balancer of this type.",
			Computed:            true,
		},
		"max_connections": schema.Int64Attribute{
			MarkdownDescription: "Maximum number of simultaneous open connections for the Load Balancer of this type.",
			Computed:            true,
		},
		"max_services": schema.Int64Attribute{
			MarkdownDescription: "Maximum number of services for the Load Balancer of this type.",
			Computed:            true,
		},
		"max_targets": schema.Int64Attribute{
			MarkdownDescription: "Maximum number of targets for the Load Balancer of this type.",
			Computed:            true,
		},
	},
		deprecation.DataSourceSchema("Load Balancer Type"),
	)
}

// Single

const DataSourceType = "hcloud_load_balancer_type"

var _ datasource.DataSource = (*dataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*dataSource)(nil)
var _ datasource.DataSourceWithConfigValidators = (*dataSource)(nil)

type dataSource struct {
	client *hcloud.Client
}

func NewDataSource() datasource.DataSource {
	return &dataSource{}
}

func (d *dataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = DataSourceType
}

func (d *dataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	var newDiags diag.Diagnostics

	d.client, newDiags = hcloudutil.ConfigureClient(req.ProviderData)
	resp.Diagnostics.Append(newDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (d *dataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema.MarkdownDescription = `
Provides details about a specific Hetzner Cloud Load Balancer Type.

Use this resource to get detailed information about a specific Load Balancer Type.

See the [Load Balancer Types API documentation](https://docs.hetzner.cloud/reference/cloud#tag/load-balancer-types) for more details.
`
	resp.Schema.Attributes = getCommonDataSchema(false)
}

type dataSourceModel struct {
	model
}

func (d *dataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("id"),
			path.MatchRoot("name"),
		),
	}
}

func (d *dataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data dataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var result *hcloud.LoadBalancerType
	var err error

	switch {
	case !data.ID.IsNull():
		result, _, err = d.client.LoadBalancerType.GetByID(ctx, data.ID.ValueInt64())
		if err != nil {
			resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
			return
		}
		if result == nil {
			resp.Diagnostics.Append(hcloudutil.NotFoundDiagnostic("load balancer type", "id", data.ID.String()))
			return
		}
	case !data.Name.IsNull():
		result, _, err = d.client.LoadBalancerType.GetByName(ctx, data.Name.ValueString())
		if err != nil {
			resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
			return
		}
		if result == nil {
			resp.Diagnostics.Append(hcloudutil.NotFoundDiagnostic("load balancer type", "name", data.Name.String()))
			return
		}
	default:
		// Should not happen, see [dataSource.ConfigValidators]
		resp.Diagnostics.AddError("Unexpected internal error", "")
		return
	}

	if message, unavailable := deprecationutil.LoadBalancerTypeMessage(result); message != "" {
		if unavailable {
			resp.Diagnostics.AddWarning("Load Balancer Type unavailable", message+".")
		} else {
			resp.Diagnostics.AddWarning("Load Balancer Type deprecated", message+".")
		}
	}

	resp.Diagnostics.Append(data.FromAPI(ctx, result)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
