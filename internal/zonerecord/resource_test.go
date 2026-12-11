package zonerecord_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/require"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/schema"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/teste2e"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testmux"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/zone"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/zonerecord"
)

func TestAccZoneRecordResource(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	zones := zone.NewBlueprint(t)

	resA1 := &zonerecord.RData{
		Zone: zones.ZoneA.TFID() + ".name",
		ZoneRRSet: schema.ZoneRRSet{
			Name: "www",
			Type: "A",
			Records: []schema.ZoneRRSetRecord{
				{Value: "201.42.91.36", Comment: "some web server"},
			},
		},
	}
	resA1.SetRName("record_a")

	resB1 := &zonerecord.RData{
		Zone: zones.ZoneA.TFID() + ".name",
		ZoneRRSet: schema.ZoneRRSet{
			Name: "www",
			Type: "A",
			Records: []schema.ZoneRRSetRecord{
				{Value: "201.42.91.37", Comment: "some other server"},
			},
		},
	}
	resB1.SetRName("record_b")

	resA2 := testtemplate.DeepCopy(t, resA1)
	resA2.Records[0].Value = "42.42.91.35"
	resA2.Records[0].Comment = ""

	resB2 := testtemplate.DeepCopy(t, resB1)
	resB2.Records[0].Comment = "updated comment"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(zone.ResourceType, zone.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", zones.ZoneA,
					"testdata/r/hcloud_zone_record", resA1,
					"testdata/r/hcloud_zone_record", resB1,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resA1.TFID(), plancheck.ResourceActionCreate),
						plancheck.ExpectResourceAction(resB1.TFID(), plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(resA1.TFID(), zonerecord.GetAPIResource()),
					testsupport.CheckAPIResourcePresent(resB1.TFID(), zonerecord.GetAPIResource()),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resA1.TFID(), tfjsonpath.New("name"), knownvalue.StringExact("www")),
					statecheck.ExpectKnownValue(resA1.TFID(), tfjsonpath.New("type"), knownvalue.StringExact("A")),
					statecheck.ExpectKnownValue(resA1.TFID(), tfjsonpath.New("value"), knownvalue.StringExact("201.42.91.36")),
					statecheck.ExpectKnownValue(resA1.TFID(), tfjsonpath.New("comment"), knownvalue.StringExact("some web server")),

					statecheck.ExpectKnownValue(resB1.TFID(), tfjsonpath.New("name"), knownvalue.StringExact("www")),
					statecheck.ExpectKnownValue(resB1.TFID(), tfjsonpath.New("type"), knownvalue.StringExact("A")),
					statecheck.ExpectKnownValue(resB1.TFID(), tfjsonpath.New("value"), knownvalue.StringExact("201.42.91.37")),
					statecheck.ExpectKnownValue(resB1.TFID(), tfjsonpath.New("comment"), knownvalue.StringExact("some other server")),
				},
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", zones.ZoneA,
					"testdata/r/hcloud_zone_record", resA2,
					"testdata/r/hcloud_zone_record", resB2,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resA2.TFID(), plancheck.ResourceActionReplace),
						plancheck.ExpectResourceAction(resB2.TFID(), plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(resA2.TFID(), zonerecord.GetAPIResource()),
					testsupport.CheckAPIResourcePresent(resB2.TFID(), zonerecord.GetAPIResource()),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resA2.TFID(), tfjsonpath.New("name"), knownvalue.StringExact("www")),
					statecheck.ExpectKnownValue(resA2.TFID(), tfjsonpath.New("type"), knownvalue.StringExact("A")),
					statecheck.ExpectKnownValue(resA2.TFID(), tfjsonpath.New("value"), knownvalue.StringExact("42.42.91.35")),
					statecheck.ExpectKnownValue(resA2.TFID(), tfjsonpath.New("comment"), knownvalue.StringExact("")),

					statecheck.ExpectKnownValue(resB2.TFID(), tfjsonpath.New("name"), knownvalue.StringExact("www")),
					statecheck.ExpectKnownValue(resB2.TFID(), tfjsonpath.New("type"), knownvalue.StringExact("A")),
					statecheck.ExpectKnownValue(resB2.TFID(), tfjsonpath.New("value"), knownvalue.StringExact("201.42.91.37")),
					statecheck.ExpectKnownValue(resB2.TFID(), tfjsonpath.New("comment"), knownvalue.StringExact("updated comment")),
				},
			},
		},
	})
}

func TestAccZoneRecordResource_ChangedExternally(t *testing.T) {
	// Regression test for https://github.com/hetznercloud/terraform-provider-hcloud/issues/1483
	// Must be run with an older version of opentofu, e.g. tofu v1.11.6
	tmplMan := testtemplate.Manager{}

	zones := zone.NewBlueprint(t)

	res := &zonerecord.RData{
		Zone: zones.ZoneA.TFID() + ".name",
		ZoneRRSet: schema.ZoneRRSet{
			Name: "www",
			Type: "A",
			Records: []schema.ZoneRRSetRecord{
				{Value: "127.0.0.1", Comment: "initial"},
			},
		},
	}
	res.SetRName("record")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(zone.ResourceType, zone.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", zones.ZoneA,
					"testdata/r/hcloud_zone_record", res,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res.TFID(), plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res.TFID(), tfjsonpath.New("name"), knownvalue.StringExact("www")),
					statecheck.ExpectKnownValue(res.TFID(), tfjsonpath.New("type"), knownvalue.StringExact("A")),
					statecheck.ExpectKnownValue(res.TFID(), tfjsonpath.New("value"), knownvalue.StringExact("127.0.0.1")),
				},
			},
			{
				PreConfig: func() {
					ctx := t.Context()
					client, err := testsupport.CreateClient()
					require.NoError(t, err, "failed to create client")

					rrset := &hcloud.ZoneRRSet{
						Zone: &hcloud.Zone{Name: zones.ZoneA.Name},
						Name: res.ZoneRRSet.Name,
						Type: hcloud.ZoneRRSetType(res.ZoneRRSet.Type),
					}

					action, _, err := client.Zone.SetRRSetRecords(ctx, rrset, hcloud.ZoneRRSetSetRecordsOpts{
						Records: []hcloud.ZoneRRSetRecord{{Value: "192.168.1.10", Comment: "changed"}},
					})
					require.NoError(t, err, "failed to trigger set rrset records")

					err = client.Action.WaitFor(ctx, action)
					require.NoError(t, err, "failed to set rrset records")
				},
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", zones.ZoneA,
					"testdata/r/hcloud_zone_record", res,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res.TFID(), plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res.TFID(), tfjsonpath.New("name"), knownvalue.StringExact("www")),
					statecheck.ExpectKnownValue(res.TFID(), tfjsonpath.New("type"), knownvalue.StringExact("A")),
					statecheck.ExpectKnownValue(res.TFID(), tfjsonpath.New("value"), knownvalue.StringExact("127.0.0.1")),
				},
			},
		},
	})
}
