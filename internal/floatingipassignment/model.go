package floatingipassignment

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util"
)

type model struct {
	ID           types.Int64 `tfsdk:"id"`
	FloatingIPID types.Int64 `tfsdk:"floating_ip_id"`
	ServerID     types.Int64 `tfsdk:"server_id"`
}

var _ util.ModelFromAPI[*hcloud.FloatingIP] = &model{}
var _ util.ModelToTerraform[types.Object] = &model{}

func (m *model) tfAttributesTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":          types.Int64Type,
		"floating_id": types.Int64Type,
		"server_id":   types.Int64Type,
	}
}

func (m *model) tfType() attr.Type {
	return basetypes.ObjectType{AttrTypes: m.tfAttributesTypes()}
}

func (m *model) FromAPI(ctx context.Context, hc *hcloud.FloatingIP) diag.Diagnostics {
	var diags diag.Diagnostics

	m.ID = types.Int64Value(hc.ID)
	m.FloatingIPID = types.Int64Value(hc.ID)
	if hc.Server != nil {
		m.ServerID = types.Int64Value(hc.Server.ID)
	}

	return diags
}

func (m *model) ToTerraform(ctx context.Context) (types.Object, diag.Diagnostics) {
	return types.ObjectValueFrom(ctx, m.tfAttributesTypes(), m)
}
