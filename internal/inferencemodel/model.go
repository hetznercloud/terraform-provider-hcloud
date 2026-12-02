package inferencemodel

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
	ID            types.Int64  `tfsdk:"id"`
	Name          types.String `tfsdk:"name"`
	Description   types.String `tfsdk:"description"`
	Category      types.String `tfsdk:"category"`
	Tasks         types.List   `tfsdk:"tasks"`
	Quantization  types.String `tfsdk:"quantization"`
	ParameterSize types.String `tfsdk:"parameter_size"`
	ContextSize   types.Int64  `tfsdk:"context_size"`

	deprecation.DeprecationModel
}

func (m *model) tfAttributesTypes() map[string]attr.Type {
	return merge.Maps(map[string]attr.Type{
		"id":             types.Int64Type,
		"name":           types.StringType,
		"description":    types.StringType,
		"category":       types.StringType,
		"tasks":          types.ListType{ElemType: types.StringType},
		"quantization":   types.StringType,
		"parameter_size": types.StringType,
		"context_size":   types.Int64Type,
	},
		deprecation.AttrTypes(),
	)
}

func (m *model) tfType() attr.Type {
	return basetypes.ObjectType{AttrTypes: m.tfAttributesTypes()}
}

var _ util.ModelFromAPI[*hcloud.InferenceModel] = &model{}
var _ util.ModelToTerraform[types.Object] = &model{}

func (m *model) FromAPI(ctx context.Context, hc *hcloud.InferenceModel) diag.Diagnostics {
	var diags diag.Diagnostics
	var newDiags diag.Diagnostics

	m.ID = types.Int64Value(hc.ID)
	m.Name = types.StringValue(hc.Name)
	m.Description = types.StringValue(hc.Description)

	if hc.Category == "" {
		m.Category = types.StringNull()
	} else {
		m.Category = types.StringValue(hc.Category)
	}

	if hc.Tasks == nil {
		m.Tasks = types.ListNull(types.StringType)
	} else {
		m.Tasks, newDiags = types.ListValueFrom(ctx, types.StringType, hc.Tasks)
		diags.Append(newDiags...)
	}

	m.Quantization = types.StringPointerValue(hc.Quantization)
	m.ParameterSize = types.StringPointerValue(hc.ParameterSize)
	m.ContextSize = types.Int64PointerValue(hc.ContextSize)

	m.DeprecationModel, newDiags = deprecation.NewDeprecationModel(ctx, hc)
	diags.Append(newDiags...)

	return diags
}

func (m *model) ToTerraform(ctx context.Context) (types.Object, diag.Diagnostics) {
	return types.ObjectValueFrom(ctx, m.tfAttributesTypes(), m)
}
