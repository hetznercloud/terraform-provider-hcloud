package snapshot

import (
	"context"
	"fmt"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

// GetAPIResource returns a [testsupport.GetAPIResourceFunc] for [hcloud.Image].
func GetAPIResource() testsupport.GetAPIResourceFunc[hcloud.Image] {
	return func(c *hcloud.Client, attrs map[string]string) (*hcloud.Image, error) {
		result, _, err := c.Image.GetForArchitecture(context.Background(), attrs["id"], hcloud.ArchitectureX86)
		return result, err
	}
}

type RData struct {
	testtemplate.DataCommon

	ServerID    string
	Description string
	Labels      map[string]string
}

func (d *RData) TFID() string {
	return fmt.Sprintf("%s.%s", ResourceType, d.RName())
}
