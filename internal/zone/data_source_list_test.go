package zone_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/labelutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/teste2e"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testmux"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/zone"
)

func TestAccZoneDataSourceList(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	var hcZone hcloud.Zone

	zones := zone.NewBlueprint(t)

	byLabel := &zone.DDataList{
		LabelSelector: labelutil.Selector(zones.ZoneA.Labels),
	}
	byLabel.SetRName("by_label")

	all := &zone.DDataList{}
	all.SetRName("all")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(zone.ResourceType, zone.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", zones.ZoneA,
					"testdata/r/hcloud_zone", zones.ZoneB,
				),
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(zones.ZoneA.TFID(), testsupport.CopyAPIResource(&hcZone, zone.GetAPIResource())),
				),
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", zones.ZoneA,
					"testdata/r/hcloud_zone", zones.ZoneB,
					"testdata/d/hcloud_zones", byLabel,
					"testdata/d/hcloud_zones", all,
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("zones"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("zones").AtSliceIndex(0).AtMapKey("id"), testsupport.Int64ExactFromFunc(func() int64 { return hcZone.ID })),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("zones").AtSliceIndex(0).AtMapKey("name"), knownvalue.StringExact(zones.ZoneA.Name)),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("zones").AtSliceIndex(0).AtMapKey("mode"), knownvalue.StringExact("primary")),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("zones").AtSliceIndex(0).AtMapKey("ttl"), knownvalue.Int32Exact(3600)),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("zones").AtSliceIndex(0).AtMapKey("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact(zones.ZoneA.Labels["key"])})),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("zones").AtSliceIndex(0).AtMapKey("delete_protection"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("zones").AtSliceIndex(0).AtMapKey("primary_nameservers"), knownvalue.ListExact([]knownvalue.Check{})),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("zones").AtSliceIndex(0).AtMapKey("authoritative_nameservers").AtMapKey("assigned"), knownvalue.ListSizeExact(3)),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("zones").AtSliceIndex(0).AtMapKey("registrar"), knownvalue.StringRegexp(zone.RegistrarRegexp)),

					statecheck.ExpectKnownValue(all.TFID(), tfjsonpath.New("zones"), knownvalue.NotNull()),
				},
			},
		},
	})
}
