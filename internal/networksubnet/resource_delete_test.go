package networksubnet

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestResourceNetworkSubnetDeleteKeepsStateWhenAttached(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
			var (
				status = http.StatusOK
				body   string
			)

			switch {
			case req.Method == http.MethodGet && strings.HasSuffix(req.URL.Path, "/networks/123"):
				body = `{"network":{"id":123,"name":"test","ip_range":"10.0.0.0/16","subnets":[{"type":"cloud","ip_range":"10.0.0.0/24","network_zone":"eu-central","gateway":"10.0.0.1"}]}}`
			case req.Method == http.MethodPost && strings.HasSuffix(req.URL.Path, "/networks/123/actions/delete_subnet"):
				status = http.StatusUnprocessableEntity
				body = `{"error":{"code":"service_error","message":"cannot remove subnet because servers are attached to it"}}`
			default:
				t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
			}

			return &http.Response{
				StatusCode: status,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(body)),
				Request:    req,
			}, nil
		})

		client := hcloud.NewClient(hcloud.WithHTTPClient(&http.Client{Transport: transport}))
		d := schema.TestResourceDataRaw(t, Resource().Schema, map[string]any{
			"network_id":   123,
			"type":         "cloud",
			"network_zone": "eu-central",
			"ip_range":     "10.0.0.0/24",
		})
		const id = "123-10.0.0.0/24"
		d.SetId(id)

		diags := resourceNetworkSubnetDelete(context.Background(), d, client)
		if !diags.HasError() {
			t.Fatal("expected delete error, got no diagnostics")
		}
		if got := d.Id(); got != id {
			t.Fatalf("expected subnet ID %q to remain in state, got %q", id, got)
		}
	})
}
