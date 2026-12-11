package zone_test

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
	"github.com/hetznercloud/hcloud-go/v2/hcloud/schema"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/teste2e"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testmux"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/zone"
)

func TestAccZoneResource_Primary(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	var hcZone hcloud.Zone

	res1 := &zone.RData{
		Zone: schema.Zone{
			Name:   fmt.Sprintf("zone-%s.com", randutil.GenerateID()),
			Mode:   "primary",
			Labels: map[string]string{"key": "value"},
			TTL:    10800,
		},
		Raw: `delete_protection = true`,
	}
	res1.SetRName("main")

	res2 := testtemplate.DeepCopy(t, res1)
	res2.Labels = map[string]string{"key": "changed"}
	res2.TTL = 600
	res2.Raw = `delete_protection = false`

	res3 := testtemplate.DeepCopy(t, res1)
	res3.Labels = nil
	res3.TTL = 0
	res3.Raw = ""

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(zone.ResourceType, zone.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", res1,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res1.TFID(), plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res1.TFID(), testsupport.CopyAPIResource(&hcZone, zone.GetAPIResource())),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("id"), testsupport.Int64ExactFromFunc(func() int64 { return hcZone.ID })),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(res1.Name)),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("mode"), knownvalue.StringExact("primary")),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("ttl"), knownvalue.Int32Exact(10800)),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact("value")})),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("delete_protection"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("primary_nameservers"), knownvalue.ListExact([]knownvalue.Check{})),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("authoritative_nameservers").AtMapKey("assigned"), knownvalue.ListSizeExact(3)),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("registrar"), knownvalue.StringRegexp(zone.RegistrarRegexp)),
				},
			},
			{
				ResourceName:      res1.TFID(),
				ImportStateId:     res1.Name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", res2,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res2.TFID(), plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("id"), testsupport.Int64ExactFromFunc(func() int64 { return hcZone.ID })),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(res2.Name)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("mode"), knownvalue.StringExact("primary")),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("ttl"), knownvalue.Int32Exact(600)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact("changed")})),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("delete_protection"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("primary_nameservers"), knownvalue.ListExact([]knownvalue.Check{})),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("authoritative_nameservers").AtMapKey("assigned"), knownvalue.ListSizeExact(3)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("registrar"), knownvalue.StringRegexp(zone.RegistrarRegexp)),
				},
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", res3,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res3.TFID(), plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("id"), testsupport.Int64ExactFromFunc(func() int64 { return hcZone.ID })),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(res3.Name)),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("mode"), knownvalue.StringExact("primary")),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("ttl"), knownvalue.Int32Exact(3600)),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{})),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("delete_protection"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("primary_nameservers"), knownvalue.ListExact([]knownvalue.Check{})),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("authoritative_nameservers").AtMapKey("assigned"), knownvalue.ListSizeExact(3)),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("registrar"), knownvalue.StringRegexp(zone.RegistrarRegexp)),
				},
			},
		},
	})
}

func TestAccZoneResource_Secondary(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	var hcZone hcloud.Zone

	res1 := &zone.RData{
		Zone: schema.Zone{
			Name: fmt.Sprintf("zone-%s.com", randutil.GenerateID()),
			Mode: "secondary",
			PrimaryNameservers: []schema.ZonePrimaryNameserver{
				{Address: "201.34.67.42"},
				{Address: "201.34.67.43", Port: 5353},
			},
		},
	}
	res1.SetRName("main")

	res2 := testtemplate.DeepCopy(t, res1)
	res2.Labels = map[string]string{"key": "value"}
	res2.TTL = 10800
	res2.PrimaryNameservers = []schema.ZonePrimaryNameserver{
		{Address: "89.34.67.42"},
		{Address: "89.34.67.43", Port: 5353},
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(zone.ResourceType, zone.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", res1,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res1.TFID(), plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res1.TFID(), testsupport.CopyAPIResource(&hcZone, zone.GetAPIResource())),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("id"), testsupport.Int64ExactFromFunc(func() int64 { return hcZone.ID })),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(res1.Name)),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("mode"), knownvalue.StringExact("secondary")),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("ttl"), knownvalue.Int32Exact(3600)),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{})),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("delete_protection"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("primary_nameservers"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"address":        knownvalue.StringExact("201.34.67.42"),
							"port":           knownvalue.Int32Exact(53),
							"tsig_algorithm": knownvalue.Null(),
							"tsig_key":       knownvalue.Null(),
						}),
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"address":        knownvalue.StringExact("201.34.67.43"),
							"port":           knownvalue.Int32Exact(5353),
							"tsig_algorithm": knownvalue.Null(),
							"tsig_key":       knownvalue.Null(),
						}),
					})),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("authoritative_nameservers").AtMapKey("assigned"), knownvalue.ListSizeExact(3)),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("registrar"), knownvalue.StringRegexp(zone.RegistrarRegexp)),
				},
			},
			{
				ResourceName:      res1.TFID(),
				ImportStateId:     res1.Name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_zone", res2,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res2.TFID(), plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("id"), testsupport.Int64ExactFromFunc(func() int64 { return hcZone.ID })),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(res2.Name)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("mode"), knownvalue.StringExact("secondary")),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("ttl"), knownvalue.Int32Exact(10800)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact("value")})),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("delete_protection"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("primary_nameservers"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"address":        knownvalue.StringExact("89.34.67.42"),
							"port":           knownvalue.Int32Exact(53),
							"tsig_algorithm": knownvalue.Null(),
							"tsig_key":       knownvalue.Null(),
						}),
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"address":        knownvalue.StringExact("89.34.67.43"),
							"port":           knownvalue.Int32Exact(5353),
							"tsig_algorithm": knownvalue.Null(),
							"tsig_key":       knownvalue.Null(),
						}),
					})),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("authoritative_nameservers").AtMapKey("assigned"), knownvalue.ListSizeExact(3)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("registrar"), knownvalue.StringRegexp(zone.RegistrarRegexp)),
				},
			},
		},
	})
}
