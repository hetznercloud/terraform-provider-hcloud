package placementgroup_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/kit/randutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/placementgroup"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/teste2e"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testmux"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

func TestAccPlacementGroupResource(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	var hcPlacementGroup hcloud.PlacementGroup

	res1 := &placementgroup.RData{
		Name:   "placement-group-" + randutil.GenerateID(),
		Type:   "spread",
		Labels: map[string]string{"key": "value"},
	}
	res1.SetRName("main")

	res2 := testtemplate.DeepCopy(t, res1)
	res2.Name += "-renamed"
	res2.Labels = map[string]string{"key": "changed"}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(placementgroup.ResourceType, placementgroup.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_placement_group", res1,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res1.TFID(), plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res1.TFID(), testsupport.CopyAPIResource(&hcPlacementGroup, placementgroup.GetAPIResource())),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("id"), testsupport.StringExactFromFunc(func() string { return fmt.Sprint(hcPlacementGroup.ID) })),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(res1.Name)),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("type"), knownvalue.StringExact(res1.Type)),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact("value")})),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("servers"), knownvalue.SetExact([]knownvalue.Check{})),
				},
			},
			{
				ResourceName:      res1.TFID(),
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_placement_group", res2,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res2.TFID(), plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("id"), testsupport.StringExactFromFunc(func() string { return fmt.Sprint(hcPlacementGroup.ID) })),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(res2.Name)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("type"), knownvalue.StringExact(res2.Type)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact("changed")})),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("servers"), knownvalue.SetExact([]knownvalue.Check{})),
				},
			},
		},
	})
}
