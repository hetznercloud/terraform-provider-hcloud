package sshkey

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/kit/randutil"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/kit/sshutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testtemplate"
)

// GetAPIResource returns a [testsupport.GetAPIResourceFunc] for [hcloud.SSHKey].
func GetAPIResource() testsupport.GetAPIResourceFunc[hcloud.SSHKey] {
	return func(c *hcloud.Client, attrs map[string]string) (*hcloud.SSHKey, error) {
		result, _, err := c.SSHKey.Get(context.Background(), attrs["id"])
		return result, err
	}
}

// DData defines the fields for the "testdata/d/hcloud_ssh_key"
// template.
type DData struct {
	testtemplate.DataCommon

	SSHKeyID      string
	SSHKeyName    string
	LabelSelector string
}

// TFID returns the data source identifier.
func (d *DData) TFID() string {
	return fmt.Sprintf("data.%s.%s", DataSourceType, d.RName())
}

// DDataList defines the fields for the "testdata/d/hcloud_ssh_keys"
// template.
type DDataList struct {
	testtemplate.DataCommon
	LabelSelector string
}

// TFID returns the data source identifier.
func (d *DDataList) TFID() string {
	return fmt.Sprintf("data.%s.%s", DataSourceListType, d.RName())
}

// RData defines the fields for the "testdata/r/hcloud_ssh_key"
// template.
type RData struct {
	testtemplate.DataCommon

	Name      string
	PublicKey string
	Labels    map[string]string

	// Internal properties
	PrivateKey  string // nolint: gosec
	FingerPrint string
}

// TFID returns the resource identifier.
func (d *RData) TFID() string {
	return fmt.Sprintf("%s.%s", ResourceType, d.RName())
}

type Blueprint struct {
	SSHKeyA *RData
	SSHKeyB *RData
}

func NewBlueprint(t *testing.T) *Blueprint {
	t.Helper()

	b := &Blueprint{}

	{
		sshPrivateKey, sshPublicKey, err := sshutil.GenerateKeyPair()
		require.NoError(t, err)

		sshFingerprint, err := sshutil.GetPublicKeyFingerprint(sshPublicKey)
		require.NoError(t, err)

		b.SSHKeyA = &RData{
			Name:        "a-" + randutil.GenerateID(),
			PrivateKey:  strings.TrimSpace(string(sshPrivateKey)),
			PublicKey:   strings.TrimSpace(string(sshPublicKey)),
			FingerPrint: sshFingerprint,
			Labels:      map[string]string{"key": randutil.GenerateID()},
		}
		b.SSHKeyA.SetRName("a")
	}

	{
		sshPrivateKey, sshPublicKey, err := sshutil.GenerateKeyPair()
		require.NoError(t, err)

		sshFingerprint, err := sshutil.GetPublicKeyFingerprint(sshPublicKey)
		require.NoError(t, err)

		b.SSHKeyB = &RData{
			Name:        "b-" + randutil.GenerateID(),
			PrivateKey:  strings.TrimSpace(string(sshPrivateKey)),
			PublicKey:   strings.TrimSpace(string(sshPublicKey)),
			FingerPrint: sshFingerprint,
			Labels:      map[string]string{"key": randutil.GenerateID()},
		}
		b.SSHKeyB.SetRName("b")
	}

	return b
}
