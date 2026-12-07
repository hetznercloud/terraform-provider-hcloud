package sshkey_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/sshkey"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/teste2e"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testmux"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

func TestAccSSHKeyDataSource(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	var hcSSHKey hcloud.SSHKey

	ssks := sshkey.NewBlueprint(t)

	byName := &sshkey.DData{
		SSHKeyName: ssks.SSHKeyA.TFID() + ".name",
	}
	byName.SetRName("by_name")

	byID := &sshkey.DData{
		SSHKeyID: ssks.SSHKeyA.TFID() + ".id",
	}
	byID.SetRName("by_id")

	byLabel := &sshkey.DData{
		LabelSelector: fmt.Sprintf("key=${%s.labels[\"key\"]}", ssks.SSHKeyA.TFID()),
	}
	byLabel.SetRName("by_label")

	configStateChecks := func(tfID string) []statecheck.StateCheck {
		return []statecheck.StateCheck{
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("id"), testsupport.Int64ExactFromFunc(func() int64 { return hcSSHKey.ID })),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("name"), knownvalue.StringExact(ssks.SSHKeyA.Name)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("public_key"), knownvalue.StringExact(ssks.SSHKeyA.PublicKey)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("fingerprint"), knownvalue.StringExact(ssks.SSHKeyA.FingerPrint)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact(ssks.SSHKeyA.Labels["key"])})),
		}
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(sshkey.ResourceType, sshkey.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_ssh_key", ssks.SSHKeyA,
				),
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(ssks.SSHKeyA.TFID(), testsupport.CopyAPIResource(&hcSSHKey, sshkey.GetAPIResource())),
				),
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_ssh_key", ssks.SSHKeyA,
					"testdata/d/hcloud_ssh_key", byName,
					"testdata/d/hcloud_ssh_key", byID,
					"testdata/d/hcloud_ssh_key", byLabel,
				),
				ConfigStateChecks: slices.Concat(
					configStateChecks(byName.TFID()),
					configStateChecks(byID.TFID()),
					configStateChecks(byLabel.TFID()),
				),
			},
		},
	})
}
