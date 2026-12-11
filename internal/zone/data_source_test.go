package zone_test

import (
	"slices"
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

func TestAccZoneDataSource(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	var hcZone hcloud.Zone

	zones := zone.NewBlueprint(t)

	byID := &zone.DData{
		ID: zones.ZoneA.TFID() + ".id",
	}
	byID.SetRName("by_id")

	byName := &zone.DData{
		Name: zones.ZoneA.TFID() + ".name",
	}
	byName.SetRName("by_name")

	byLabel := &zone.DData{
		LabelSelector: labelutil.Selector(zones.ZoneA.Labels),
	}
	byLabel.SetRName("by_label")

	configStateChecks := func(tfID string) []statecheck.StateCheck {
		return []statecheck.StateCheck{
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("id"), testsupport.Int64ExactFromFunc(func() int64 { return hcZone.ID })),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("name"), knownvalue.StringExact(zones.ZoneA.Name)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("mode"), knownvalue.StringExact("primary")),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("ttl"), knownvalue.Int32Exact(3600)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact(zones.ZoneA.Labels["key"])})),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("delete_protection"), knownvalue.Bool(false)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("primary_nameservers"), knownvalue.ListExact([]knownvalue.Check{})),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("authoritative_nameservers").AtMapKey("assigned"), knownvalue.ListSizeExact(3)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("registrar"), knownvalue.StringRegexp(zone.RegistrarRegexp)),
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
				),
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(zones.ZoneA.TFID(), testsupport.CopyAPIResource(&hcZone, zone.GetAPIResource())),
				),
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", zones.ZoneA,
					"testdata/d/hcloud_zone", byID,
					"testdata/d/hcloud_zone", byName,
					"testdata/d/hcloud_zone", byLabel,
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
