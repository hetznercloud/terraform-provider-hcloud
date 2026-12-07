package sshkey_test

import (
	"fmt"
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

func TestAccSSHKeyDataSourceList(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	var hcSSHKey hcloud.SSHKey

	sks := sshkey.NewBlueprint(t)

	byLabel := &sshkey.DDataList{
		LabelSelector: fmt.Sprintf("key=${%s.labels[\"key\"]}", sks.SSHKeyA.TFID()),
	}
	byLabel.SetRName("by_label")

	all := &sshkey.DDataList{}
	all.SetRName("all")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(sshkey.ResourceType, sshkey.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_ssh_key", sks.SSHKeyA,
				),
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(sks.SSHKeyA.TFID(), testsupport.CopyAPIResource(&hcSSHKey, sshkey.GetAPIResource())),
				),
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_ssh_key", sks.SSHKeyA,
					"testdata/d/hcloud_ssh_keys", byLabel,
					"testdata/d/hcloud_ssh_keys", all,
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("ssh_keys").AtSliceIndex(0).AtMapKey("id"), testsupport.Int64ExactFromFunc(func() int64 { return hcSSHKey.ID })),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("ssh_keys").AtSliceIndex(0).AtMapKey("name"), knownvalue.StringExact(sks.SSHKeyA.Name)),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("ssh_keys").AtSliceIndex(0).AtMapKey("public_key"), knownvalue.StringExact(sks.SSHKeyA.PublicKey)),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("ssh_keys").AtSliceIndex(0).AtMapKey("fingerprint"), knownvalue.StringExact(sks.SSHKeyA.FingerPrint)),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("ssh_keys").AtSliceIndex(0).AtMapKey("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact(sks.SSHKeyA.Labels["key"])})),

					statecheck.ExpectKnownValue(all.TFID(), tfjsonpath.New("ssh_keys"), knownvalue.NotNull()),
				},
			},
		},
	})
}
