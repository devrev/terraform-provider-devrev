/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package common

import (
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"go.uber.org/mock/gomock"
)

func TestResourceLifecycle(t *testing.T) {
	type testModel struct {
		ID    *string `tfsdk:"id"`
		Title *string `tfsdk:"title"`
	}
	const objectType = "test"
	resourceSchema := schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
			},
			"title": schema.StringAttribute{
				Required: true,
			},
		},
	}

	client := NewMockClient(gomock.NewController(t))
	r := NewResource(objectType, func() any { return new(testModel) }, resourceSchema)
	var configureRes resource.ConfigureResponse
	r.Configure(t.Context(), resource.ConfigureRequest{
		ProviderData: client,
	}, &configureRes)
	if configureRes.Diagnostics.HasError() {
		t.Fatalf("Configure returned errors: %v", configureRes.Diagnostics)
	}

	current := testModel{
		ID:    new("test-id"),
		Title: new("New title"),
	}
	state := tfsdk.State{
		Schema: resourceSchema,
	}
	if diags := state.Set(t.Context(), current); diags.HasError() {
		t.Fatalf("Set prior state: %v", diags)
	}
	result := gomock.AssignableToTypeOf(new(testModel))

	assertState := func(t *testing.T, state tfsdk.State, want testModel) {
		t.Helper()
		var got testModel
		if diags := state.Get(t.Context(), &got); diags.HasError() {
			t.Fatalf("Decode response state: %v", diags)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("State = %+v, want %+v", got, want)
		}
	}

	t.Run("create", func(t *testing.T) {
		ctx := t.Context()
		create := testModel{
			Title: new("New title"),
		}
		plan := tfsdk.Plan{
			Schema: resourceSchema,
		}
		if diags := plan.Set(ctx, create); diags.HasError() {
			t.Fatalf("Set create plan: %v", diags)
		}
		client.EXPECT().
			Create(ctx, objectType, &create, result).
			SetArg(3, current).
			Return(nil)

		res := resource.CreateResponse{
			State: tfsdk.State{
				Schema: resourceSchema,
			},
		}
		r.Create(ctx, resource.CreateRequest{
			Plan: plan,
		}, &res)
		if len(res.Diagnostics) != 0 {
			t.Fatalf("Create returned unexpected diagnostics: %v", res.Diagnostics)
		}
		assertState(t, res.State, current)
	})

	t.Run("read", func(t *testing.T) {
		ctx := t.Context()
		refreshed := testModel{
			ID:    new("test-id"),
			Title: new("Refreshed title"),
		}
		client.EXPECT().
			Get(ctx, objectType, &current, result).
			SetArg(3, refreshed).
			Return(true, nil)

		res := resource.ReadResponse{
			State: state,
		}
		r.Read(ctx, resource.ReadRequest{
			State: state,
		}, &res)
		if len(res.Diagnostics) != 0 {
			t.Fatalf("Read returned unexpected diagnostics: %v", res.Diagnostics)
		}
		assertState(t, res.State, refreshed)
	})

	t.Run("read_not_found", func(t *testing.T) {
		ctx := t.Context()
		client.EXPECT().
			Get(ctx, objectType, &current, result).
			Return(false, nil)

		res := resource.ReadResponse{
			State: state,
		}
		r.Read(ctx, resource.ReadRequest{
			State: state,
		}, &res)
		if len(res.Diagnostics) != 0 {
			t.Fatalf("Read returned unexpected diagnostics: %v", res.Diagnostics)
		}
		if !res.State.Raw.IsNull() {
			t.Errorf("State = %v, want null", res.State.Raw)
		}
	})

	t.Run("read_client_error", func(t *testing.T) {
		ctx := t.Context()
		clientError := newErrorDiagnostics("API Request Error", "The request failed.")
		client.EXPECT().
			Get(ctx, objectType, &current, result).
			Return(false, clientError)

		res := resource.ReadResponse{
			State: state,
		}
		r.Read(ctx, resource.ReadRequest{
			State: state,
		}, &res)
		if !res.Diagnostics.Equal(clientError) {
			t.Errorf("Diagnostics = %v, want %v", res.Diagnostics, clientError)
		}
		assertState(t, res.State, current)
	})

	t.Run("update", func(t *testing.T) {
		ctx := t.Context()
		update := testModel{
			ID:    new("test-id"),
			Title: new("Updated title"),
		}
		plan := tfsdk.Plan{
			Schema: resourceSchema,
		}
		if diags := plan.Set(ctx, update); diags.HasError() {
			t.Fatalf("Set update plan: %v", diags)
		}
		client.EXPECT().
			Update(ctx, objectType, &current, &update, result).
			SetArg(4, update).
			Return(nil)

		res := resource.UpdateResponse{
			State: state,
		}
		r.Update(ctx, resource.UpdateRequest{
			State: state,
			Plan:  plan,
		}, &res)
		if len(res.Diagnostics) != 0 {
			t.Fatalf("Update returned unexpected diagnostics: %v", res.Diagnostics)
		}
		assertState(t, res.State, update)
	})

	t.Run("delete", func(t *testing.T) {
		ctx := t.Context()
		client.EXPECT().
			Delete(ctx, objectType, &current).
			Return(nil)

		res := resource.DeleteResponse{
			State: state,
		}
		r.Delete(ctx, resource.DeleteRequest{
			State: state,
		}, &res)
		if len(res.Diagnostics) != 0 {
			t.Fatalf("Delete returned unexpected diagnostics: %v", res.Diagnostics)
		}
		if !res.State.Raw.IsNull() {
			t.Errorf("State = %v, want null", res.State.Raw)
		}
	})

	t.Run("import_state", func(t *testing.T) {
		ctx := t.Context()
		const importID = "imported-id"
		res := resource.ImportStateResponse{
			State: tfsdk.State{
				Schema: resourceSchema,
			},
		}
		res.State.RemoveResource(ctx)
		r.ImportState(ctx, resource.ImportStateRequest{
			ID: importID,
		}, &res)
		if len(res.Diagnostics) != 0 {
			t.Fatalf("ImportState returned unexpected diagnostics: %v", res.Diagnostics)
		}
		assertState(t, res.State, testModel{
			ID: new(importID),
		})
	})
}
