package inferencetokentype

import (
	"fmt"

	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

type DData struct {
	testtemplate.DataCommon

	ID           string
	Name         string
	WithSelector string
}

func (d *DData) TFID() string {
	return fmt.Sprintf("data.%s.%s", DataSourceType, d.RName())
}

type DDataList struct {
	testtemplate.DataCommon

	WithSelector string
}

func (d *DDataList) TFID() string {
	return fmt.Sprintf("data.%s.%s", DataSourceListType, d.RName())
}
