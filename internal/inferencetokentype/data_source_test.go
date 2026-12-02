package inferencetokentype_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/hetznercloud/terraform-provider-hcloud/internal/inferencetokentype"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/teste2e"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testmux"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

func TestAccInferenceTokenTypeDataSource(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	byID := &inferencetokentype.DData{
		ID: teste2e.TestInferenceTokenTypeID,
	}
	byID.SetRName("by_id")

	byName := &inferencetokentype.DData{
		Name: teste2e.TestInferenceTokenTypeName,
	}
	byName.SetRName("by_name")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/d/hcloud_inference_token_type", byID,
					"testdata/d/hcloud_inference_token_type", byName,
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(byID.TFID(), tfjsonpath.New("id"), knownvalue.Int64Exact(1)),
					statecheck.ExpectKnownValue(byID.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(teste2e.TestInferenceTokenTypeName)),
					statecheck.ExpectKnownValue(byID.TFID(), tfjsonpath.New("description"), knownvalue.StringExact("Usage-based")),
					statecheck.ExpectKnownValue(byID.TFID(), tfjsonpath.New("kind"), knownvalue.StringExact("usage_based")),
					statecheck.ExpectKnownValue(byID.TFID(), tfjsonpath.New("available"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(byID.TFID(), tfjsonpath.New("is_deprecated"), knownvalue.Bool(false)),

					statecheck.ExpectKnownValue(byName.TFID(), tfjsonpath.New("id"), knownvalue.Int64Exact(1)),
					statecheck.ExpectKnownValue(byName.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(teste2e.TestInferenceTokenTypeName)),
					statecheck.ExpectKnownValue(byName.TFID(), tfjsonpath.New("description"), knownvalue.StringExact("Usage-based")),
					statecheck.ExpectKnownValue(byName.TFID(), tfjsonpath.New("kind"), knownvalue.StringExact("usage_based")),
					statecheck.ExpectKnownValue(byName.TFID(), tfjsonpath.New("available"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(byName.TFID(), tfjsonpath.New("is_deprecated"), knownvalue.Bool(false)),
				},
			},
		},
	})
}
