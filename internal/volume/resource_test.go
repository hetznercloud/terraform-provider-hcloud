package volume_test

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
	"github.com/hetznercloud/terraform-provider-hcloud/internal/server"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/sshkey"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/teste2e"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testmux"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/volume"
)

func TestAccVolumeResource(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	var hcVolume hcloud.Volume

	res1 := &volume.RData{
		Name:         "volume",
		LocationName: teste2e.TestLocationName,
		Size:         10,
		Labels:       map[string]string{"key": "value"},
	}
	res1.SetRName("main")

	res2 := testtemplate.DeepCopy(t, res1)
	res2.Name += "-renamed"
	res2.Labels = map[string]string{"key": "changed"}

	res3 := testtemplate.DeepCopy(t, res2)
	res3.Size = 20

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(volume.ResourceType, volume.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_volume", res1,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res1.TFID(), plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res1.TFID(), testsupport.CopyAPIResource(&hcVolume, volume.GetAPIResource())),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("id"), testsupport.StringExactFromFunc(func() string { return fmt.Sprint(hcVolume.ID) })),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(fmt.Sprintf("%s--%d", res1.Name, tmplMan.RandInt))),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("size"), knownvalue.Int64Exact(10)),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("location"), knownvalue.StringExact(teste2e.TestLocationName)),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact("value")})),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("delete_protection"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("linux_device"), knownvalue.StringRegexp(regexp.MustCompile(`/dev/disk/by-id/scsi-0HC_Volume_\d+`))),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("server_id"), knownvalue.Null()),
				},
			},
			{
				ResourceName:      res1.TFID(),
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_volume", res2,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res2.TFID(), plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res2.TFID(), testsupport.CopyAPIResource(&hcVolume, volume.GetAPIResource())),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("id"), testsupport.StringExactFromFunc(func() string { return fmt.Sprint(hcVolume.ID) })),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(fmt.Sprintf("%s--%d", res2.Name, tmplMan.RandInt))),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("size"), knownvalue.Int64Exact(10)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("location"), knownvalue.StringExact(teste2e.TestLocationName)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact("changed")})),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("delete_protection"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("linux_device"), knownvalue.StringRegexp(regexp.MustCompile(`/dev/disk/by-id/scsi-0HC_Volume_\d+`))),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("server_id"), knownvalue.Null()),
				},
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_volume", res3,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res2.TFID(), plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res2.TFID(), testsupport.CopyAPIResource(&hcVolume, volume.GetAPIResource())),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("id"), testsupport.StringExactFromFunc(func() string { return fmt.Sprint(hcVolume.ID) })),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(fmt.Sprintf("%s--%d", res2.Name, tmplMan.RandInt))),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("size"), knownvalue.Int64Exact(20)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("location"), knownvalue.StringExact(teste2e.TestLocationName)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact("changed")})),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("delete_protection"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("linux_device"), knownvalue.StringRegexp(regexp.MustCompile(`/dev/disk/by-id/scsi-0HC_Volume_\d+`))),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("server_id"), knownvalue.Null()),
				},
			},
		},
	})
}

func TestAccVolumeResource_Protection(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	var hcVolume hcloud.Volume

	res1 := &volume.RData{
		Name:         "volume",
		LocationName: teste2e.TestLocationName,
		Size:         10,
		Raw:          `delete_protection = true`,
	}
	res1.SetRName("main")

	res2 := testtemplate.DeepCopy(t, res1)
	res2.Raw = ""

	res3 := testtemplate.DeepCopy(t, res2)
	res3.Raw = `delete_protection = false`

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(volume.ResourceType, volume.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_volume", res1,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res1.TFID(), plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res1.TFID(), testsupport.CopyAPIResource(&hcVolume, volume.GetAPIResource())),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(fmt.Sprintf("%s--%d", res1.Name, tmplMan.RandInt))),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("delete_protection"), knownvalue.Bool(true)),
				},
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_volume", res2,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res2.TFID(), plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res2.TFID(), testsupport.CopyAPIResource(&hcVolume, volume.GetAPIResource())),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(fmt.Sprintf("%s--%d", res2.Name, tmplMan.RandInt))),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("delete_protection"), knownvalue.Bool(false)),
				},
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_volume", res3,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res3.TFID(), plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res3.TFID(), testsupport.CopyAPIResource(&hcVolume, volume.GetAPIResource())),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(fmt.Sprintf("%s--%d", res3.Name, tmplMan.RandInt))),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("delete_protection"), knownvalue.Bool(false)),
				},
			},
		},
	})
}

func TestAccVolumeResource_WithServer(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	var (
		hcVolume  hcloud.Volume
		hcServerA hcloud.Server
		hcServerB hcloud.Server
	)

	sks := sshkey.NewBlueprint(t)
	srvs := server.NewBlueprint(t).WithSSHKeys(sks)

	res1 := &volume.RData{
		Name:     "volume",
		Size:     10,
		ServerID: srvs.ServerA.TFID() + ".id",
	}
	res1.SetRName("main")

	// Attach to Server B
	res2 := testtemplate.DeepCopy(t, res1)
	res2.ServerID = srvs.ServerB.TFID() + ".id"

	// Noop
	res3 := testtemplate.DeepCopy(t, res2)
	res3.LocationName = teste2e.TestLocationName
	res3.ServerID = ""

	// Detach from Server B
	res4 := testtemplate.DeepCopy(t, res3)
	res4.ServerID = "0"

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
					"testdata/r/hcloud_volume", res1,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res1.TFID(), plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(srvs.ServerA.TFID(), testsupport.CopyAPIResource(&hcServerA, server.GetAPIResource())),
					testsupport.CheckAPIResourcePresent(srvs.ServerB.TFID(), testsupport.CopyAPIResource(&hcServerB, server.GetAPIResource())),
					testsupport.CheckAPIResourcePresent(res1.TFID(), testsupport.CopyAPIResource(&hcVolume, volume.GetAPIResource())),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(fmt.Sprintf("%s--%d", res1.Name, tmplMan.RandInt))),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("server_id"), testsupport.Int64ExactFromFunc(func() int64 { return hcServerA.ID })),
					statecheck.ExpectKnownValue(res1.TFID(), tfjsonpath.New("location"), knownvalue.StringExact(teste2e.TestLocationName)),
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
					"testdata/r/hcloud_volume", res2,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res2.TFID(), plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res2.TFID(), testsupport.CopyAPIResource(&hcVolume, volume.GetAPIResource())),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(fmt.Sprintf("%s--%d", res2.Name, tmplMan.RandInt))),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("server_id"), testsupport.Int64ExactFromFunc(func() int64 { return hcServerB.ID })),
					statecheck.ExpectKnownValue(res2.TFID(), tfjsonpath.New("location"), knownvalue.StringExact(teste2e.TestLocationName)),
				},
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_ssh_key", sks.SSHKeyA,
					"testdata/r/hcloud_server", srvs.ServerA,
					"testdata/r/hcloud_server", srvs.ServerB,
					"testdata/r/hcloud_volume", res3,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res3.TFID(), plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res3.TFID(), testsupport.CopyAPIResource(&hcVolume, volume.GetAPIResource())),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(fmt.Sprintf("%s--%d", res3.Name, tmplMan.RandInt))),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("server_id"), testsupport.Int64ExactFromFunc(func() int64 { return hcServerB.ID })),
					statecheck.ExpectKnownValue(res3.TFID(), tfjsonpath.New("location"), knownvalue.StringExact(teste2e.TestLocationName)),
				},
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_ssh_key", sks.SSHKeyA,
					"testdata/r/hcloud_server", srvs.ServerA,
					"testdata/r/hcloud_server", srvs.ServerB,
					"testdata/r/hcloud_volume", res4,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res4.TFID(), plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res4.TFID(), testsupport.CopyAPIResource(&hcVolume, volume.GetAPIResource())),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res4.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(fmt.Sprintf("%s--%d", res4.Name, tmplMan.RandInt))),
					statecheck.ExpectKnownValue(res4.TFID(), tfjsonpath.New("server_id"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue(res4.TFID(), tfjsonpath.New("location"), knownvalue.StringExact(teste2e.TestLocationName)),
				},
			},
		},
	})
}

func TestAccVolumeResource_WithServerMultipleVolumes(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	var (
		hcVolumeA hcloud.Volume
		hcVolumeB hcloud.Volume
		hcServerA hcloud.Server
	)

	sks := sshkey.NewBlueprint(t)
	srvs := server.NewBlueprint(t).WithSSHKeys(sks)

	resA1 := &volume.RData{
		Name:     "volume-a",
		Size:     10,
		ServerID: srvs.ServerA.TFID() + ".id",
	}
	resA1.SetRName("a")

	resB1 := &volume.RData{
		Name:     "volume-b",
		Size:     10,
		ServerID: srvs.ServerA.TFID() + ".id",
	}
	resB1.SetRName("b")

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
					"testdata/r/hcloud_volume", resA1,
					"testdata/r/hcloud_volume", resB1,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resA1.TFID(), plancheck.ResourceActionCreate),
						plancheck.ExpectResourceAction(resB1.TFID(), plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(srvs.ServerA.TFID(), testsupport.CopyAPIResource(&hcServerA, server.GetAPIResource())),
					testsupport.CheckAPIResourcePresent(resA1.TFID(), testsupport.CopyAPIResource(&hcVolumeA, volume.GetAPIResource())),
					testsupport.CheckAPIResourcePresent(resB1.TFID(), testsupport.CopyAPIResource(&hcVolumeB, volume.GetAPIResource())),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resA1.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(fmt.Sprintf("%s--%d", resA1.Name, tmplMan.RandInt))),
					statecheck.ExpectKnownValue(resA1.TFID(), tfjsonpath.New("server_id"), testsupport.Int64ExactFromFunc(func() int64 { return hcServerA.ID })),
					statecheck.ExpectKnownValue(resA1.TFID(), tfjsonpath.New("location"), knownvalue.StringExact(teste2e.TestLocationName)),

					statecheck.ExpectKnownValue(resB1.TFID(), tfjsonpath.New("name"), knownvalue.StringExact(fmt.Sprintf("%s--%d", resB1.Name, tmplMan.RandInt))),
					statecheck.ExpectKnownValue(resB1.TFID(), tfjsonpath.New("server_id"), testsupport.Int64ExactFromFunc(func() int64 { return hcServerA.ID })),
					statecheck.ExpectKnownValue(resB1.TFID(), tfjsonpath.New("location"), knownvalue.StringExact(teste2e.TestLocationName)),
				},
			},
		},
	})
}

func TestAccVolumeResource_UpgradePluginFramework(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	res := &volume.RData{
		Name:         "volume",
		LocationName: teste2e.TestLocationName,
		Size:         10,
		// Labels will default {} after the upgrade, this is a workaround to make the tests pass
		Labels: map[string]string{"key": "value"},
	}
	res.SetRName("main")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:     teste2e.PreCheck(t),
		CheckDestroy: testsupport.CheckAPIResourceAllAbsent(volume.ResourceType, volume.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"hcloud": {
						VersionConstraint: "1.71.0",
						Source:            "hetznercloud/hcloud",
					},
				},
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_volume", res,
					"testdata/r/terraform_data_resource", res,
				),
			},
			{
				ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_volume", res,
					"testdata/r/terraform_data_resource", res,
				),
				PlanOnly: true,
			},
		},
	})
}
