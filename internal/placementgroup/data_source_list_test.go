package placementgroup_test

import (
	"fmt"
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

func TestAccPlacementGroupDataSourceList(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	var hcPlacementGroup hcloud.PlacementGroup

	pgs := placementgroup.NewBlueprint(t)

	byLabel := &placementgroup.DDataList{
		LabelSelector: fmt.Sprintf(`key=${%s.labels["key"]}`, pgs.PlacementGroupA.TFID()),
	}
	byLabel.SetRName("by_label")

	all := &placementgroup.DDataList{}
	all.SetRName("all")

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
					"testdata/d/hcloud_placement_groups", byLabel,
					"testdata/d/hcloud_placement_groups", all,
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("placement_groups").AtSliceIndex(0).AtMapKey("id"), testsupport.Int64ExactFromFunc(func() int64 { return hcPlacementGroup.ID })),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("placement_groups").AtSliceIndex(0).AtMapKey("name"), knownvalue.StringExact(pgs.PlacementGroupA.Name)),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("placement_groups").AtSliceIndex(0).AtMapKey("type"), knownvalue.StringExact(pgs.PlacementGroupA.Type)),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("placement_groups").AtSliceIndex(0).AtMapKey("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact(pgs.PlacementGroupA.Labels["key"])})),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("placement_groups").AtSliceIndex(0).AtMapKey("servers"), knownvalue.SetExact([]knownvalue.Check{})),

					statecheck.ExpectKnownValue(all.TFID(), tfjsonpath.New("placement_groups"), knownvalue.NotNull()),
				},
			},
		},
	})
}
