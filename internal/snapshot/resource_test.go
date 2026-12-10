package snapshot_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/kit/randutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/server"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/snapshot"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/sshkey"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/teste2e"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testmux"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

func TestAccSnapshotResource(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	var hcServer hcloud.Server
	var hcImage hcloud.Image

	sks := sshkey.NewBlueprint(t)
	srvs := server.NewBlueprint(t).WithSSHKeys(sks)

	res1 := &snapshot.RData{
		Description: "snapshot-" + randutil.GenerateID(),
		ServerID:    srvs.ServerA.TFID() + ".id",
		Labels:      map[string]string{"key": "value"},
	}
	res1.SetRName("main")

	res2 := testtemplate.DeepCopy(t, res1)
	res2.Description += "-renamed"
	res2.Labels = map[string]string{"key": "changed"}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(snapshot.ResourceType, snapshot.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_ssh_key", sks.SSHKeyA,
					"testdata/r/hcloud_server", srvs.ServerA,
					"testdata/r/hcloud_snapshot", res1,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res1.TFID(), plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(srvs.ServerA.TFID(), testsupport.CopyAPIResource(&hcServer, server.GetAPIResource())),
					testsupport.CheckAPIResourcePresent(res1.TFID(), testsupport.CopyAPIResource(&hcImage, snapshot.GetAPIResource())),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("id"), testsupport.StringExactFromFunc(func() string { return fmt.Sprint(hcImage.ID) })),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("server_id"), testsupport.Int64ExactFromFunc(func() int64 { return hcServer.ID })),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("description"), knownvalue.StringExact(res1.Description)),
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
					"testdata/r/hcloud_ssh_key", sks.SSHKeyA,
					"testdata/r/hcloud_server", srvs.ServerA,
					"testdata/r/hcloud_snapshot", res2,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res2.TFID(), plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("id"), testsupport.StringExactFromFunc(func() string { return fmt.Sprint(hcImage.ID) })),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("server_id"), testsupport.Int64ExactFromFunc(func() int64 { return hcServer.ID })),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("description"), knownvalue.StringExact(res2.Description)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact("changed")})),
				},
			},
		},
	})
}
