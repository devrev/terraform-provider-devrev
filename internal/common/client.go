/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package common

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

type Client interface {
	// Create creates a new object of type `objectType` using `plan`,
	// filling `result`.
	//
	// `plan` and `result` must be initialized models for the object type.
	Create(ctx context.Context, objectType string, plan, result any) diag.Diagnostics

	// Get gets an object of type `objectType` using `identity`, filling
	// `result` and returning `true` if found, otherwise `false` if
	// nonexistent.
	//
	// `identity` and `result` must be initialized models for the object
	// type.
	Get(ctx context.Context, objectType string, identity, result any) (bool, diag.Diagnostics)

	// Update updates an existing object of type `objectType` with known
	// value `state` using `plan`, filling `result`.
	//
	// `state`, `plan`, and `result` must be initialized models for the
	// object type.
	Update(ctx context.Context, objectType string, state, plan, result any) diag.Diagnostics

	// Delete deletes an existing object of type `objectType` for
	// `identity`.
	//
	// It is not an error if the object doesn't exist. `identity` must be
	// initialized models for the object type.
	Delete(ctx context.Context, objectType string, identity any) diag.Diagnostics
}
