package firewallattachment_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/firewall"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/firewallattachment"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/server"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/teste2e"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testmux"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

func TestAccFirewallAttachmentResource_Servers(t *testing.T) {
	var (
		srv hcloud.Server
		fw  hcloud.Firewall
	)

	fwRes := firewall.NewRData(t, "basic_firewall", nil, nil)
	srvRes := &server.RData{
		Name:         "test-server",
		Type:         teste2e.TestServerType,
		Image:        teste2e.TestImage,
		LocationName: teste2e.TestLocationName,
	}
	srvRes.SetRName("test_server")

	fwAttRes := firewallattachment.NewRDataAttachment("fw_ref", fwRes.TFID()+".id")
	fwAttRes.ServerIDRefs = append(fwAttRes.ServerIDRefs, srvRes.TFID()+".id")

	tmplMan := testtemplate.Manager{}
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testsupport.CheckResourcesDestroyed(server.ResourceType, server.ByID(t, &srv)),
			testsupport.CheckResourcesDestroyed(firewall.ResourceType, firewall.ByID(t, &fw)),
		),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_server", srvRes,
					"testdata/r/hcloud_firewall", fwRes,
					"testdata/r/hcloud_firewall_attachment", fwAttRes,
				),
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckResourceExists(srvRes.TFID(), server.ByID(t, &srv)),
					testsupport.CheckResourceExists(fwRes.TFID(), firewall.ByID(t, &fw)),
					testsupport.LiftTCF(hasServerResource(t, &fw, &srv)),
				),
			},
			{
				ResourceName: fwAttRes.TFID(),
				ImportState:  true,
			},
		},
	})
}

func TestAccFirewallAttachmentResource_LabelSelectors(t *testing.T) {
	var (
		srv hcloud.Server
		fw  hcloud.Firewall
	)

	fwRes := firewall.NewRData(t, "basic_firewall", nil, nil)
	srvRes := &server.RData{
		Name:         "test-server",
		Type:         teste2e.TestServerType,
		Image:        teste2e.TestImage,
		LocationName: teste2e.TestLocationName,
		Labels: map[string]string{
			"firewall-attachment": "test-server",
		},
	}
	srvRes.SetRName("test_server")

	fwAttRes := firewallattachment.NewRDataAttachment("fw_ref", fwRes.TFID()+".id")
	fwAttRes.LabelSelectors = append(fwAttRes.LabelSelectors, "firewall-attachment=test-server")

	tmplMan := testtemplate.Manager{}
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 teste2e.PreCheck(t),
		ProtoV6ProviderFactories: testmux.ProtoV6ProviderFactories(),
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testsupport.CheckResourcesDestroyed(server.ResourceType, server.ByID(t, &srv)),
			testsupport.CheckResourcesDestroyed(firewall.ResourceType, firewall.ByID(t, &fw)),
		),
		Steps: []resource.TestStep{
			{
				Config: tmplMan.Render(t,
					"testdata/r/hcloud_server", srvRes,
					"testdata/r/hcloud_firewall", fwRes,
					"testdata/r/hcloud_firewall_attachment", fwAttRes,
				),
				Check: resource.ComposeTestCheckFunc(
					testsupport.CheckResourceExists(srvRes.TFID(), server.ByID(t, &srv)),
					testsupport.CheckResourceExists(fwRes.TFID(), firewall.ByID(t, &fw)),
					testsupport.LiftTCF(hasLabelSelectorResource(t, &fw, "firewall-attachment=test-server")),
				),
			},
			{
				ResourceName: fwAttRes.TFID(),
				ImportState:  true,
			},
		},
	})
}

func hasLabelSelectorResource(t *testing.T, f *hcloud.Firewall, labelSelector string) func() error {
	return func() error {
		var firewallResource *hcloud.FirewallResource

		for _, r := range f.AppliedTo {
			if r.Type == hcloud.FirewallResourceTypeLabelSelector && r.LabelSelector.Selector == labelSelector {
				firewallResource = &r
				break
			}
		}
		if !assert.NotNil(t, firewallResource, "firewall has no resource for this") {
			return nil
		}
		return nil
	}
}

func hasServerResource(t *testing.T, fw *hcloud.Firewall, srv *hcloud.Server) func() error {
	return func() error {
		for _, r := range fw.AppliedTo {
			if r.Type == hcloud.FirewallResourceTypeServer && r.Server.ID == srv.ID {
				return nil
			}
		}

		t.Errorf("Firewall %d has no server resource for server %d", fw.ID, srv.ID)
		return nil
	}
}
