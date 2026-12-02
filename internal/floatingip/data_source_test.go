package floatingip_test

import (
	"fmt"
	"regexp"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/kit/randutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/floatingip"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/teste2e"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testmux"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

func TestAccFloatingIPDataSource(t *testing.T) {
	tmplMan := testtemplate.Manager{}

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

	configStateChecks1 := func(tfID string) []statecheck.StateCheck {
		return []statecheck.StateCheck{
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("name"), knownvalue.StringExact(fmt.Sprintf("main-ipv6--%d", tmplMan.RandInt))),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("type"), knownvalue.StringExact("ipv6")),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("home_location"), knownvalue.StringExact(teste2e.TestLocationName)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("server_id"), knownvalue.Null()),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("delete_protection"), knownvalue.Bool(false)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("ip_address"), knownvalue.StringRegexp(regexp.MustCompile(`::$`))),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("ip_network"), knownvalue.StringRegexp(regexp.MustCompile(`\/64$`))),
		}
	}

	configStateChecks2 := func(tfID string) []statecheck.StateCheck {
		return []statecheck.StateCheck{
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
		CheckDestroy:             testsupport.CheckResourcesDestroyed(floatingip.ResourceType, floatingip.ByID(t, nil)),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_floating_ip", res1,
					"testdata/r/hcloud_floating_ip", res2,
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
					configStateChecks1(byID1.TFID()),
					configStateChecks1(byName1.TFID()),
					configStateChecks1(byIPAddr1.TFID()),
					configStateChecks1(byLabel1.TFID()),

					configStateChecks2(byID2.TFID()),
					configStateChecks2(byName2.TFID()),
					configStateChecks2(byIPAddr2.TFID()),
					configStateChecks2(byLabel2.TFID()),
				),
			},
		},
	})
}

func TestAccFloatingIPDataSourceList(t *testing.T) {
	res := &floatingip.RData{
		Name:             "main",
		Type:             "ipv6",
		HomeLocationName: teste2e.TestLocationName,
		Labels:           map[string]string{"key": randutil.GenerateID()},
	}
	res.SetRName("main")

	byLabel := &floatingip.DDataList{
		LabelSelector: fmt.Sprintf("key=%s", res.Labels["key"]),
		Raw:           fmt.Sprintf("depends_on = [%s]", res.TFID()),
	}
	byLabel.SetRName("by_label")

	all := &floatingip.DDataList{}
	all.SetRName("all")

	tmplMan := testtemplate.Manager{}
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckResourcesDestroyed(floatingip.ResourceType, floatingip.ByID(t, nil)),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_floating_ip", res,
				),
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_floating_ip", res,
					"testdata/d/hcloud_floating_ips", byLabel,
					"testdata/d/hcloud_floating_ips", all,
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("floating_ips").AtSliceIndex(0).AtMapKey("name"), knownvalue.StringExact(fmt.Sprintf("main--%d", tmplMan.RandInt))),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("floating_ips").AtSliceIndex(0).AtMapKey("type"), knownvalue.StringExact("ipv6")),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("floating_ips").AtSliceIndex(0).AtMapKey("home_location"), knownvalue.StringExact(teste2e.TestLocationName)),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("floating_ips").AtSliceIndex(0).AtMapKey("server_id"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("floating_ips").AtSliceIndex(0).AtMapKey("ip_address"), knownvalue.StringRegexp(regexp.MustCompile(`::$`))),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("floating_ips").AtSliceIndex(0).AtMapKey("ip_network"), knownvalue.StringRegexp(regexp.MustCompile(`\/64$`))),

					statecheck.ExpectKnownValue(all.TFID(), tfjsonpath.New("floating_ips"), knownvalue.NotNull()),
				},
			},
		},
	})
}
