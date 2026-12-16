package volumeattachment

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/util/typeutil"
)

type model struct {
	ID        types.String `tfsdk:"id"`
	VolumeID  types.Int64  `tfsdk:"volume_id"`
	ServerID  types.Int64  `tfsdk:"server_id"`
	Automount types.Bool   `tfsdk:"automount"`
}

var _ util.ModelFromAPI[*hcloud.Volume] = &model{}

func (m *model) FromAPI(_ context.Context, hc *hcloud.Volume) diag.Diagnostics {
	var diags diag.Diagnostics

	m.ID = typeutil.IDStringValue(hc.ID)
	m.VolumeID = types.Int64Value(hc.ID)

	if hc.Server != nil {
		m.ServerID = types.Int64Value(hc.Server.ID)
	} else {
		m.ServerID = types.Int64Null()
	}

	return diags
}
