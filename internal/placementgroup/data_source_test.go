package placementgroup_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/placementgroup"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/teste2e"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testmux"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

func TestAccPlacementGroupDataSource(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	var hcPlacementGroup hcloud.PlacementGroup

	pgs := placementgroup.NewBlueprint(t)

	byID := &placementgroup.DData{
		PlacementGroupID: pgs.PlacementGroupA.TFID() + ".id",
	}
	byID.SetRName("by_id")

	byName := &placementgroup.DData{
		PlacementGroupName: pgs.PlacementGroupA.TFID() + ".name",
	}
	byName.SetRName("by_name")

	byLabel := &placementgroup.DData{
		LabelSelector: fmt.Sprintf(`key=${%s.labels["key"]}`, pgs.PlacementGroupA.TFID()),
	}
	byLabel.SetRName("by_label")

	configStateChecks := func(tfID string) []statecheck.StateCheck {
		return []statecheck.StateCheck{
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("id"), testsupport.Int64ExactFromFunc(func() int64 { return hcPlacementGroup.ID })),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("name"), knownvalue.StringExact(pgs.PlacementGroupA.Name)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("type"), knownvalue.StringExact(pgs.PlacementGroupA.Type)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact(pgs.PlacementGroupA.Labels["key"])})),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("servers"), knownvalue.SetExact([]knownvalue.Check{})),
		}
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(placementgroup.ResourceType, placementgroup.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_placement_group", pgs.PlacementGroupA,
				),
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(pgs.PlacementGroupA.TFID(), testsupport.CopyAPIResource(&hcPlacementGroup, placementgroup.GetAPIResource())),
				),
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_placement_group", pgs.PlacementGroupA,
					"testdata/d/hcloud_placement_group", byID,
					"testdata/d/hcloud_placement_group", byName,
					"testdata/d/hcloud_placement_group", byLabel,
				),
				ConfigStateChecks: slices.Concat(
					configStateChecks(byID.TFID()),
					configStateChecks(byName.TFID()),
					configStateChecks(byLabel.TFID()),
				),
			},
		},
	})
}
