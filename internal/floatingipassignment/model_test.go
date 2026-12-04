package floatingipassignment

import (
	"net"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

func TestModel(t *testing.T) {
	ctx := t.Context()

	in := &hcloud.FloatingIP{
		ID:           42,
		Name:         "floating-ip",
		Type:         hcloud.FloatingIPTypeIPv4,
		IP:           net.ParseIP("131.232.99.42"),
		Network:      nil,
		HomeLocation: &hcloud.Location{Name: "fsn1"},
		Server:       &hcloud.Server{ID: 3},
		Labels:       map[string]string{"key": "value"},
		Protection:   hcloud.FloatingIPProtection{Delete: true},
	}

	o := &model{}
	assert.Nil(t, o.FromAPI(ctx, in))
	assert.Equal(t, int64(42), o.ID.ValueInt64())
	assert.Equal(t, int64(42), o.FloatingIPID.ValueInt64())
	assert.Equal(t, int64(3), o.ServerID.ValueInt64())
}
