package zonerrset_test

import (
	"fmt"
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
	"github.com/hetznercloud/terraform-provider-hcloud/internal/zonerrset"
)

func TestAccZoneRRSetResource(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	zones := zone.NewBlueprint(t)

	res1 := &zonerrset.RData{
		Zone: zones.ZoneA.TFID() + ".name",
		ZoneRRSet: schema.ZoneRRSet{
			Name:   "www",
			Type:   "A",
			Labels: map[string]string{"key": "value"},
			TTL:    new(10800),
			Records: []schema.ZoneRRSetRecord{
				{Value: "201.42.91.35"},
				{Value: "201.42.91.36", Comment: "some web server"},
			},
		},
		Raw: `change_protection = true`,
	}
	res1.SetRName("main")

	res2 := testtemplate.DeepCopy(t, res1)
	res2.Labels = map[string]string{"key": "changed"}
	res2.TTL = new(600)
	res2.Records = []schema.ZoneRRSetRecord{
		{Value: "42.42.91.35"},
		{Value: "42.42.91.36", Comment: "some web server"},
	}
	res2.Raw = `change_protection = false`

	res3 := testtemplate.DeepCopy(t, res2)
	res3.Labels = nil
	res3.TTL = nil
	res3.Raw = ""

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(zone.ResourceType, zone.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", zones.ZoneA,
					"testdata/r/hcloud_zone_rrset", res1,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res1.TFID(), plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res1.TFID(), zonerrset.GetAPIResource()),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("zone"), knownvalue.StringExact(zones.ZoneA.Name)),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("id"), knownvalue.StringExact("www/A")),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("name"), knownvalue.StringExact("www")),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("type"), knownvalue.StringExact("A")),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact("value")})),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("ttl"), knownvalue.Int32Exact(10800)),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("change_protection"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("records"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"value":   knownvalue.StringExact("201.42.91.35"),
							"comment": knownvalue.Null(),
						}),
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"value":   knownvalue.StringExact("201.42.91.36"),
							"comment": knownvalue.StringExact("some web server"),
						}),
					})),
				},
			},
			{
				ResourceName:      res1.TFID(),
				ImportStateId:     fmt.Sprintf("%s/%s/%s", zones.ZoneA.Name, res1.Name, res1.Type),
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", zones.ZoneA,
					"testdata/r/hcloud_zone_rrset", res2,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res2.TFID(), plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("zone"), knownvalue.StringExact(zones.ZoneA.Name)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("id"), knownvalue.StringExact("www/A")),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("name"), knownvalue.StringExact("www")),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("type"), knownvalue.StringExact("A")),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact("changed")})),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("ttl"), knownvalue.Int32Exact(600)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("change_protection"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("records"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"value":   knownvalue.StringExact("42.42.91.35"),
							"comment": knownvalue.Null(),
						}),
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"value":   knownvalue.StringExact("42.42.91.36"),
							"comment": knownvalue.StringExact("some web server"),
						}),
					})),
				},
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", zones.ZoneA,
					"testdata/r/hcloud_zone_rrset", res3,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res3.TFID(), plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("zone"), knownvalue.StringExact(zones.ZoneA.Name)),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("id"), knownvalue.StringExact("www/A")),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("name"), knownvalue.StringExact("www")),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("type"), knownvalue.StringExact("A")),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{})),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("ttl"), knownvalue.Null()),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("change_protection"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("records"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"value":   knownvalue.StringExact("42.42.91.35"),
							"comment": knownvalue.Null(),
						}),
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"value":   knownvalue.StringExact("42.42.91.36"),
							"comment": knownvalue.StringExact("some web server"),
						}),
					})),
				},
			},
		},
	})
}

func TestAccZoneRRSetResource_SOA(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	zones := zone.NewBlueprint(t)

	res1 := &zonerrset.RData{
		Zone: zones.ZoneA.TFID() + ".name",
		ZoneRRSet: schema.ZoneRRSet{
			Name: "@",
			Type: "SOA",
			Records: []schema.ZoneRRSetRecord{
				{Value: "hydrogen.ns.hetzner.com. dns.hetzner.com. 0 86400 10800 3600000 3600"},
			},
		},
	}
	res1.SetRName("soa")

	res2 := testtemplate.DeepCopy(t, res1)
	res2.Records = []schema.ZoneRRSetRecord{
		{Value: "hydrogen.ns.hetzner.com. dns.hetzner.com. 0 86400 10800 3600000 600"},
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(zone.ResourceType, zone.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", zones.ZoneA,
					"testdata/r/hcloud_zone_rrset", res1,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res1.TFID(), plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res1.TFID(), zonerrset.GetAPIResource()),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("id"), knownvalue.StringExact("@/SOA")),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("records"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"value":   knownvalue.StringExact("hydrogen.ns.hetzner.com. dns.hetzner.com. 0 86400 10800 3600000 3600"),
							"comment": knownvalue.Null(),
						}),
					})),
				},
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", zones.ZoneA,
					"testdata/r/hcloud_zone_rrset", res2,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res2.TFID(), plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("id"), knownvalue.StringExact("@/SOA")),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("records"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"value":   knownvalue.StringExact("hydrogen.ns.hetzner.com. dns.hetzner.com. 0 86400 10800 3600000 600"),
							"comment": knownvalue.Null(),
						}),
					})),
				},
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", zones.ZoneA,
					"testdata/r/hcloud_zone_rrset", res2,
				),
				PlanOnly: true,
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", zones.ZoneA,
					"testdata/r/hcloud_zone_rrset", res2,
				),
				Destroy: true,
			},
		},
	})
}

func TestOverrideRecordsSOASerial(t *testing.T) {
	testCases := []struct {
		desc        string
		givenType   hcloud.ZoneRRSetType
		givenRecord hcloud.ZoneRRSetRecord
		wantRecord  hcloud.ZoneRRSetRecord
	}{
		{
			desc:        "valid",
			givenType:   hcloud.ZoneRRSetTypeSOA,
			givenRecord: hcloud.ZoneRRSetRecord{Value: `hydrogen.ns.hetzner.com. dns.hetzner.com. 2025102103 86400 10800 3600000 3600`},
			wantRecord:  hcloud.ZoneRRSetRecord{Value: `hydrogen.ns.hetzner.com. dns.hetzner.com. 0 86400 10800 3600000 3600`},
		},
		{
			desc:        "valid minimal",
			givenType:   hcloud.ZoneRRSetTypeSOA,
			givenRecord: hcloud.ZoneRRSetRecord{Value: `hydrogen.ns.hetzner.com. dns.hetzner.com. 2025102103`},
			wantRecord:  hcloud.ZoneRRSetRecord{Value: `hydrogen.ns.hetzner.com. dns.hetzner.com. 0`},
		},
		{
			desc:        "invalid",
			givenType:   hcloud.ZoneRRSetTypeSOA,
			givenRecord: hcloud.ZoneRRSetRecord{Value: `hydrogen.ns.hetzner.com. dns.hetzner.com.`},
			wantRecord:  hcloud.ZoneRRSetRecord{Value: `hydrogen.ns.hetzner.com. dns.hetzner.com.`},
		},
		{
			desc:        "skipped",
			givenType:   hcloud.ZoneRRSetTypeTXT,
			givenRecord: hcloud.ZoneRRSetRecord{Value: `"one" "two" "three" "four"`},
			wantRecord:  hcloud.ZoneRRSetRecord{Value: `"one" "two" "three" "four"`},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.desc, func(t *testing.T) {
			rrset := &hcloud.ZoneRRSet{
				Type:    testCase.givenType,
				Records: []hcloud.ZoneRRSetRecord{testCase.givenRecord},
			}
			zonerrset.OverrideRecordsSOASerial(rrset)

			require.Equal(t, testCase.wantRecord, rrset.Records[0])
		})
	}
}
