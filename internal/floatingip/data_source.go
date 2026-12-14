package floatingip

import (
	"context"
	"maps"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/datasourceutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/hcloudutil"
)

const DataSourceType = "hcloud_floating_ip"

func getCommonDataSourceSchema(readOnly bool) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.StringAttribute{
			MarkdownDescription: "ID of the Floating IP.",
			Optional:            !readOnly,
			Computed:            readOnly,
		},
		"name": schema.StringAttribute{
			MarkdownDescription: "Name of the Floating IP.",
			Optional:            !readOnly,
			Computed:            readOnly,
		},
		"description": schema.StringAttribute{
			MarkdownDescription: "Description of the Floating IP.",
			Computed:            true,
		},
		"type": schema.StringAttribute{
			MarkdownDescription: "Type of the Floating IP (`ipv4` or `ipv6`).",
			Computed:            true,
		},
		"home_location": schema.StringAttribute{
			MarkdownDescription: "Name of the Location for the Floating IP (routing is optimized for that location). Optional if `server_id` attribute is passed. See the [Hetzner Docs](https://docs.hetzner.com/cloud/general/locations/#what-locations-are-there) for more details about locations.",
			Computed:            true,
		},
		"labels": datasourceutil.LabelsSchema(),
		"delete_protection": schema.BoolAttribute{
			MarkdownDescription: "Whether delete protection is enabled.",
			Computed:            true,
		},
		"ip_address": schema.StringAttribute{
			MarkdownDescription: "IP address of the Floating IP.",
			Optional:            !readOnly,
			Computed:            readOnly,
		},
		"ip_network": schema.StringAttribute{
			MarkdownDescription: "IP network of the Floating IP for IPv6 addresses. Only set if `type` is `ipv6`.",
			Computed:            true,
		},
		"server_id": schema.Int64Attribute{
			MarkdownDescription: "ID of the Server the Floating IP should be assigned to. Optional if `home_location` attribute is passed.",
			Computed:            true,
		},
	}
}

// Single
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
Provides details about a Hetzner Cloud Floating IP.

See the [Floating IPs API documentation](https://docs.hetzner.cloud/reference/cloud#tag/floating-ips) for more details.
`)

	resp.Schema.Attributes = getCommonDataSourceSchema(false)
	maps.Copy(resp.Schema.Attributes, map[string]schema.Attribute{
		"with_selector": schema.StringAttribute{
			MarkdownDescription: "Filter results using a [Label Selector](https://docs.hetzner.cloud/reference/cloud#label-selector).",
			Optional:            true,
		},
		"selector": schema.StringAttribute{
			MarkdownDescription: "Filter results using a [Label Selector](https://docs.hetzner.cloud/reference/cloud#label-selector).",
			DeprecationMessage:  "Please use the with_selector property instead.",
			Optional:            true,
			Validators: []validator.String{
				stringvalidator.ConflictsWith(
					path.MatchRelative().AtParent().AtName("with_selector"),
				),
			},
		},
	})
}

type dataSourceModel struct {
	model

	WithSelector types.String `tfsdk:"with_selector"`
	Selector     types.String `tfsdk:"selector"`
}

func (d *DataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("id"),
			path.MatchRoot("name"),
			path.MatchRoot("ip_address"),
			path.MatchRoot("with_selector"),
			path.MatchRoot("selector"),
		),
	}
}

func (d *DataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data dataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var result *hcloud.FloatingIP
	var err error

	switch {
	case !data.ID.IsNull():
		dataID, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
		if err != nil {
			resp.Diagnostics.AddError("Failed to parse ID attribute", err.Error())
			return
		}

		result, _, err = d.client.FloatingIP.GetByID(ctx, dataID)
		if err != nil {
			resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
			return
		}
		if result == nil {
			resp.Diagnostics.Append(hcloudutil.NotFoundDiagnostic("floating ip", "id", data.ID.String()))
			return
		}
	case !data.Name.IsNull():
		result, _, err = d.client.FloatingIP.GetByName(ctx, data.Name.ValueString())
		if err != nil {
			resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
			return
		}
		if result == nil {
			resp.Diagnostics.Append(hcloudutil.NotFoundDiagnostic("floating ip", "name", data.Name.String()))
			return
		}
	case !data.IPAddress.IsNull():
		var ips []*hcloud.FloatingIP
		ips, err := d.client.FloatingIP.All(ctx)
		if err != nil {
			resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
			return
		}

		for _, ip := range ips {
			if ip.IP.String() == data.IPAddress.ValueString() {
				result = ip
				break
			}
		}

		if result == nil {
			resp.Diagnostics.Append(hcloudutil.NotFoundDiagnostic("floating ip", "ip_address", data.IPAddress.String()))
			return
		}
	case !data.WithSelector.IsNull() || !data.Selector.IsNull():
		opts := hcloud.FloatingIPListOpts{}

		if !data.WithSelector.IsNull() {
			opts.LabelSelector = data.WithSelector.ValueString()
		} else if !data.Selector.IsNull() {
			opts.LabelSelector = data.Selector.ValueString()
		}

		all, err := d.client.FloatingIP.AllWithOpts(ctx, opts)
		if err != nil {
			resp.Diagnostics.Append(hcloudutil.APIErrorDiagnostics(err)...)
			return
		}

		var newDiag diag.Diagnostic
		result, newDiag = hcloudutil.GetOne(all,
			hcloudutil.WithResourceName("floating ip"),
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
