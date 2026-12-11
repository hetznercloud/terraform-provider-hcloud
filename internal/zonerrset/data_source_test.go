package zonerrset_test

import (
	"slices"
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

func TestAccZoneRRSetDataSource(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	zones := zone.NewBlueprint(t)

	res := &zonerrset.RData{
		Zone: zones.ZoneA.TFID() + ".name",
		ZoneRRSet: schema.ZoneRRSet{
			Name:   "www",
			Type:   "A",
			Labels: map[string]string{"key": randutil.GenerateID()},
			TTL:    new(10800),
			Records: []schema.ZoneRRSetRecord{
				{Value: "201.42.91.35"},
				{Value: "201.42.91.36", Comment: "some web server"},
			},
		},
	}
	res.SetRName("main")

	byID := &zonerrset.DData{
		Zone: res.Zone,
		ID:   res.TFID() + ".id",
	}
	byID.SetRName("by_id")

	byNameAndType := &zonerrset.DData{
		Zone: res.Zone,
		Name: res.TFID() + ".name",
		Type: res.TFID() + ".type",
	}
	byNameAndType.SetRName("by_name_and_type")

	byLabel := &zonerrset.DData{
		Zone:          res.Zone,
		LabelSelector: labelutil.Selector(res.Labels),
	}
	byLabel.SetRName("by_label")

	configStateChecks := func(tfID string) []statecheck.StateCheck {
		return []statecheck.StateCheck{
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("zone"), knownvalue.StringExact(zones.ZoneA.Name)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("id"), knownvalue.StringExact("www/A")),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("name"), knownvalue.StringExact("www")),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("type"), knownvalue.StringExact("A")),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact(res.Labels["key"])})),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("ttl"), knownvalue.Int32Exact(10800)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("change_protection"), knownvalue.Bool(false)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("records"), knownvalue.SetExact([]knownvalue.Check{
				knownvalue.ObjectExact(map[string]knownvalue.Check{
					"value":   knownvalue.StringExact("201.42.91.35"),
					"comment": knownvalue.Null(),
				}),
				knownvalue.ObjectExact(map[string]knownvalue.Check{
					"value":   knownvalue.StringExact("201.42.91.36"),
					"comment": knownvalue.StringExact("some web server"),
				}),
			})),
		}
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(zone.ResourceType, zone.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", zones.ZoneA,
					"testdata/r/hcloud_zone_rrset", res,
				),
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res.TFID(), zonerrset.GetAPIResource()),
				),
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", zones.ZoneA,
					"testdata/r/hcloud_zone_rrset", res,
					"testdata/d/hcloud_zone_rrset", byID,
					"testdata/d/hcloud_zone_rrset", byNameAndType,
					"testdata/d/hcloud_zone_rrset", byLabel,
				),
				ConfigStateChecks: slices.Concat(
					configStateChecks(byID.TFID()),
					configStateChecks(byNameAndType.TFID()),
					configStateChecks(byLabel.TFID()),
				),
			},
		},
	})
}
