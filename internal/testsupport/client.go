package testsupport

import (
	"fmt"
	"log"
	"os"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

// CreateClient creates a new *hcloud.Client which authenticates using the
// HCLOUD_TOKEN variable.
func CreateClient() (*hcloud.Client, error) {
	if os.Getenv("HCLOUD_TOKEN") == "" {
		return nil, fmt.Errorf("empty HCLOUD_TOKEN")
	}
	opts := []hcloud.ClientOption{
		hcloud.WithToken(os.Getenv("HCLOUD_TOKEN")),
		hcloud.WithApplication("hcloud-terraform", "testing"),
		hcloud.WithDebugWriter(log.Writer()),
	}

	if value := os.Getenv("HCLOUD_ENDPOINT"); value != "" {
		opts = append(opts, hcloud.WithEndpoint(value))
	}
	if value := os.Getenv("HETZNER_ENDPOINT"); value != "" {
		opts = append(opts, hcloud.WithHetznerEndpoint(value))
	}

	return hcloud.NewClient(opts...), nil
}
