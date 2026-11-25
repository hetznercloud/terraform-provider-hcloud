package floatingip

import (
	"context"
	"fmt"
	"testing"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

// GetAPIResource returns a [testsupport.GetAPIResourceFunc] for [hcloud.FloatingIP].
func GetAPIResource() testsupport.GetAPIResourceFunc[hcloud.FloatingIP] {
	return func(c *hcloud.Client, attrs map[string]string) (*hcloud.FloatingIP, error) {
		result, _, err := c.FloatingIP.Get(context.Background(), attrs["id"])
		return result, err
	}
}

// ByID returns a function that obtains a Floating IP by its ID.
func ByID(t *testing.T, fl *hcloud.FloatingIP) func(*hcloud.Client, int64) bool {
	return func(c *hcloud.Client, id int64) bool {
		found, _, err := c.FloatingIP.GetByID(context.Background(), id)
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

type DData struct {
	testtemplate.DataCommon

	FloatingIPID   string
	FloatingIPName string
	FloatingIPIP   string
	LabelSelector  string
	Raw            string
}

func (d *DData) TFID() string {
	return fmt.Sprintf("data.%s.%s", DataSourceType, d.RName())
}

type DDataList struct {
	testtemplate.DataCommon

	LabelSelector string
	Raw           string
}

func (d *DDataList) TFID() string {
	return fmt.Sprintf("data.%s.%s", DataSourceListType, d.RName())
}

type RData struct {
	testtemplate.DataCommon

	Name             string
	Type             string
	HomeLocationName string
	ServerID         string
	Labels           map[string]string
	DeleteProtection bool
}

func (d *RData) TFID() string {
	return fmt.Sprintf("%s.%s", ResourceType, d.RName())
}
