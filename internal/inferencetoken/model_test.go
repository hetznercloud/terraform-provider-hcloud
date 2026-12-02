package inferencetoken

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

func TestModel(t *testing.T) {
	t.Run("usage_based", func(t *testing.T) {
		ctx := context.Background()
		in := &hcloud.InferenceToken{
			ID:                 1234,
			Name:               "usage-example",
			InferenceTokenType: &hcloud.InferenceTokenType{ID: 1, Name: "usage_based"},
			Labels:             map[string]string{"key": "value"},
			KeyPrefix:          "hit_a1b2c3d4",
			CostCap:            &hcloud.Price{Net: "1.00"},
		}
		o := &model{}
		assert.Nil(t, o.FromAPI(ctx, in))
		assert.Equal(t, int64(1234), o.ID.ValueInt64())
		assert.Equal(t, "usage-example", o.Name.ValueString())
		assert.Equal(t, "usage_based", o.InferenceTokenType.ValueString())

		labels := map[string]string{}
		assert.Nil(t, o.Labels.ElementsAs(ctx, &labels, false))
		assert.Equal(t, map[string]string{"key": "value"}, labels)

		costCap := modelCostCap{}
		assert.Nil(t, costCap.FromTerraform(ctx, o.CostCap))
		assert.Equal(t, "1.00", costCap.Net.ValueString())

		assert.Equal(t, "hit_a1b2c3d4", o.KeyPrefix.ValueString())
	})

	t.Run("subscription", func(t *testing.T) {
		ctx := context.Background()
		in := &hcloud.InferenceToken{
			ID:                 1234,
			Name:               "example-subscription",
			InferenceTokenType: &hcloud.InferenceTokenType{ID: 1, Name: "subscription"},
			Labels:             map[string]string{"key": "value"},
			KeyPrefix:          "hit_a1b2c3d4",
			CostCap:            nil,
		}
		o := &model{}
		assert.Nil(t, o.FromAPI(ctx, in))
		assert.Equal(t, int64(1234), o.ID.ValueInt64())
		assert.Equal(t, "example-subscription", o.Name.ValueString())
		assert.Equal(t, "subscription", o.InferenceTokenType.ValueString())

		labels := map[string]string{}
		assert.Nil(t, o.Labels.ElementsAs(ctx, &labels, false))
		assert.Equal(t, map[string]string{"key": "value"}, labels)

		assert.Equal(t, "hit_a1b2c3d4", o.KeyPrefix.ValueString())

		assert.True(t, o.CostCap.IsNull())
	})
}
