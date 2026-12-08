package validateutil

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

func TestIsZeroDeprecatedValidator(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		given types.Int64
		want  diag.Diagnostics
	}{
		"unknown": {
			given: types.Int64Unknown(),
		},
		"null": {
			given: types.Int64Null(),
		},
		"valid": {
			given: types.Int64Value(1),
		},
		"invalid": {
			given: types.Int64Value(0),
			want: diag.Diagnostics{
				diag.NewAttributeWarningDiagnostic(
					path.Root("test"),
					"Deprecated Attribute Value",
					"Using 0 to unassign the Floating IP is deprecated. Set the attribute to null instead.",
				),
			},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			req := validator.Int64Request{
				Path:           path.Root("test"),
				PathExpression: path.MatchRoot("test"),
				ConfigValue:    testCase.given,
			}
			resp := validator.Int64Response{}

			v := IsZeroDeprecatedValidator{details: "Using 0 to unassign the Floating IP is deprecated. Set the attribute to null instead."}
			v.ValidateInt64(t.Context(), req, &resp)

			assert.Equal(t, testCase.want, resp.Diagnostics)
		})
	}
}
