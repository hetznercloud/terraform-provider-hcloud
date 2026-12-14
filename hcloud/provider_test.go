package hcloud

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/hetznercloud/terraform-provider-hcloud/internal/certificate"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/firewall"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/firewallattachment"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/floatingip"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/floatingipassignment"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/loadbalancer"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/loadbalancerservice"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/loadbalancertarget"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/network"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/networkroute"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/networksubnet"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/placementgroup"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/server"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/snapshot"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/volume"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/volumeattachment"
)

func TestProvider(t *testing.T) {
	if err := Provider().InternalValidate(); err != nil {
		t.Fatalf("err: %s", err)
	}
}

func TestProvider_Resources(t *testing.T) {
	var provider = Provider()
	expectedResources := []string{
		certificate.ResourceType,
		firewall.ResourceType,
		firewallattachment.ResourceType,
		certificate.UploadedResourceType,
		certificate.ManagedResourceType,
		floatingipassignment.ResourceType,
		floatingip.ResourceType,
		loadbalancer.ResourceType,
		loadbalancerservice.ResourceType,
		loadbalancertarget.ResourceType,
		network.ResourceType,
		networkroute.ResourceType,
		networksubnet.ResourceType,
		server.ResourceType,
		snapshot.ResourceType,
		volume.ResourceType,
		volumeattachment.ResourceType,
		placementgroup.ResourceType,
	}

	resources := provider.Resources()
	assert.Len(t, resources, len(expectedResources))

	for _, datasource := range resources {
		assert.Contains(t, expectedResources, datasource.Name)
	}
}

func TestProvider_DataSources(t *testing.T) {
	var provider = Provider()
	expectedDataSources := []string{
		certificate.DataSourceType,
		certificate.DataSourceListType,
		firewall.DataSourceType,
		firewall.DataSourceListType,
		floatingip.DataSourceType,
		floatingip.DataSourceListType,
		loadbalancer.DataSourceType,
		loadbalancer.DataSourceListType,
		network.DataSourceType,
		network.DataSourceListType,
		placementgroup.DataSourceType,
		placementgroup.DataSourceListType,
		server.DataSourceType,
		server.DataSourceListType,
		volume.DataSourceType,
		volume.DataSourceListType,
	}

	dataSources := provider.DataSources()
	assert.Len(t, dataSources, len(expectedDataSources))

	for _, datasource := range dataSources {
		assert.Contains(t, expectedDataSources, datasource.Name)
	}
}
