package zone

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/kit/randutil"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/schema"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

// RegistrarRegexp matches valid registrar values in tests. Registrar is
// resolved by an async operation not bound to zone creation, so it may be
// "other" or "unknown" depending on timing.
var RegistrarRegexp = regexp.MustCompile(`^(other|unknown)$`)

// GetAPIResource returns a [testsupport.GetAPIResourceFunc] for [hcloud.Zone].
func GetAPIResource() testsupport.GetAPIResourceFunc[hcloud.Zone] {
	return func(c *hcloud.Client, attrs map[string]string) (*hcloud.Zone, error) {
		result, _, err := c.Zone.Get(context.Background(), attrs["id"])
		return result, err
	}
}

// DData defines the fields for the "testdata/d/hcloud_zone" template.
type DData struct {
	testtemplate.DataCommon

	ID            string
	Name          string
	Type          string
	LabelSelector string
}

// TFID returns the data source identifier.
func (d *DData) TFID() string {
	return fmt.Sprintf("data.%s.%s", DataSourceType, d.RName())
}

// DDataList defines the fields for the "testdata/d/hcloud_zones" template.
type DDataList struct {
	testtemplate.DataCommon

	LabelSelector string
}

// TFID returns the data source identifier.
func (d *DDataList) TFID() string {
	return fmt.Sprintf("data.%s.%s", DataSourceListType, d.RName())
}

// RData defines the fields for the "testdata/r/hcloud_zone" template.
type RData struct {
	testtemplate.DataCommon
	schema.Zone
	Raw string
}

// TFID returns the resource identifier.
func (d *RData) TFID() string {
	return fmt.Sprintf("%s.%s", ResourceType, d.RName())
}

type Blueprint struct {
	ZoneA *RData
	ZoneB *RData
}

func NewBlueprint(t *testing.T) *Blueprint {
	t.Helper()

	b := &Blueprint{}

	b.ZoneA = &RData{
		Zone: schema.Zone{
			Name:   fmt.Sprintf("a-%s.com", randutil.GenerateID()),
			Mode:   "primary",
			Labels: map[string]string{"key": randutil.GenerateID()},
		},
	}
	b.ZoneA.SetRName("a")

	b.ZoneB = &RData{
		Zone: schema.Zone{
			Name:   fmt.Sprintf("b-%s.com", randutil.GenerateID()),
			Mode:   "primary",
			Labels: map[string]string{"key": randutil.GenerateID()},
		},
	}
	b.ZoneB.SetRName("b")

	return b
}
