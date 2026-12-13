package loadbalancertype

import (
	"fmt"

	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

type DData struct {
	testtemplate.DataCommon

	LoadBalancerTypeID   string
	LoadBalancerTypeName string
}

func (d *DData) TFID() string {
	return fmt.Sprintf("data.%s.%s", DataSourceType, d.RName())
}

type DDataList struct {
	testtemplate.DataCommon
}

func (d *DDataList) TFID() string {
	return fmt.Sprintf("data.%s.%s", DataSourceListType, d.RName())
}
