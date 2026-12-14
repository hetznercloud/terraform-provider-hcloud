package loadbalancertype

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

func TestModel(t *testing.T) {
	t.Run("minimal", func(t *testing.T) {
		ctx := context.Background()
		in := &hcloud.LoadBalancerType{
			ID:                      1,
			Name:                    "lb11",
			Description:             "LB11",
			MaxConnections:          10000,
			MaxServices:             5,
			MaxTargets:              25,
			MaxAssignedCertificates: 10,
		}
		o := &model{}
		assert.Nil(t, o.FromAPI(ctx, in))
		assert.Equal(t, int64(1), o.ID.ValueInt64())
		assert.Equal(t, "lb11", o.Name.ValueString())
		assert.Equal(t, "LB11", o.Description.ValueString())
		assert.Equal(t, int64(10000), o.MaxConnections.ValueInt64())
		assert.Equal(t, int64(5), o.MaxServices.ValueInt64())
		assert.Equal(t, int64(25), o.MaxTargets.ValueInt64())
		assert.Equal(t, int64(10), o.MaxAssignedCertificates.ValueInt64())

		assert.False(t, o.IsDeprecated.ValueBool())
		assert.True(t, o.DeprecationAnnounced.IsNull())
		assert.True(t, o.UnavailableAfter.IsNull())

		obj, diags := o.ToTerraform(ctx)
		assert.Nil(t, diags)
		assert.Equal(t, o.tfType(), obj.Type(ctx))
	})

	t.Run("deprecated", func(t *testing.T) {
		ctx := context.Background()
		in := &hcloud.LoadBalancerType{
			ID:                      1,
			Name:                    "lb11",
			Description:             "LB11",
			MaxConnections:          10000,
			MaxServices:             5,
			MaxTargets:              25,
			MaxAssignedCertificates: 10,
			DeprecatableResource: hcloud.DeprecatableResource{
				Deprecation: &hcloud.DeprecationInfo{
					Announced:        time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
					UnavailableAfter: time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC),
				},
			},
		}
		o := &model{}
		assert.Nil(t, o.FromAPI(ctx, in))
		assert.Equal(t, int64(1), o.ID.ValueInt64())
		assert.Equal(t, "lb11", o.Name.ValueString())
		assert.Equal(t, "LB11", o.Description.ValueString())
		assert.Equal(t, int64(10000), o.MaxConnections.ValueInt64())
		assert.Equal(t, int64(5), o.MaxServices.ValueInt64())
		assert.Equal(t, int64(25), o.MaxTargets.ValueInt64())
		assert.Equal(t, int64(10), o.MaxAssignedCertificates.ValueInt64())

		assert.True(t, o.IsDeprecated.ValueBool())
		assert.Equal(t, "2025-01-01T00:00:00Z", o.DeprecationAnnounced.ValueString())
		assert.Equal(t, "2025-04-01T00:00:00Z", o.UnavailableAfter.ValueString())

		obj, diags := o.ToTerraform(ctx)
		assert.Nil(t, diags)
		assert.Equal(t, o.tfType(), obj.Type(ctx))
	})
}
