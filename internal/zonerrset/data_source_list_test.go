package zonerrset_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/kit/randutil"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/labelutil"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/schema"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/teste2e"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testmux"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/zone"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/zonerrset"
)

func TestAccZoneRRSetDataSourceList(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	zones := zone.NewBlueprint(t)

	res1 := &zonerrset.RData{
		Zone: zones.ZoneA.TFID() + ".name",
		ZoneRRSet: schema.ZoneRRSet{
			Name:   "www1",
			Type:   "A",
			Labels: map[string]string{"key": randutil.GenerateID()},
			Records: []schema.ZoneRRSetRecord{
				{Value: "201.42.91.35"},
				{Value: "201.42.91.36", Comment: "some web server"},
			},
		},
	}
	res1.SetRName("main1")

	res2 := testtemplate.DeepCopy(t, res1)
	res2.SetRName("main2")
	res2.Name = "www2"
	res2.Labels = map[string]string{"key": randutil.GenerateID()}

	byLabel := &zonerrset.DDataList{
		Zone:          zones.ZoneA.TFID() + ".name",
		LabelSelector: labelutil.Selector(res1.Labels),
	}
	byLabel.SetRName("by_label")

	all := &zonerrset.DDataList{
		Zone: zones.ZoneA.TFID() + ".name",
	}
	all.SetRName("all")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(zone.ResourceType, zone.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", zones.ZoneA,
					"testdata/r/hcloud_zone_rrset", res1,
					"testdata/r/hcloud_zone_rrset", res2,
				),
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res1.TFID(), zonerrset.GetAPIResource()),
					testsupport.CheckAPIResourcePresent(res2.TFID(), zonerrset.GetAPIResource()),
				),
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", zones.ZoneA,
					"testdata/r/hcloud_zone_rrset", res1,
					"testdata/r/hcloud_zone_rrset", res2,
					"testdata/d/hcloud_zone_rrsets", byLabel,
					"testdata/d/hcloud_zone_rrsets", all,
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("rrsets"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("rrsets").AtSliceIndex(0).AtMapKey("id"), knownvalue.StringExact("www1/A")),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("rrsets").AtSliceIndex(0).AtMapKey("name"), knownvalue.StringExact("www1")),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("rrsets").AtSliceIndex(0).AtMapKey("type"), knownvalue.StringExact("A")),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("rrsets").AtSliceIndex(0).AtMapKey("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact(res1.Labels["key"])})),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("rrsets").AtSliceIndex(0).AtMapKey("ttl"), knownvalue.Null()),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("rrsets").AtSliceIndex(0).AtMapKey("change_protection"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("rrsets").AtSliceIndex(0).AtMapKey("records"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"value":   knownvalue.StringExact("201.42.91.35"),
							"comment": knownvalue.Null(),
						}),
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"value":   knownvalue.StringExact("201.42.91.36"),
							"comment": knownvalue.StringExact("some web server"),
						}),
					})),

					// 4 because we include the NS and SOA records
					statecheck.ExpectKnownValue(all.TFID(), tfjsonpath.New("rrsets"), knownvalue.ListSizeExact(4)),
				},
			},
		},
	})
}
