package validateutil

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ validator.Int64 = IsZeroDeprecatedValidator{}

type IsZeroDeprecatedValidator struct {
	details string
}

// IsZeroDeprecated raises a warning if the attribute is configured with 0.
func IsZeroDeprecated(details string) IsZeroDeprecatedValidator {
	return IsZeroDeprecatedValidator{details: details}
}

func (v IsZeroDeprecatedValidator) Description(_ context.Context) string {
	return "Attribute value 0 is deprecated."
}

func (v IsZeroDeprecatedValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v IsZeroDeprecatedValidator) ValidateInt64(_ context.Context, req validator.Int64Request, resp *validator.Int64Response) {
	if req.ConfigValue.IsUnknown() || req.ConfigValue.IsNull() {
		return
	}
	if req.ConfigValue.ValueInt64() != 0 {
		return
	}

	resp.Diagnostics.Append(diag.NewAttributeWarningDiagnostic(
		req.Path,
		"Deprecated Attribute Value",
		v.details,
	))
}
