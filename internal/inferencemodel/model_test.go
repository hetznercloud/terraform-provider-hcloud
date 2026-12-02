package inferencemodel

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

func TestModel(t *testing.T) {
	t.Run("full", func(t *testing.T) {
		ctx := context.Background()
		in := &hcloud.InferenceModel{
			ID:            42,
			Name:          "Qwen/Qwen3.8-27B",
			Description:   "Qwen3.8 27B",
			Category:      "public",
			Quantization:  new("BF16"),
			ParameterSize: new("27B"),
			ContextSize:   new(int64(32768)),
			Tasks:         []string{"chat", "code"},
		}
		o := &model{}
		assert.Nil(t, o.FromAPI(ctx, in))
		assert.Equal(t, int64(42), o.ID.ValueInt64())
		assert.Equal(t, "Qwen/Qwen3.8-27B", o.Name.ValueString())
		assert.Equal(t, "Qwen3.8 27B", o.Description.ValueString())
		assert.Equal(t, "public", o.Category.ValueString())
		assert.Len(t, o.Tasks.Elements(), 2)
		assert.Equal(t, "BF16", o.Quantization.ValueString())
		assert.Equal(t, "27B", o.ParameterSize.ValueString())
		assert.Equal(t, int64(32768), o.ContextSize.ValueInt64())
		assert.False(t, o.IsDeprecated.ValueBool())

		_, diags := o.ToTerraform(ctx)
		assert.Nil(t, diags)
	})

	t.Run("unknown values and deprecated", func(t *testing.T) {
		ctx := context.Background()
		in := &hcloud.InferenceModel{
			ID:          43,
			Name:        "example/legacy",
			Description: "Legacy",
			DeprecatableResource: hcloud.DeprecatableResource{
				Deprecation: &hcloud.DeprecationInfo{
					Announced:        time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
					UnavailableAfter: time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC),
				},
			},
		}
		o := &model{}
		assert.Nil(t, o.FromAPI(ctx, in))
		assert.True(t, o.Category.IsNull())
		assert.True(t, o.Quantization.IsNull())
		assert.True(t, o.ParameterSize.IsNull())
		assert.True(t, o.ContextSize.IsNull())
		assert.True(t, o.Tasks.IsNull())
		assert.True(t, o.IsDeprecated.ValueBool())

		_, diags := o.ToTerraform(ctx)
		assert.Nil(t, diags)
	})
}
