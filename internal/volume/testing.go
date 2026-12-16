package volume

import (
	"context"
	"fmt"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

// GetAPIResource returns a [testsupport.GetAPIResourceFunc] for [hcloud.Volume].
func GetAPIResource() testsupport.GetAPIResourceFunc[hcloud.Volume] {
	return func(c *hcloud.Client, attrs map[string]string) (*hcloud.Volume, error) {
		result, _, err := c.Volume.Get(context.Background(), attrs["id"])
		return result, err
	}
}

type DData struct {
	testtemplate.DataCommon

	VolumeID      string
	VolumeName    string
	LabelSelector string

	Raw string
}

func (d *DData) TFID() string {
	return fmt.Sprintf("data.%s.%s", DataSourceType, d.RName())
}

type DDataList struct {
	testtemplate.DataCommon

	LabelSelector string

	Raw string
}

func (d *DDataList) TFID() string {
	return fmt.Sprintf("data.%s.%s", DataSourceListType, d.RName())
}

type RData struct {
	testtemplate.DataCommon

	Name         string
	Size         int
	LocationName string
	Labels       map[string]string
	ServerID     string

	Raw string
}

func (d *RData) TFID() string {
	return fmt.Sprintf("%s.%s", ResourceType, d.RName())
}
