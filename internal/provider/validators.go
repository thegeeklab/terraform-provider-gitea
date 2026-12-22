package provider

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// validateIntegerString ensures a string attribute holds a valid base-10 int64.
type validateIntegerString struct{}

func (v validateIntegerString) Description(_ context.Context) string {
	return "value must be a valid non-negative integer"
}

func (v validateIntegerString) MarkdownDescription(_ context.Context) string {
	return "value must be a valid non-negative integer"
}

func (v validateIntegerString) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	value := req.ConfigValue.ValueString()
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid Integer Value",
			fmt.Sprintf("Value %q must be a valid integer: %s", value, err.Error()),
		)
		return
	}

	if n < 0 {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid Integer Value",
			fmt.Sprintf("Value %q must be a non-negative integer", value),
		)
	}
}
