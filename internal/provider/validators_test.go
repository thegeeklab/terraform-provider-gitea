package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestValidateIntegerString(t *testing.T) {
	tests := []struct {
		name    string
		value   types.String
		wantErr bool
	}{
		{"valid", types.StringValue("17"), false},
		{"zero", types.StringValue("0"), false},
		{"invalid", types.StringValue("abc"), true},
		{"negative", types.StringValue("-1"), true},
		{"overflow", types.StringValue("999999999999999999999999"), true},
		{"null", types.StringNull(), false},
		{"unknown", types.StringUnknown(), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validator.StringRequest{
				ConfigValue: tt.value,
				Path:        path.Root("id"),
			}
			resp := &validator.StringResponse{}

			validateIntegerString{}.ValidateString(context.Background(), req, resp)

			if gotErr := resp.Diagnostics.HasError(); gotErr != tt.wantErr {
				t.Fatalf("ValidateString() error = %v, want %v", gotErr, tt.wantErr)
			}
		})
	}
}
