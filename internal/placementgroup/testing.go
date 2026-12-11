package placementgroup

import (
	"context"
	"fmt"
	"testing"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/kit/randutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

// GetAPIResource returns a [testsupport.GetAPIResourceFunc] for [hcloud.PlacementGroup].
func GetAPIResource() testsupport.GetAPIResourceFunc[hcloud.PlacementGroup] {
	return func(c *hcloud.Client, attrs map[string]string) (*hcloud.PlacementGroup, error) {
		result, _, err := c.PlacementGroup.Get(context.Background(), attrs["id"])
		return result, err
	}
}

type DData struct {
	testtemplate.DataCommon

	PlacementGroupID   string
	PlacementGroupName string
	LabelSelector      string
}

func (d *DData) TFID() string {
	return fmt.Sprintf("data.%s.%s", DataSourceType, d.RName())
}

type DDataList struct {
	testtemplate.DataCommon

	LabelSelector string
}

func (d *DDataList) TFID() string {
	return fmt.Sprintf("data.%s.%s", DataSourceListType, d.RName())
}

type RData struct {
	testtemplate.DataCommon

	Name   string
	Labels map[string]string
	Type   string
}

func (d *RData) TFID() string {
	return fmt.Sprintf("%s.%s", ResourceType, d.RName())
}

type Blueprint struct {
	PlacementGroupA *RData
	PlacementGroupB *RData
}

func NewBlueprint(t *testing.T) *Blueprint {
	t.Helper()

	b := &Blueprint{}

	b.PlacementGroupA = &RData{
		Name:   "a-" + randutil.GenerateID(),
		Type:   "spread",
		Labels: map[string]string{"key": randutil.GenerateID()},
	}
	b.PlacementGroupA.SetRName("a")

	b.PlacementGroupB = &RData{
		Name:   "b-" + randutil.GenerateID(),
		Type:   "spread",
		Labels: map[string]string{"key": randutil.GenerateID()},
	}
	b.PlacementGroupB.SetRName("b")

	return b
}
