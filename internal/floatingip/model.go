package floatingip

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/merge"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/resourceutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/typeutil"
)

// modelBase is [model] without ID. This struct is used by both [model] and [modelStr].
type modelBase struct {
	Name             types.String `tfsdk:"name"`
	Description      types.String `tfsdk:"description"`
	Type             types.String `tfsdk:"type"`
	HomeLocation     types.String `tfsdk:"home_location"`
	Labels           types.Map    `tfsdk:"labels"`
	DeleteProtection types.Bool   `tfsdk:"delete_protection"`
	IPAddress        types.String `tfsdk:"ip_address"`
	IPNetwork        types.String `tfsdk:"ip_network"`
	ServerID         types.Int64  `tfsdk:"server_id"`
}

var _ util.ModelFromAPI[*hcloud.FloatingIP] = &modelBase{}
var _ util.ModelToTerraform[types.Object] = &modelBase{}

func (m *modelBase) tfAttributesTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"name":              types.StringType,
		"description":       types.StringType,
		"type":              types.StringType,
		"home_location":     types.StringType,
		"labels":            types.MapType{ElemType: types.StringType},
		"delete_protection": types.BoolType,
		"ip_address":        types.StringType,
		"ip_network":        types.StringType,
		"server_id":         types.Int64Type,
	}
}

func (m *modelBase) tfType() attr.Type {
	return basetypes.ObjectType{AttrTypes: m.tfAttributesTypes()}
}

func (m *modelBase) FromAPI(ctx context.Context, hc *hcloud.FloatingIP) diag.Diagnostics {
	var diags diag.Diagnostics
	var newDiags diag.Diagnostics

	m.Name = types.StringValue(hc.Name)
	m.Description = types.StringValue(hc.Description)
	m.Type = types.StringValue(string(hc.Type))
	m.HomeLocation = types.StringValue(hc.HomeLocation.Name)

	m.Labels, newDiags = resourceutil.LabelsMapValueFrom(ctx, hc.Labels)
	diags.Append(newDiags...)

	m.DeleteProtection = types.BoolValue(hc.Protection.Delete)

	m.IPAddress = types.StringValue(hc.IP.String())
	if hc.Type == hcloud.FloatingIPTypeIPv6 {
		m.IPNetwork = types.StringValue(hc.Network.String())
	} else {
		m.IPNetwork = types.StringNull()
	}

	if hc.Server != nil {
		m.ServerID = types.Int64Value(hc.Server.ID)
	} else {
		m.ServerID = types.Int64Null()
	}

	return diags
}

func (m *modelBase) ToTerraform(ctx context.Context) (types.Object, diag.Diagnostics) {
	return types.ObjectValueFrom(ctx, m.tfAttributesTypes(), m)
}

type model struct {
	modelBase

	ID types.Int64 `tfsdk:"id"`
}

var _ util.ModelFromAPI[*hcloud.FloatingIP] = &model{}
var _ util.ModelToTerraform[types.Object] = &model{}

func (m *model) tfAttributesTypes() map[string]attr.Type {
	return merge.Maps(
		m.modelBase.tfAttributesTypes(),
		map[string]attr.Type{
			"id": types.Int64Type,
		},
	)
}

func (m *model) tfType() attr.Type {
	return basetypes.ObjectType{AttrTypes: m.tfAttributesTypes()}
}

func (m *model) FromAPI(ctx context.Context, hc *hcloud.FloatingIP) diag.Diagnostics {
	var diags diag.Diagnostics

	diags.Append(m.modelBase.FromAPI(ctx, hc)...)
	m.ID = types.Int64Value(hc.ID)

	return diags
}

func (m *model) ToTerraform(ctx context.Context) (types.Object, diag.Diagnostics) {
	return types.ObjectValueFrom(ctx, m.tfAttributesTypes(), m)
}

// modelStr is [model] with a string ID (instead of int64 ID).
type modelStr struct {
	modelBase

	ID types.String `tfsdk:"id"`
}

var _ util.ModelFromAPI[*hcloud.FloatingIP] = &modelStr{}
var _ util.ModelToTerraform[types.Object] = &modelStr{}

func (m *modelStr) tfAttributesTypes() map[string]attr.Type {
	return merge.Maps(
		m.modelBase.tfAttributesTypes(),
		map[string]attr.Type{
			"id": types.StringType,
		},
	)
}

func (m *modelStr) FromAPI(ctx context.Context, hc *hcloud.FloatingIP) diag.Diagnostics {
	var diags diag.Diagnostics

	diags.Append(m.modelBase.FromAPI(ctx, hc)...)
	m.ID = typeutil.IDStringValue(hc.ID)

	return diags
}

func (m *modelStr) ToTerraform(ctx context.Context) (types.Object, diag.Diagnostics) {
	return types.ObjectValueFrom(ctx, m.tfAttributesTypes(), m)
}
