package loadbalancertype_test

import (
	"slices"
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

func TestAccLoadBalancerTypeDataSource(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	byName := &loadbalancertype.DData{LoadBalancerTypeName: teste2e.TestLoadBalancerType}
	byName.SetRName("by_name")

	byID := &loadbalancertype.DData{LoadBalancerTypeID: "1"}
	byID.SetRName("by_id")

	configStateChecks := func(tfID string) []statecheck.StateCheck {
		return []statecheck.StateCheck{
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("id"), knownvalue.Int64Exact(1)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("name"), knownvalue.StringExact("lb11")),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("description"), knownvalue.StringExact("LB11")),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("max_assigned_certificates"), knownvalue.Int64Exact(10)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("max_connections"), knownvalue.Int64Exact(10000)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("max_services"), knownvalue.Int64Exact(5)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("max_targets"), knownvalue.Int64Exact(25)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("is_deprecated"), knownvalue.Bool(false)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("deprecation_announced"), knownvalue.Null()),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("unavailable_after"), knownvalue.Null()),
		}
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/d/hcloud_load_balancer_type", byName,
					"testdata/d/hcloud_load_balancer_type", byID,
				),

				ConfigStateChecks: slices.Concat(
					configStateChecks(byName.TFID()),
					configStateChecks(byID.TFID()),
				),
			},
		},
	})
}
