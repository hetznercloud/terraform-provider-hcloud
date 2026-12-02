package inferencetoken

import (
	"context"
	"fmt"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/schema"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

// GetAPIResource returns a [testsupport.GetAPIResourceFunc] for [hcloud.InferenceToken].
func GetAPIResource() testsupport.GetAPIResourceFunc[hcloud.InferenceToken] {
	return func(c *hcloud.Client, attrs map[string]string) (*hcloud.InferenceToken, error) {
		result, _, err := c.InferenceToken.Get(context.Background(), attrs["id"])
		return result, err
	}
}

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

type RData struct {
	testtemplate.DataCommon
	schema.InferenceToken
	Raw string
}

func (d *RData) TFID() string {
	return fmt.Sprintf("%s.%s", ResourceType, d.RName())
}
