package volumeattachment_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/kit/randutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/server"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/sshkey"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/teste2e"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testmux"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/volume"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/volumeattachment"
)

func TestAccVolumeAttachmentResource(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	var hcServerA hcloud.Server
	var hcServerB hcloud.Server
	var hcVolume hcloud.Volume

	sks := sshkey.NewBlueprint(t)
	srvs := server.NewBlueprint(t).WithSSHKeys(sks)

	resVolume := &volume.RData{
		Name:         "volume-" + randutil.GenerateID(),
		Size:         10,
		LocationName: teste2e.TestLocationName,
	}
	resVolume.SetRName("volume")

	res1 := &volumeattachment.RData{
		VolumeID: resVolume.TFID() + ".id",
		ServerID: srvs.ServerA.TFID() + ".id",
	}
	res1.SetRName("main")

	res2 := testtemplate.DeepCopy(t, res1)
	res2.ServerID = srvs.ServerB.TFID() + ".id"
	res2.Automount = new(true)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),

		CheckDestroy: resource.ComposeTestCheckFunc(
			testsupport.CheckAPIResourceAllAbsent(volume.ResourceType, volume.GetAPIResource()),
			testsupport.CheckAPIResourceAllAbsent(server.ResourceType, server.GetAPIResource()),
		),

		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_ssh_key", sks.SSHKeyA,
					"testdata/r/hcloud_server", srvs.ServerA,
					"testdata/r/hcloud_server", srvs.ServerB,
					"testdata/r/hcloud_volume", resVolume,
					"testdata/r/hcloud_volume_attachment", res1,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res1.TFID(), plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(srvs.ServerA.TFID(), testsupport.CopyAPIResource(&hcServerA, server.GetAPIResource())),
					testsupport.CheckAPIResourcePresent(srvs.ServerB.TFID(), testsupport.CopyAPIResource(&hcServerB, server.GetAPIResource())),
					testsupport.CheckAPIResourcePresent(resVolume.TFID(), testsupport.CopyAPIResource(&hcVolume, volume.GetAPIResource())),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("volume_id"), testsupport.Int64ExactFromFunc(func() int64 { return hcVolume.ID })),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("server_id"), testsupport.Int64ExactFromFunc(func() int64 { return hcServerA.ID })),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("automount"), knownvalue.Null()),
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
					"testdata/r/hcloud_server", srvs.ServerB,
					"testdata/r/hcloud_volume", resVolume,
					"testdata/r/hcloud_volume_attachment", res2,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res2.TFID(), plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("volume_id"), testsupport.Int64ExactFromFunc(func() int64 { return hcVolume.ID })),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("server_id"), testsupport.Int64ExactFromFunc(func() int64 { return hcServerB.ID })),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("automount"), knownvalue.Bool(true)),
				},
			},
		},
	})
}

func TestAccVolumeAttachmentResource_UpgradePluginFramework(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	sks := sshkey.NewBlueprint(t)
	srvs := server.NewBlueprint(t).WithSSHKeys(sks)

	resVolume := &volume.RData{
		Name:         "volume-" + randutil.GenerateID(),
		Size:         10,
		LocationName: teste2e.TestLocationName,
		// Labels will default {} after the upgrade, this is a workaround to make the tests pass
		Labels: map[string]string{"key": "value"},
	}
	resVolume.SetRName("volume")

	res := &volumeattachment.RData{
		VolumeID:  resVolume.TFID() + ".id",
		ServerID:  srvs.ServerA.TFID() + ".id",
		Automount: new(true),
	}
	res.SetRName("main")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: teste2e.PreCheck(t),
		CheckDestroy: resource.ComposeTestCheckFunc(
			testsupport.CheckAPIResourceAllAbsent(volume.ResourceType, volume.GetAPIResource()),
			testsupport.CheckAPIResourceAllAbsent(server.ResourceType, server.GetAPIResource()),
		),
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"hcloud": {
						VersionConstraint: "1.71.0",
						Source:            "hetznercloud/hcloud",
					},
				},
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_ssh_key", sks.SSHKeyA,
					"testdata/r/hcloud_server", srvs.ServerA,
					"testdata/r/hcloud_volume", resVolume,
					"testdata/r/hcloud_volume_attachment", res,
					"testdata/r/terraform_data_resource", res,
				),
			},
			{
				ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_ssh_key", sks.SSHKeyA,
					"testdata/r/hcloud_server", srvs.ServerA,
					"testdata/r/hcloud_volume", resVolume,
					"testdata/r/hcloud_volume_attachment", res,
					"testdata/r/terraform_data_resource", res,
				),
				PlanOnly: true,
			},
		},
	})
}
