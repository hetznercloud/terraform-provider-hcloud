package floatingip_test

import (
	"fmt"
	"regexp"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/kit/randutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/floatingip"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/teste2e"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testmux"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

func TestAccFloatingIPDataSource(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	var hcFloatingIP1 hcloud.FloatingIP
	var hcFloatingIP2 hcloud.FloatingIP

	res1 := &floatingip.RData{
		Name:             "main-ipv6",
		Type:             "ipv6",
		HomeLocationName: teste2e.TestLocationName,
		Labels:           map[string]string{"key": "ipv6-" + randutil.GenerateID()},
	}
	res1.SetRName("ipv6")

	res2 := &floatingip.RData{
		Name:             "main-ipv4",
		Type:             "ipv4",
		HomeLocationName: teste2e.TestLocationName,
		Labels:           map[string]string{"key": "ipv4-" + randutil.GenerateID()},
	}
	res2.SetRName("ipv4")

	byName1 := &floatingip.DData{
		FloatingIPName: res1.TFID() + ".name",
	}
	byName1.SetRName("by_name_ipv6")

	byName2 := &floatingip.DData{
		FloatingIPName: res2.TFID() + ".name",
	}
	byName2.SetRName("by_name_ipv4")

	byID1 := &floatingip.DData{
		FloatingIPID: res1.TFID() + ".id",
	}
	byID1.SetRName("by_id_ipv6")

	byID2 := &floatingip.DData{
		FloatingIPID: res2.TFID() + ".id",
	}
	byID2.SetRName("by_id_ipv4")

	byIPAddr1 := &floatingip.DData{
		FloatingIPIP: res1.TFID() + ".ip_address",
	}
	byIPAddr1.SetRName("by_ip_address_ipv6")

	byIPAddr2 := &floatingip.DData{
		FloatingIPIP: res2.TFID() + ".ip_address",
	}
	byIPAddr2.SetRName("by_ip_address_ipv4")

	byLabel1 := &floatingip.DData{
		LabelSelector: fmt.Sprintf("key=%s", res1.Labels["key"]),
		Raw:           fmt.Sprintf("depends_on = [%s]", res1.TFID()),
	}
	byLabel1.SetRName("by_label_ipv6")

	byLabel2 := &floatingip.DData{
		LabelSelector: fmt.Sprintf("key=%s", res2.Labels["key"]),
		Raw:           fmt.Sprintf("depends_on = [%s]", res2.TFID()),
	}
	byLabel2.SetRName("by_label_ipv4")

	configStateChecks1 := func(tfID string, fip *hcloud.FloatingIP) []statecheck.StateCheck {
		return []statecheck.StateCheck{
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("id"), testsupport.Int64ExactFromFunc(func() int64 { return fip.ID })),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("name"), knownvalue.StringExact(fmt.Sprintf("main-ipv6--%d", tmplMan.RandInt))),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("type"), knownvalue.StringExact("ipv6")),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("home_location"), knownvalue.StringExact(teste2e.TestLocationName)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("server_id"), knownvalue.Null()),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("delete_protection"), knownvalue.Bool(false)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("ip_address"), knownvalue.StringRegexp(regexp.MustCompile(`::$`))),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("ip_network"), knownvalue.StringRegexp(regexp.MustCompile(`\/64$`))),
		}
	}

	configStateChecks2 := func(tfID string, fip *hcloud.FloatingIP) []statecheck.StateCheck {
		return []statecheck.StateCheck{
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("id"), testsupport.Int64ExactFromFunc(func() int64 { return fip.ID })),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("name"), knownvalue.StringExact(fmt.Sprintf("main-ipv4--%d", tmplMan.RandInt))),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("type"), knownvalue.StringExact("ipv4")),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("home_location"), knownvalue.StringExact(teste2e.TestLocationName)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("server_id"), knownvalue.Null()),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("delete_protection"), knownvalue.Bool(false)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("ip_address"), knownvalue.StringRegexp(regexp.MustCompile(`\.\d+$`))),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("ip_network"), knownvalue.Null()),
		}
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(floatingip.ResourceType, floatingip.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_floating_ip", res1,
					"testdata/r/hcloud_floating_ip", res2,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res1.TFID(), plancheck.ResourceActionCreate),
						plancheck.ExpectResourceAction(res2.TFID(), plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res1.TFID(), testsupport.CopyAPIResource(&hcFloatingIP1, floatingip.GetAPIResource())),
					testsupport.CheckAPIResourcePresent(res2.TFID(), testsupport.CopyAPIResource(&hcFloatingIP2, floatingip.GetAPIResource())),
				),
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_floating_ip", res1,
					"testdata/r/hcloud_floating_ip", res2,
					"testdata/d/hcloud_floating_ip", byID1,
					"testdata/d/hcloud_floating_ip", byID2,
					"testdata/d/hcloud_floating_ip", byName1,
					"testdata/d/hcloud_floating_ip", byName2,
					"testdata/d/hcloud_floating_ip", byIPAddr1,
					"testdata/d/hcloud_floating_ip", byIPAddr2,
					"testdata/d/hcloud_floating_ip", byLabel1,
					"testdata/d/hcloud_floating_ip", byLabel2,
				),
				ConfigStateChecks: slices.Concat(
					configStateChecks1(byID1.TFID(), &hcFloatingIP1),
					configStateChecks1(byName1.TFID(), &hcFloatingIP1),
					configStateChecks1(byIPAddr1.TFID(), &hcFloatingIP1),
					configStateChecks1(byLabel1.TFID(), &hcFloatingIP1),

					configStateChecks2(byID2.TFID(), &hcFloatingIP2),
					configStateChecks2(byName2.TFID(), &hcFloatingIP2),
					configStateChecks2(byIPAddr2.TFID(), &hcFloatingIP2),
					configStateChecks2(byLabel2.TFID(), &hcFloatingIP2),
				),
			},
		},
	})
}
