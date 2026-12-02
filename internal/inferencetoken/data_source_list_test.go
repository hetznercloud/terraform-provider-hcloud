package inferencetoken_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/kit/randutil"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/labelutil"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/schema"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/inferencetoken"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/teste2e"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testmux"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

func TestAccInferenceTokenDataSourceList(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	res1 := &inferencetoken.RData{
		InferenceToken: schema.InferenceToken{
			Name:               fmt.Sprintf("list1-%s", randutil.GenerateID()),
			InferenceTokenType: schema.InferenceTokenType{Name: teste2e.TestInferenceTokenTypeName},
			Labels:             map[string]string{"key": randutil.GenerateID()},
			CostCap:            &schema.Price{Net: "1.00"},
		},
	}
	res1.SetRName("main1")

	res2 := &inferencetoken.RData{
		InferenceToken: schema.InferenceToken{
			Name:               fmt.Sprintf("list2-%s", randutil.GenerateID()),
			InferenceTokenType: schema.InferenceTokenType{Name: teste2e.TestInferenceTokenTypeName},
			Labels:             map[string]string{"key": randutil.GenerateID()},
			CostCap:            &schema.Price{Net: "1.00"},
		},
	}
	res2.SetRName("main2")

	all := &inferencetoken.DDataList{}
	all.SetRName("all")

	byLabel := &inferencetoken.DDataList{
		WithSelector: labelutil.Selector(res1.Labels),
	}
	byLabel.SetRName("by_label")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(inferencetoken.ResourceType, inferencetoken.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_inference_token", res1,
					"testdata/r/hcloud_inference_token", res2,
				),
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_inference_token", res1,
					"testdata/r/hcloud_inference_token", res2,
					"testdata/d/hcloud_inference_tokens", all,
					"testdata/d/hcloud_inference_tokens", byLabel,
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(all.TFID(), tfjsonpath.New("inference_tokens"), knownvalue.NotNull()),

					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("inference_tokens"), knownvalue.SetSizeExact(1)),

					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("inference_tokens").AtSliceIndex(0).AtMapKey("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("inference_tokens").AtSliceIndex(0).AtMapKey("name"), knownvalue.StringExact(res1.Name)),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("inference_tokens").AtSliceIndex(0).AtMapKey("key_prefix"), knownvalue.StringRegexp(regexp.MustCompile("hit_[a-zA-Z0-9]{8}"))),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("inference_tokens").AtSliceIndex(0).AtMapKey("inference_token_type"), knownvalue.StringExact(teste2e.TestInferenceTokenTypeName)),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("inference_tokens").AtSliceIndex(0).AtMapKey("labels").AtMapKey("key"), knownvalue.StringExact(res1.Labels["key"])),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("inference_tokens").AtSliceIndex(0).AtMapKey("cost_cap").AtMapKey("net"), knownvalue.StringExact("1.00")),
				},
			},
		},
	})
}
