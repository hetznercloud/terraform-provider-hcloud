package inferencemodel_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/hetznercloud/terraform-provider-hcloud/internal/inferencemodel"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/teste2e"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testmux"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

func TestAccInferenceModelDataSource(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	byID := &inferencemodel.DData{
		ID: teste2e.TestInferenceModelID,
	}
	byID.SetRName("by_id")

	byName := &inferencemodel.DData{
		Name: teste2e.TestInferenceModelName,
	}
	byName.SetRName("by_name")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/d/hcloud_inference_model", byID,
					"testdata/d/hcloud_inference_model", byName,
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(byID.TFID(), tfjsonpath.New("id"), knownvalue.Int64Exact(2)),
					statecheck.ExpectKnownValue(byID.TFID(), tfjsonpath.New("name"), knownvalue.StringExact("zai-org/GLM-5.3-Flash")),
					statecheck.ExpectKnownValue(byID.TFID(), tfjsonpath.New("description"), knownvalue.StringExact("GLM 5.3 Flash")),
					statecheck.ExpectKnownValue(byID.TFID(), tfjsonpath.New("category"), knownvalue.StringExact("public")),
					statecheck.ExpectKnownValue(byID.TFID(), tfjsonpath.New("quantization"), knownvalue.StringExact("NVFP4")),
					statecheck.ExpectKnownValue(byID.TFID(), tfjsonpath.New("parameter_size"), knownvalue.StringExact("320B")),
					statecheck.ExpectKnownValue(byID.TFID(), tfjsonpath.New("context_size"), knownvalue.Int64Exact(1048576)),
					statecheck.ExpectKnownValue(byID.TFID(), tfjsonpath.New("tasks"), knownvalue.ListExact([]knownvalue.Check{knownvalue.StringExact("chat"), knownvalue.StringExact("code"), knownvalue.StringExact("vision")})),
					statecheck.ExpectKnownValue(byID.TFID(), tfjsonpath.New("is_deprecated"), knownvalue.Bool(false)),

					statecheck.ExpectKnownValue(byName.TFID(), tfjsonpath.New("id"), knownvalue.Int64Exact(2)),
					statecheck.ExpectKnownValue(byName.TFID(), tfjsonpath.New("name"), knownvalue.StringExact("zai-org/GLM-5.3-Flash")),
					statecheck.ExpectKnownValue(byName.TFID(), tfjsonpath.New("description"), knownvalue.StringExact("GLM 5.3 Flash")),
					statecheck.ExpectKnownValue(byName.TFID(), tfjsonpath.New("category"), knownvalue.StringExact("public")),
					statecheck.ExpectKnownValue(byName.TFID(), tfjsonpath.New("quantization"), knownvalue.StringExact("NVFP4")),
					statecheck.ExpectKnownValue(byName.TFID(), tfjsonpath.New("parameter_size"), knownvalue.StringExact("320B")),
					statecheck.ExpectKnownValue(byName.TFID(), tfjsonpath.New("context_size"), knownvalue.Int64Exact(1048576)),
					statecheck.ExpectKnownValue(byName.TFID(), tfjsonpath.New("tasks"), knownvalue.ListExact([]knownvalue.Check{knownvalue.StringExact("chat"), knownvalue.StringExact("code"), knownvalue.StringExact("vision")})),
					statecheck.ExpectKnownValue(byName.TFID(), tfjsonpath.New("is_deprecated"), knownvalue.Bool(false)),
				},
			},
		},
	})
}
