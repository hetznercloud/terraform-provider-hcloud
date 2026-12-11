package sshkey_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/require"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/kit/randutil"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/kit/sshutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/sshkey"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/teste2e"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testmux"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

func TestAccSSHKeyResource(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	var hcSSHKey hcloud.SSHKey

	sshPrivateKey, sshPublicKey, err := sshutil.GenerateKeyPair()
	require.NoError(t, err)

	sshFingerprint, err := sshutil.GetPublicKeyFingerprint(sshPublicKey)
	require.NoError(t, err)

	res1 := &sshkey.RData{
		Name:       "ssh-key-" + randutil.GenerateID(),
		PrivateKey: strings.TrimSpace(string(sshPrivateKey)),
		PublicKey:  strings.TrimSpace(string(sshPublicKey)),
		Labels:     map[string]string{"key": "value"},
	}
	res1.SetRName("main")

	res2 := testtemplate.DeepCopy(t, res1)
	res2.Name += "-renamed"
	res2.Labels = map[string]string{"key": "changed"}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(sshkey.ResourceType, sshkey.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_ssh_key", res1,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res1.TFID(), plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res1.TFID(), testsupport.CopyAPIResource(&hcSSHKey, sshkey.GetAPIResource())),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("id"), testsupport.StringExactFromFunc(func() string { return fmt.Sprint(hcSSHKey.ID) })),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(res1.Name)),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("public_key"), knownvalue.StringExact(res1.PublicKey)),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("fingerprint"), knownvalue.StringExact(sshFingerprint)),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact("value")})),
				},
			},
			{
				ResourceName:      res1.TFID(),
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_ssh_key", res2,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res2.TFID(), plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("id"), testsupport.StringExactFromFunc(func() string { return fmt.Sprint(hcSSHKey.ID) })),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(res2.Name)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("public_key"), knownvalue.StringExact(res2.PublicKey)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("fingerprint"), knownvalue.StringExact(sshFingerprint)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact("changed")})),
				},
			},
		},
	})
}
