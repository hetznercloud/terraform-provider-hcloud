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

func TestAccInferenceTokenDataSource(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	res := &inferencetoken.RData{
		InferenceToken: schema.InferenceToken{
			Name:               fmt.Sprintf("datasource-%s", randutil.GenerateID()),
			InferenceTokenType: schema.InferenceTokenType{Name: teste2e.TestInferenceTokenTypeName},
			Labels:             map[string]string{"key": randutil.GenerateID()},
			CostCap:            &schema.Price{Net: "1.00"},
		},
	}
	res.SetRName("main")

	byID := &inferencetoken.DData{
		ID: res.TFID() + ".id",
	}
	byID.SetRName("by_id")
	byName := &inferencetoken.DData{
		Name: res.TFID() + ".name",
	}
	byName.SetRName("by_name")
	byLabel := &inferencetoken.DData{
		WithSelector: labelutil.Selector(res.Labels),
	}
	byLabel.SetRName("by_label")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(inferencetoken.ResourceType, inferencetoken.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_inference_token", res,
				),
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_inference_token", res,
					"testdata/d/hcloud_inference_token", byID,
					"testdata/d/hcloud_inference_token", byName,
					"testdata/d/hcloud_inference_token", byLabel,
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(byID.TFID(), tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(byID.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(res.Name)),
					statecheck.ExpectKnownValue(byID.TFID(), tfjsonpath.New("inference_token_type"), knownvalue.StringExact(teste2e.TestInferenceTokenTypeName)),
					statecheck.ExpectKnownValue(byID.TFID(), tfjsonpath.New("labels").AtMapKey("key"), knownvalue.StringExact(res.Labels["key"])),
					statecheck.ExpectKnownValue(byID.TFID(), tfjsonpath.New("cost_cap").AtMapKey("net"), knownvalue.StringExact("1.00")),
					statecheck.ExpectKnownValue(byID.TFID(), tfjsonpath.New("key_prefix"), knownvalue.StringRegexp(regexp.MustCompile("hit_[a-zA-Z0-9]{8}"))),

					statecheck.ExpectKnownValue(byName.TFID(), tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(byName.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(res.Name)),
					statecheck.ExpectKnownValue(byName.TFID(), tfjsonpath.New("inference_token_type"), knownvalue.StringExact(teste2e.TestInferenceTokenTypeName)),
					statecheck.ExpectKnownValue(byName.TFID(), tfjsonpath.New("labels").AtMapKey("key"), knownvalue.StringExact(res.Labels["key"])),
					statecheck.ExpectKnownValue(byName.TFID(), tfjsonpath.New("cost_cap").AtMapKey("net"), knownvalue.StringExact("1.00")),
					statecheck.ExpectKnownValue(byName.TFID(), tfjsonpath.New("key_prefix"), knownvalue.StringRegexp(regexp.MustCompile("hit_[a-zA-Z0-9]{8}"))),

					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(res.Name)),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("inference_token_type"), knownvalue.StringExact(teste2e.TestInferenceTokenTypeName)),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("labels").AtMapKey("key"), knownvalue.StringExact(res.Labels["key"])),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("cost_cap").AtMapKey("net"), knownvalue.StringExact("1.00")),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("key_prefix"), knownvalue.StringRegexp(regexp.MustCompile("hit_[a-zA-Z0-9]{8}"))),
				},
			},
		},
	})
}
