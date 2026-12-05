package volume_test

import (
	"fmt"
	"regexp"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/kit/randutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/teste2e"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testmux"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/volume"
)

func TestAccVolumeDataSource(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	var hcVolume hcloud.Volume

	res := &volume.RData{
		Name:         "volume",
		Size:         10,
		LocationName: teste2e.TestLocationName,
		Labels:       map[string]string{"key": randutil.GenerateID()},
	}
	res.SetRName("main")

	byName := &volume.DData{
		VolumeName: res.TFID() + ".name",
	}
	byName.SetRName("by_name")

	byID := &volume.DData{
		VolumeID: res.TFID() + ".id",
	}
	byID.SetRName("by_id")

	byLabel := &volume.DData{
		LabelSelector: fmt.Sprintf("key=%s", res.Labels["key"]),
	}
	byLabel.SetRName("by_label")

	configStateChecks := func(tfID string) []statecheck.StateCheck {
		return []statecheck.StateCheck{
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("id"), testsupport.Int64ExactFromFunc(func() int64 { return hcVolume.ID })),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("name"), knownvalue.StringExact(fmt.Sprintf("%s--%d", res.Name, tmplMan.RandInt))),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("size"), knownvalue.Int64Exact(10)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("location"), knownvalue.StringExact(teste2e.TestLocationName)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact(res.Labels["key"])})),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("delete_protection"), knownvalue.Bool(false)),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("linux_device"), knownvalue.StringRegexp(regexp.MustCompile(`/dev/disk/by-id/scsi-0HC_Volume_\d+`))),
			statecheck.ExpectKnownValue(tfID, tfjsonpath.New("server_id"), knownvalue.Null()),
		}
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(volume.ResourceType, volume.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_volume", res,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res.TFID(), plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res.TFID(), testsupport.CopyAPIResource(&hcVolume, volume.GetAPIResource())),
				),
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_volume", res,
					"testdata/d/hcloud_volume", byName,
					"testdata/d/hcloud_volume", byID,
					"testdata/d/hcloud_volume", byLabel,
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

func TestAccVolumeDataSourceList(t *testing.T) {
	tmplMan := testtemplate.Manager{}

	var hcVolume hcloud.Volume

	res := &volume.RData{
		Name:         "volume",
		Size:         10,
		LocationName: teste2e.TestLocationName,
		Labels:       map[string]string{"key": randutil.GenerateID()},
	}
	res.SetRName("main")

	all := &volume.DDataList{}
	all.SetRName("all")

	byLabel := &volume.DDataList{
		LabelSelector: fmt.Sprintf("key=%s", res.Labels["key"]),
	}
	byLabel.SetRName("by_label")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy:             testsupport.CheckAPIResourceAllAbsent(volume.ResourceType, volume.GetAPIResource()),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_volume", res,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res.TFID(), plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckAPIResourcePresent(res.TFID(), testsupport.CopyAPIResource(&hcVolume, volume.GetAPIResource())),
				),
			},
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_volume", res,
					"testdata/d/hcloud_volumes", byLabel,
					"testdata/d/hcloud_volumes", all,
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("volumes").AtSliceIndex(0).AtMapKey("id"), testsupport.Int64ExactFromFunc(func() int64 { return hcVolume.ID })),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("volumes").AtSliceIndex(0).AtMapKey("name"), knownvalue.StringExact(fmt.Sprintf("%s--%d", res.Name, tmplMan.RandInt))),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("volumes").AtSliceIndex(0).AtMapKey("size"), knownvalue.Int64Exact(10)),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("volumes").AtSliceIndex(0).AtMapKey("location"), knownvalue.StringExact(teste2e.TestLocationName)),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("volumes").AtSliceIndex(0).AtMapKey("labels"), knownvalue.MapExact(map[string]knownvalue.Check{"key": knownvalue.StringExact(res.Labels["key"])})),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("volumes").AtSliceIndex(0).AtMapKey("delete_protection"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("volumes").AtSliceIndex(0).AtMapKey("linux_device"), knownvalue.StringRegexp(regexp.MustCompile(`/dev/disk/by-id/scsi-0HC_Volume_\d+`))),
					statecheck.ExpectKnownValue(byLabel.TFID(), tfjsonpath.New("volumes").AtSliceIndex(0).AtMapKey("server_id"), knownvalue.Int64Exact(0)),

					statecheck.ExpectKnownValue(all.TFID(), tfjsonpath.New("volumes"), knownvalue.NotNull()),
				},
			},
		},
	})
}
