package networkroute

import (
	"fmt"

	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

type RData struct {
	testtemplate.DataCommon

	NetworkID   string
	Destination string
	Gateway     string
}

func (d *RData) TFID() string {
	return fmt.Sprintf("%s.%s", ResourceType, d.RName())
}
