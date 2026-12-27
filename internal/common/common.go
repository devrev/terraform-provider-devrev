/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package common

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// appendOK appends `append` diagnostics to `diags`, returning `true` if no
// error exists in `diags`, otherwise `false`.
func appendOK(diags *diag.Diagnostics, append diag.Diagnostics) bool {
	diags.Append(append...)
	return !diags.HasError()
}

// newErrorDiagnostics returns diagnostics containing an error for `summary` and
// `detail`.
func newErrorDiagnostics(summary, detail string) diag.Diagnostics {
	return diag.Diagnostics{diag.NewErrorDiagnostic(summary, detail)}
}

// ToModel populates `model` from `object`. If the destination type cannot
// represent a Terraform unknown value, it uses that type’s zero value.
func ToModel(ctx context.Context, object types.Object, model any) diag.Diagnostics {
	return object.As(ctx, model, basetypes.ObjectAsOptions{
		UnhandledUnknownAsEmpty: true,
	})
}

// FromModel constructs the object with type `modelType` and value `model`.
func FromModel(ctx context.Context, modelType map[string]attr.Type, model any) (types.Object, diag.Diagnostics) {
	return basetypes.NewObjectValueFrom(ctx, modelType, model)
}
