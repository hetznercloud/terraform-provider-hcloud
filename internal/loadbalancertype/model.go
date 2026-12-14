package loadbalancertype

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/deprecation"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/merge"
)

type model struct {
	ID                      types.Int64  `tfsdk:"id"`
	Name                    types.String `tfsdk:"name"`
	Description             types.String `tfsdk:"description"`
	MaxAssignedCertificates types.Int64  `tfsdk:"max_assigned_certificates"`
	MaxConnections          types.Int64  `tfsdk:"max_connections"`
	MaxServices             types.Int64  `tfsdk:"max_services"`
	MaxTargets              types.Int64  `tfsdk:"max_targets"`

	deprecation.DeprecationModel
}

func (m *model) tfAttributesTypes() map[string]attr.Type {
	return merge.Maps(map[string]attr.Type{
		"id":                        types.Int64Type,
		"name":                      types.StringType,
		"description":               types.StringType,
		"max_assigned_certificates": types.Int64Type,
		"max_connections":           types.Int64Type,
		"max_services":              types.Int64Type,
		"max_targets":               types.Int64Type,
	},
		deprecation.AttrTypes(),
	)
}

func (m *model) tfType() attr.Type {
	return basetypes.ObjectType{AttrTypes: m.tfAttributesTypes()}
}

var _ util.ModelFromAPI[*hcloud.LoadBalancerType] = &model{}
var _ util.ModelToTerraform[types.Object] = &model{}

func (m *model) FromAPI(ctx context.Context, hc *hcloud.LoadBalancerType) diag.Diagnostics {
	var diags diag.Diagnostics
	var newDiags diag.Diagnostics

	m.ID = types.Int64Value(hc.ID)
	m.Name = types.StringValue(hc.Name)
	m.Description = types.StringValue(hc.Description)

	m.MaxAssignedCertificates = types.Int64Value(int64(hc.MaxAssignedCertificates))
	m.MaxConnections = types.Int64Value(int64(hc.MaxConnections))
	m.MaxServices = types.Int64Value(int64(hc.MaxServices))
	m.MaxTargets = types.Int64Value(int64(hc.MaxTargets))

	m.DeprecationModel, newDiags = deprecation.NewDeprecationModel(ctx, hc)
	diags.Append(newDiags...)

	return diags
}

func (m *model) ToTerraform(ctx context.Context) (types.Object, diag.Diagnostics) {
	return types.ObjectValueFrom(ctx, m.tfAttributesTypes(), m)
}
