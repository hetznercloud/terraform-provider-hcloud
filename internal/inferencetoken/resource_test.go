package inferencetoken_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/kit/randutil"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/schema"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/inferencetoken"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/teste2e"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testmux"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

func TestAccInferenceTokenResource(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	hcInferencetoken := &hcloud.InferenceToken{}

	res1 := &inferencetoken.RData{
		InferenceToken: schema.InferenceToken{
			Name:               fmt.Sprintf("example-%s", randutil.GenerateID()),
			InferenceTokenType: schema.InferenceTokenType{Name: teste2e.TestInferenceTokenTypeName},
			Labels:             map[string]string{"key": "value"},
			CostCap:            &schema.Price{Net: "1.00"},
		},
	}
	res1.SetRName("main")

	res2 := testtemplate.DeepCopy(t, res1)
	res2.Name = res1.Name + "-changed"
	res2.Labels = map[string]string{"key": "changed"}
	res2.CostCap = &schema.Price{Net: "2.00"}

	res3 := testtemplate.DeepCopy(t, res2)
	res3.CostCap = nil

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(inferencetoken.ResourceType, inferencetoken.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t, "testdata/r/hcloud_inference_token", res1),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res1.TFID(), plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res1.TFID(), testsupport.CopyAPIResource(hcInferencetoken, inferencetoken.GetAPIResource())),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("id"), testsupport.Int64ExactFromFunc(func() int64 { return hcInferencetoken.ID })),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(res1.Name)),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("inference_token_type"), knownvalue.StringExact(teste2e.TestInferenceTokenTypeName)),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact("value")})),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("cost_cap").AtMapKey("net"), knownvalue.StringExact("1.00")),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("key_prefix"), knownvalue.StringRegexp(regexp.MustCompile("hit_[a-zA-Z0-9]{8}"))),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("key"), knownvalue.StringRegexp(regexp.MustCompile("hit_[a-zA-Z0-9]{48}"))),
				},
			},
			{
				ResourceName:            res1.TFID(),
				ImportStateId:           res1.Name,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"key"},
			},
			{
				Config: tmplMan.Render(t, "testdata/r/hcloud_inference_token", res2),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res2.TFID(), plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res2.TFID(), testsupport.CopyAPIResource(hcInferencetoken, inferencetoken.GetAPIResource())),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("id"), testsupport.Int64ExactFromFunc(func() int64 { return hcInferencetoken.ID })),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(res2.Name)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("inference_token_type"), knownvalue.StringExact(teste2e.TestInferenceTokenTypeName)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact("changed")})),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("cost_cap").AtMapKey("net"), knownvalue.StringExact("2.00")),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("key_prefix"), knownvalue.StringRegexp(regexp.MustCompile("hit_[a-zA-Z0-9]{8}"))),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("key"), knownvalue.StringRegexp(regexp.MustCompile("hit_[a-zA-Z0-9]{48}"))),
				},
			},
			{
				Config: tmplMan.Render(t, "testdata/r/hcloud_inference_token", res3),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res3.TFID(), plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res3.TFID(), testsupport.CopyAPIResource(hcInferencetoken, inferencetoken.GetAPIResource())),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("id"), testsupport.Int64ExactFromFunc(func() int64 { return hcInferencetoken.ID })),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(res3.Name)),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("inference_token_type"), knownvalue.StringExact(teste2e.TestInferenceTokenTypeName)),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact("changed")})),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("cost_cap").AtMapKey("net"), knownvalue.StringExact("2.00")),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("key_prefix"), knownvalue.StringRegexp(regexp.MustCompile("hit_[a-zA-Z0-9]{8}"))),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("key"), knownvalue.StringRegexp(regexp.MustCompile("hit_[a-zA-Z0-9]{48}"))),
				},
			},
		},
	})
}
