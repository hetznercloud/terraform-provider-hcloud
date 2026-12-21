package testsupport

import (
	"fmt"
	"log"
	"os"
	"testing"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/mockutil"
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

// CreateMockClient creates a mock *hcloud.Client which expect the given requests.
func CreateMockClient(t *testing.T, requests []mockutil.Request) *hcloud.Client {
	server := mockutil.NewServer(t, requests)

	return hcloud.NewClient(
		hcloud.WithEndpoint(server.URL),
		hcloud.WithRetryOpts(hcloud.RetryOpts{BackoffFunc: hcloud.ConstantBackoff(0), MaxRetries: 3}),
		hcloud.WithPollOpts(hcloud.PollOpts{BackoffFunc: hcloud.ConstantBackoff(0)}),
	)
}
