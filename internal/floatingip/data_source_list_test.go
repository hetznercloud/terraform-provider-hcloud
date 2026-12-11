package floatingip_test

import (
	"fmt"
	"regexp"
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

func TestAccFloatingIPDataSourceList(t *testing.T) {
	tmplMan := testtemplate.Manager{}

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
	byLabel.SetRName("by_label_ipv6")

	all := &floatingip.DDataList{}
	all.SetRName("all")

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
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("floating_ips").AtSliceIndex(0).AtMapKey("server_id"), knownvalue.Null()),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("floating_ips").AtSliceIndex(0).AtMapKey("ip_address"), knownvalue.StringRegexp(regexp.MustCompile(`::$`))),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("floating_ips").AtSliceIndex(0).AtMapKey("ip_network"), knownvalue.StringRegexp(regexp.MustCompile(`\/64$`))),

					statecheck.ExpectKnownValue(all.TFID(), tfjsonpath.New("floating_ips"), knownvalue.NotNull()),
				},
			},
		},
	})
}
