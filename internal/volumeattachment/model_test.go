package volumeattachment

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

func TestModel(t *testing.T) {
	ctx := t.Context()

	t.Run("attached", func(t *testing.T) {
		in := &hcloud.Volume{
			ID:     42,
			Server: &hcloud.Server{ID: 12},
		}

		o := &model{}
		assert.Nil(t, o.FromAPI(ctx, in))
		assert.Equal(t, "42", o.ID.ValueString())
		assert.Equal(t, int64(42), o.VolumeID.ValueInt64())
		assert.Equal(t, int64(12), o.ServerID.ValueInt64())
		assert.True(t, o.Automount.IsNull())
	})

	t.Run("detached", func(t *testing.T) {
		in := &hcloud.Volume{
			ID: 42,
		}

		o := &model{}
		assert.Nil(t, o.FromAPI(ctx, in))
		assert.Equal(t, "42", o.ID.ValueString())
		assert.Equal(t, int64(42), o.VolumeID.ValueInt64())
		assert.True(t, o.ServerID.IsNull())
	})
}
