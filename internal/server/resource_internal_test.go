package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/mockutil"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
)

func TestPublicNetUpdateDecision(t *testing.T) {
	var (
		unassign7 = mockutil.Request{
			Method: "POST", Path: "/primary_ips/7/actions/unassign",
			Status:  http.StatusCreated,
			JSONRaw: `{"action": {"id": 10, "status": "success"}}`,
		}
		unassign7NotFound = mockutil.Request{
			Method: "POST", Path: "/primary_ips/7/actions/unassign",
			Status:  http.StatusNotFound,
			JSONRaw: `{"error": {"code": "not_found", "message": "primary ip not found"}}`,
		}
		delete7 = mockutil.Request{
			Method: "DELETE", Path: "/primary_ips/7",
			Status: http.StatusNoContent,
		}
		delete7NotFound = mockutil.Request{
			Method: "DELETE", Path: "/primary_ips/7",
			Status:  http.StatusNotFound,
			JSONRaw: `{"error": {"code": "not_found", "message": "primary ip not found"}}`,
		}
		assign42 = mockutil.Request{
			Method: "POST", Path: "/primary_ips/42/actions/assign",
			Want: func(t *testing.T, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				assert.JSONEq(t, `{"assignee_id": 1, "assignee_type": "server"}`, string(body))
			},
			Status:  http.StatusCreated,
			JSONRaw: `{"action": {"id": 11, "status": "success"}}`,
		}
		assign42NotFound = mockutil.Request{
			Method: "POST", Path: "/primary_ips/42/actions/assign",
			Status:  http.StatusNotFound,
			JSONRaw: `{"error": {"code": "not_found", "message": "primary ip not found"}}`,
		}
		createFn = func(ipType hcloud.PrimaryIPType) mockutil.Request {
			return mockutil.Request{
				Method: "POST", Path: "/primary_ips",
				Want: func(t *testing.T, r *http.Request) {
					var body map[string]any
					require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
					delete(body, "name")
					assert.Equal(t, map[string]any{
						"type":          string(ipType),
						"assignee_id":   float64(1),
						"assignee_type": "server",
						"auto_delete":   true,
					}, body)
				},
				Status: http.StatusCreated,
				JSONRaw: fmt.Sprintf(`{
						"primary_ip": {"id": 43, "type": %q, "assignee_id": 1, "assignee_type": "server"},
						"action": {"id": 12, "status": "success"}
					}`, ipType),
			}
		}
		createError = mockutil.Request{
			Method: "POST", Path: "/primary_ips",
			Status:  http.StatusForbidden,
			JSONRaw: `{"error": {"code": "forbidden", "message": "insufficient permissions"}}`,
		}
		powerOn = mockutil.Request{
			Method: "POST", Path: "/servers/1/actions/poweron",
			Status:  http.StatusCreated,
			JSONRaw: `{"action": {"id": 20, "status": "success"}}`,
		}
	)

	testCases := []struct {
		name string

		ipEnabled             bool
		ipEnabledInRemoveDiff bool
		ipID                  int64
		ipIDInRemoveDiff      int64
		serverIPID            int64
		ipType                hcloud.PrimaryIPType

		requests []mockutil.Request
		wantErr  string
	}{
		// ipEnabled && ipID != 0 && ipID == serverIPID
		{
			// After an import, public_net is not in the state, so the configured
			// primary ip shows up as added while the server already uses it.
			name:                  "primary ip already assigned",
			ipEnabled:             true,
			ipEnabledInRemoveDiff: true,
			ipID:                  42,
			ipIDInRemoveDiff:      0,
			serverIPID:            42,
		},
		{
			// The public_net block changed (e.g. the other ip type), but this
			// primary ip stays the same.
			name:                  "primary ip already assigned, previously managed in state",
			ipEnabled:             true,
			ipEnabledInRemoveDiff: true,
			ipID:                  42,
			ipIDInRemoveDiff:      42,
			serverIPID:            42,
		},

		// ipEnabled && ipID != 0
		{
			name:                  "assign primary ip to server without primary ip",
			ipEnabled:             true,
			ipEnabledInRemoveDiff: false,
			ipID:                  42,
			ipIDInRemoveDiff:      0,
			serverIPID:            0,
			requests:              []mockutil.Request{assign42},
		},
		{
			name:                  "replace auto generated primary ip",
			ipEnabled:             true,
			ipEnabledInRemoveDiff: true,
			ipID:                  42,
			ipIDInRemoveDiff:      0,
			serverIPID:            7,
			requests:              []mockutil.Request{unassign7, delete7, assign42},
		},
		{
			name:                  "replace managed primary ip",
			ipEnabled:             true,
			ipEnabledInRemoveDiff: true,
			ipID:                  42,
			ipIDInRemoveDiff:      7,
			serverIPID:            7,
			requests:              []mockutil.Request{unassign7, assign42},
		},
		{
			name:                  "replace primary ip fails to unassign",
			ipEnabled:             true,
			ipEnabledInRemoveDiff: true,
			ipID:                  42,
			ipIDInRemoveDiff:      0,
			serverIPID:            7,
			requests:              []mockutil.Request{unassign7NotFound},
			wantErr:               "primary ip not found (not_found)",
		},
		{
			name:                  "replace primary ip fails to delete",
			ipEnabled:             true,
			ipEnabledInRemoveDiff: true,
			ipID:                  42,
			ipIDInRemoveDiff:      0,
			serverIPID:            7,
			requests:              []mockutil.Request{unassign7, delete7NotFound, powerOn},
			wantErr:               "primary ip not found (not_found)",
		},
		{
			name:                  "replace primary ip fails to assign",
			ipEnabled:             true,
			ipEnabledInRemoveDiff: true,
			ipID:                  42,
			ipIDInRemoveDiff:      0,
			serverIPID:            7,
			requests:              []mockutil.Request{unassign7, delete7, assign42NotFound, powerOn},
			wantErr:               "primary ip not found (not_found)",
		},

		// !ipEnabled && ipID == 0
		{
			// The public_net block changed (e.g. the other ip type), but this
			// ip type stays disabled.
			name:                  "stays disabled",
			ipEnabled:             false,
			ipEnabledInRemoveDiff: false,
			ipID:                  0,
			ipIDInRemoveDiff:      0,
			serverIPID:            0,
		},
		{
			name:                  "disable auto generated primary ip",
			ipEnabled:             false,
			ipEnabledInRemoveDiff: true,
			ipID:                  0,
			ipIDInRemoveDiff:      0,
			serverIPID:            7,
			requests:              []mockutil.Request{unassign7, delete7},
		},
		{
			name:                  "disable managed primary ip",
			ipEnabled:             false,
			ipEnabledInRemoveDiff: true,
			ipID:                  0,
			ipIDInRemoveDiff:      7,
			serverIPID:            7,
			requests:              []mockutil.Request{unassign7},
		},
		{
			name:                  "disable primary ip fails to unassign",
			ipEnabled:             false,
			ipEnabledInRemoveDiff: true,
			ipID:                  0,
			ipIDInRemoveDiff:      0,
			serverIPID:            7,
			requests:              []mockutil.Request{unassign7NotFound, powerOn},
			wantErr:               "primary ip not found (not_found)",
		},
		{
			name:                  "disable primary ip fails to delete",
			ipEnabled:             false,
			ipEnabledInRemoveDiff: true,
			ipID:                  0,
			ipIDInRemoveDiff:      0,
			serverIPID:            7,
			requests:              []mockutil.Request{unassign7, delete7NotFound, powerOn},
			wantErr:               "primary ip not found (not_found)",
		},

		// ipEnabled && ipID == 0
		{
			name:                  "enable creates auto generated ipv4 primary ip",
			ipEnabled:             true,
			ipEnabledInRemoveDiff: false,
			ipID:                  0,
			ipIDInRemoveDiff:      0,
			serverIPID:            0,
			ipType:                hcloud.PrimaryIPTypeIPv4,
			requests:              []mockutil.Request{createFn(hcloud.PrimaryIPTypeIPv4)},
		},
		{
			name:                  "enable creates auto generated ipv6 primary ip",
			ipEnabled:             true,
			ipEnabledInRemoveDiff: false,
			ipID:                  0,
			ipIDInRemoveDiff:      0,
			serverIPID:            0,
			ipType:                hcloud.PrimaryIPTypeIPv6,
			requests:              []mockutil.Request{createFn(hcloud.PrimaryIPTypeIPv6)},
		},
		{
			name:                  "switch from managed to auto generated ipv4 primary ip",
			ipEnabled:             true,
			ipEnabledInRemoveDiff: true,
			ipID:                  0,
			ipIDInRemoveDiff:      7,
			serverIPID:            7,
			ipType:                hcloud.PrimaryIPTypeIPv4,
			requests:              []mockutil.Request{unassign7, createFn(hcloud.PrimaryIPTypeIPv4)},
		},
		{
			name:                  "switch from managed to auto generated ipv6 primary ip",
			ipEnabled:             true,
			ipEnabledInRemoveDiff: true,
			ipID:                  0,
			ipIDInRemoveDiff:      7,
			serverIPID:            7,
			ipType:                hcloud.PrimaryIPTypeIPv6,
			requests:              []mockutil.Request{unassign7, createFn(hcloud.PrimaryIPTypeIPv6)},
		},
		{
			// The public_net block changed (e.g. the other ip type), but this
			// ip type stays enabled with its auto generated primary ip.
			name:                  "stays enabled with auto generated primary ip",
			ipEnabled:             true,
			ipEnabledInRemoveDiff: true,
			ipID:                  0,
			ipIDInRemoveDiff:      0,
			serverIPID:            7,
		},
		{
			name:                  "switch from managed to auto generated primary ip fails to unassign",
			ipEnabled:             true,
			ipEnabledInRemoveDiff: true,
			ipID:                  0,
			ipIDInRemoveDiff:      7,
			serverIPID:            7,
			requests:              []mockutil.Request{unassign7NotFound, powerOn},
			wantErr:               "primary ip not found (not_found)",
		},
		{
			name:                  "enable fails to create auto generated primary ip",
			ipEnabled:             true,
			ipEnabledInRemoveDiff: false,
			ipID:                  0,
			ipIDInRemoveDiff:      0,
			serverIPID:            0,
			requests:              []mockutil.Request{createError, powerOn},
			wantErr:               "insufficient permissions (forbidden)",
		},

		// !ipEnabled && ipID != 0
		{
			name:                  "disabled with primary ip id is not allowed",
			ipEnabled:             false,
			ipEnabledInRemoveDiff: false,
			ipID:                  42,
			ipIDInRemoveDiff:      0,
			serverIPID:            0,
			requests:              []mockutil.Request{powerOn},
			wantErr:               "this operation is not allowed",
		},
	}

	for _, tc := range testCases {
		ipTypes := []hcloud.PrimaryIPType{hcloud.PrimaryIPTypeIPv4, hcloud.PrimaryIPTypeIPv6}
		if tc.ipType != "" {
			ipTypes = []hcloud.PrimaryIPType{tc.ipType}
		}

		for _, ipType := range ipTypes {
			t.Run(tc.name+"/"+string(ipType), func(t *testing.T) {
				client := testsupport.CreateMockClient(t, tc.requests)

				diags := publicNetUpdateDecision(
					t.Context(),
					client,
					tc.ipEnabled,
					tc.ipEnabledInRemoveDiff,
					tc.ipID,
					tc.ipIDInRemoveDiff,
					&hcloud.Server{ID: 1},
					tc.serverIPID,
					ipType,
				)

				if tc.wantErr == "" {
					assert.Nil(t, diags)
					return
				}

				require.NotNil(t, diags, "expected an error")
				require.Len(t, diags, 1)
				assert.Contains(t, diags[0].Summary, tc.wantErr)
			})
		}
	}
}
