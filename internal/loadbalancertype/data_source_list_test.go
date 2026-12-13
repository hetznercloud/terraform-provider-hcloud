package loadbalancertype_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/hetznercloud/terraform-provider-hcloud/internal/loadbalancertype"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/teste2e"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testmux"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

func TestAccLoadBalancerTypeDataSourceList(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	all := &loadbalancertype.DDataList{}
	all.SetRName("all")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/d/hcloud_load_balancer_types", all,
				),

				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(all.TFID(), tfjsonpath.New("load_balancer_types").AtSliceIndex(0).AtMapKey("id"), knownvalue.Int64Exact(1)),
					statecheck.ExpectKnownValue(all.TFID(), tfjsonpath.New("load_balancer_types").AtSliceIndex(0).AtMapKey("name"), knownvalue.StringExact("lb11")),
					statecheck.ExpectKnownValue(all.TFID(), tfjsonpath.New("load_balancer_types").AtSliceIndex(0).AtMapKey("description"), knownvalue.StringExact("LB11")),
					statecheck.ExpectKnownValue(all.TFID(), tfjsonpath.New("load_balancer_types").AtSliceIndex(0).AtMapKey("max_assigned_certificates"), knownvalue.Int64Exact(10)),
					statecheck.ExpectKnownValue(all.TFID(), tfjsonpath.New("load_balancer_types").AtSliceIndex(0).AtMapKey("max_connections"), knownvalue.Int64Exact(10000)),
					statecheck.ExpectKnownValue(all.TFID(), tfjsonpath.New("load_balancer_types").AtSliceIndex(0).AtMapKey("max_services"), knownvalue.Int64Exact(5)),
					statecheck.ExpectKnownValue(all.TFID(), tfjsonpath.New("load_balancer_types").AtSliceIndex(0).AtMapKey("max_targets"), knownvalue.Int64Exact(25)),
					statecheck.ExpectKnownValue(all.TFID(), tfjsonpath.New("load_balancer_types").AtSliceIndex(0).AtMapKey("is_deprecated"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(all.TFID(), tfjsonpath.New("load_balancer_types").AtSliceIndex(0).AtMapKey("deprecation_announced"), knownvalue.Null()),
					statecheck.ExpectKnownValue(all.TFID(), tfjsonpath.New("load_balancer_types").AtSliceIndex(0).AtMapKey("unavailable_after"), knownvalue.Null()),
				},
			},
		},
	})
}
