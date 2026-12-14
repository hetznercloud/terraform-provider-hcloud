package firewallattachment

import (
	"fmt"

	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

// RDataAttachment defines the fields for the
// "testdata/r/hcloud_firewall_attachment" template.
//
// Fields ending in Ref are meant to contain a string referencing a Terraform
// value.
type RDataAttachment struct {
	testtemplate.DataCommon

	FirewallIDRef  string
	ServerIDRefs   []string
	LabelSelectors []string
}

// NewRDataAttachment creates a new RDataAttachment with the passed
// terraform resource name. It references a firewall using fwIDRef.
func NewRDataAttachment(resName, fwIDRef string) *RDataAttachment {
	d := RDataAttachment{FirewallIDRef: fwIDRef}
	d.SetRName(resName)
	return &d
}

// TFID returns the resource identifier.
func (d *RDataAttachment) TFID() string {
	return fmt.Sprintf("%s.%s", ResourceType, d.RName())
}
