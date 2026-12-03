package volume

import (
	"context"
	"fmt"
	"testing"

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

// ByID returns a function that obtains a Volume by its ID.
func ByID(t *testing.T, fl *hcloud.Volume) func(*hcloud.Client, int64) bool {
	return func(c *hcloud.Client, id int64) bool {
		found, _, err := c.Volume.GetByID(context.Background(), id)
		if err != nil {
			t.Fatalf("find floating ip %d: %v", id, err)
		}
		if found == nil {
			return false
		}
		if fl != nil {
			*fl = *found
		}
		return true
	}
}

// DData defines the fields for the "testdata/d/hcloud_volume"
// template.
type DData struct {
	testtemplate.DataCommon

	VolumeID      string
	VolumeName    string
	LabelSelector string
}

// TFID returns the data source identifier.
func (d *DData) TFID() string {
	return fmt.Sprintf("data.%s.%s", DataSourceType, d.RName())
}

// DData defines the fields for the "testdata/d/hcloud_volumes"
// template.
type DDataList struct {
	testtemplate.DataCommon

	LabelSelector string
}

// TFID returns the data source identifier.
func (d *DDataList) TFID() string {
	return fmt.Sprintf("data.%s.%s", DataSourceListType, d.RName())
}

// RData defines the fields for the "testdata/r/hcloud_volume" template.
type RData struct {
	testtemplate.DataCommon

	Name         string
	Size         int
	LocationName string
	Labels       map[string]string
	ServerID     string

	Raw string
}

// TFID returns the resource identifier.
func (d *RData) TFID() string {
	return fmt.Sprintf("%s.%s", ResourceType, d.RName())
}
