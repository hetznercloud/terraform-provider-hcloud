package inferencetokentype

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
	ID          types.Int64  `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Kind        types.String `tfsdk:"kind"`
	Description types.String `tfsdk:"description"`
	Available   types.Bool   `tfsdk:"available"`

	deprecation.DeprecationModel
}

func (m *model) tfAttributesTypes() map[string]attr.Type {
	return merge.Maps(map[string]attr.Type{
		"id":          types.Int64Type,
		"name":        types.StringType,
		"kind":        types.StringType,
		"description": types.StringType,
		"available":   types.BoolType,
	},
		deprecation.AttrTypes(),
	)
}

func (m *model) tfType() attr.Type {
	return basetypes.ObjectType{AttrTypes: m.tfAttributesTypes()}
}

var _ util.ModelFromAPI[*hcloud.InferenceTokenType] = &model{}
var _ util.ModelToTerraform[types.Object] = &model{}

func (m *model) FromAPI(ctx context.Context, hc *hcloud.InferenceTokenType) diag.Diagnostics {
	var diags diag.Diagnostics
	var newDiags diag.Diagnostics

	m.ID = types.Int64Value(hc.ID)
	m.Name = types.StringValue(hc.Name)
	m.Kind = types.StringValue(string(hc.Kind))
	m.Description = types.StringValue(hc.Description)
	m.Available = types.BoolValue(hc.Available)

	m.DeprecationModel, newDiags = deprecation.NewDeprecationModel(ctx, hc)
	diags.Append(newDiags...)

	return diags
}

func (m *model) ToTerraform(ctx context.Context) (types.Object, diag.Diagnostics) {
	return types.ObjectValueFrom(ctx, m.tfAttributesTypes(), m)
}
