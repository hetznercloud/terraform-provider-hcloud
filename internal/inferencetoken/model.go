package inferencetoken

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/resourceutil"
)

type model struct {
	ID                 types.Int64  `tfsdk:"id"`
	Name               types.String `tfsdk:"name"`
	Labels             types.Map    `tfsdk:"labels"`
	InferenceTokenType types.String `tfsdk:"inference_token_type"`
	CostCap            types.Object `tfsdk:"cost_cap"`
	KeyPrefix          types.String `tfsdk:"key_prefix"`
}

func (m *model) tfAttributesTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":                   types.Int64Type,
		"name":                 types.StringType,
		"key_prefix":           types.StringType,
		"labels":               types.MapType{ElemType: types.StringType},
		"inference_token_type": types.StringType,
		"cost_cap":             (&modelCostCap{}).tfType(),
	}
}

func (m *model) tfType() attr.Type {
	return basetypes.ObjectType{AttrTypes: m.tfAttributesTypes()}
}

var _ util.ModelFromAPI[*hcloud.InferenceToken] = &model{}
var _ util.ModelToTerraform[types.Object] = &model{}

func (m *model) FromAPI(ctx context.Context, hc *hcloud.InferenceToken) diag.Diagnostics {
	var diags diag.Diagnostics
	var newDiags diag.Diagnostics

	m.ID = types.Int64Value(hc.ID)
	m.Name = types.StringValue(hc.Name)

	m.Labels, newDiags = resourceutil.LabelsMapValueFrom(ctx, hc.Labels)
	diags.Append(newDiags...)

	m.InferenceTokenType = types.StringValue(hc.InferenceTokenType.Name)
	m.KeyPrefix = types.StringValue(hc.KeyPrefix)

	if hc.CostCap != nil {
		value := modelCostCap{}
		diags.Append(value.FromAPI(ctx, *hc.CostCap)...)

		m.CostCap, newDiags = value.ToTerraform(ctx)
		diags.Append(newDiags...)
	} else {
		value := modelCostCap{}
		m.CostCap = types.ObjectNull(value.tfAttributesTypes())
	}

	return diags
}

func (m *model) ToTerraform(ctx context.Context) (types.Object, diag.Diagnostics) {
	return types.ObjectValueFrom(ctx, m.tfAttributesTypes(), m)
}

type modelCostCap struct {
	Net types.String `tfsdk:"net"`
}

var _ util.ModelFromAPI[hcloud.Price] = &modelCostCap{}
var _ util.ModelFromTerraform[types.Object] = &modelCostCap{}
var _ util.ModelToTerraform[types.Object] = &modelCostCap{}

func (m *modelCostCap) tfAttributesTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"net": types.StringType,
	}
}

func (m *modelCostCap) tfType() attr.Type {
	return basetypes.ObjectType{AttrTypes: m.tfAttributesTypes()}
}

func (m *modelCostCap) FromAPI(_ context.Context, hc hcloud.Price) diag.Diagnostics {
	var diags diag.Diagnostics

	m.Net = types.StringValue(hc.Net)

	return diags
}

func (m *modelCostCap) ToTerraform(ctx context.Context) (types.Object, diag.Diagnostics) {
	return types.ObjectValueFrom(ctx, m.tfAttributesTypes(), m)
}

func (m *modelCostCap) FromTerraform(ctx context.Context, tf types.Object) diag.Diagnostics {
	return tf.As(ctx, m, basetypes.ObjectAsOptions{})
}
