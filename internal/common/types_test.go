/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package common

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr/xattr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestDONType(t *testing.T) {
	const workflowID = "don:integration:dvrv-us-1:devo/test:workflow/1"
	idPath := path.Root("id")
	donType := DONType{}
	tests := []struct {
		name       string
		value      basetypes.StringValue
		wantDetail string
	}{
		{
			name:  "valid ID",
			value: basetypes.NewStringValue(workflowID),
		},
		{
			name:       "misplaced prefix",
			value:      basetypes.NewStringValue("x" + workflowID),
			wantDetail: `expected an ID starting with "don:", got "x` + workflowID + `"`,
		},
		{
			name:       "empty string",
			value:      basetypes.NewStringValue(""),
			wantDetail: `expected an ID starting with "don:", got ""`,
		},
		{
			name:  "null",
			value: basetypes.NewStringNull(),
		},
		{
			name:  "unknown",
			value: basetypes.NewStringUnknown(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			want := DONValue{StringValue: tt.value}

			fromString, diags := donType.ValueFromString(ctx, tt.value)
			if len(diags) != 0 || fromString != want {
				t.Fatalf("ValueFromString() = (%#v, %v), want (%#v, no diagnostics)", fromString, diags, want)
			}

			terraformValue, err := tt.value.ToTerraformValue(ctx)
			if err != nil {
				t.Fatalf("StringValue.ToTerraformValue() returned an error: %v", err)
			}
			fromTerraform, err := donType.ValueFromTerraform(ctx, terraformValue)
			if err != nil || fromTerraform != want {
				t.Fatalf("ValueFromTerraform() = (%#v, %v), want (%#v, nil)", fromTerraform, err, want)
			}

			if got := fromTerraform.Type(ctx); !got.Equal(donType) || got.Equal(basetypes.StringType{}) {
				t.Errorf("Type() = %T, want DONType distinct from StringType", got)
			}
			if !fromTerraform.Equal(fromString) || fromTerraform.Equal(tt.value) {
				t.Error("DONValue should equal the matching DONValue only")
			}

			var response xattr.ValidateAttributeResponse
			fromTerraform.(DONValue).ValidateAttribute(ctx, xattr.ValidateAttributeRequest{
				Path: idPath,
			}, &response)
			var wantDiagnostics diag.Diagnostics
			if tt.wantDetail != "" {
				wantDiagnostics.AddAttributeError(idPath, "Invalid ID", tt.wantDetail)
			}
			if !response.Diagnostics.Equal(wantDiagnostics) {
				t.Errorf("ValidateAttribute() diagnostics = %v, want %v", response.Diagnostics, wantDiagnostics)
			}
		})
	}

	t.Run("non-string Terraform value", func(t *testing.T) {
		got, err := donType.ValueFromTerraform(t.Context(), tftypes.NewValue(tftypes.Bool, true))
		if err == nil || got != nil {
			t.Errorf("ValueFromTerraform() = (%#v, %v), want (nil, error)", got, err)
		}
	})
}
