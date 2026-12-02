package inferencetokentype

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

func TestModel(t *testing.T) {
	t.Run("usage_based", func(t *testing.T) {
		ctx := context.Background()
		in := &hcloud.InferenceTokenType{
			ID:          1234,
			Name:        "usage-example",
			Description: "Usage based",
			Kind:        hcloud.InferenceTokenKindUsageBased,
			Available:   true,
		}
		o := &model{}
		assert.Nil(t, o.FromAPI(ctx, in))
		assert.Equal(t, int64(1234), o.ID.ValueInt64())
		assert.Equal(t, "usage-example", o.Name.ValueString())
		assert.Equal(t, "Usage based", o.Description.ValueString())
		assert.Equal(t, "usage_based", o.Kind.ValueString())

		assert.True(t, o.Available.ValueBool())
		assert.False(t, o.IsDeprecated.ValueBool())
	})

	t.Run("subscription", func(t *testing.T) {
		ctx := context.Background()
		in := &hcloud.InferenceTokenType{
			ID:          1234,
			Name:        "subscription-example",
			Description: "Subscription",
			Kind:        hcloud.InferenceTokenKindSubscription,
			Available:   false,
			DeprecatableResource: hcloud.DeprecatableResource{
				Deprecation: &hcloud.DeprecationInfo{
					Announced:        time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
					UnavailableAfter: time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC),
				},
			},
		}
		o := &model{}
		assert.Nil(t, o.FromAPI(ctx, in))
		assert.Equal(t, int64(1234), o.ID.ValueInt64())
		assert.Equal(t, "subscription-example", o.Name.ValueString())
		assert.Equal(t, "Subscription", o.Description.ValueString())
		assert.Equal(t, "subscription", o.Kind.ValueString())

		assert.False(t, o.Available.ValueBool())
		assert.True(t, o.IsDeprecated.ValueBool())
	})
}
