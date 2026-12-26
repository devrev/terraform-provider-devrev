/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package common

import (
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"go.uber.org/mock/gomock"
)

func TestDataSourceRead(t *testing.T) {
	type testModel struct {
		ID    *string `tfsdk:"id"`
		Title *string `tfsdk:"title"`
	}
	const objectType = "test"
	dataSourceSchema := schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required: true,
			},
			"title": schema.StringAttribute{
				Computed: true,
			},
		},
	}
	client := NewMockClient(gomock.NewController(t))
	ds := NewDataSource(objectType, func() any { return new(testModel) }, dataSourceSchema)
	var configureRes datasource.ConfigureResponse
	ds.Configure(t.Context(), datasource.ConfigureRequest{
		ProviderData: client,
	}, &configureRes)
	if configureRes.Diagnostics.HasError() {
		t.Fatalf("Configure returned errors: %v", configureRes.Diagnostics)
	}

	identity := testModel{
		ID: new("test-id"),
	}
	config := tfsdk.State{
		Schema: dataSourceSchema,
	}
	if diags := config.Set(t.Context(), identity); diags.HasError() {
		t.Fatalf("Set test configuration: %v", diags)
	}
	req := datasource.ReadRequest{
		Config: tfsdk.Config{
			Schema: dataSourceSchema,
			Raw:    config.Raw,
		},
	}
	result := gomock.AssignableToTypeOf(new(testModel))

	t.Run("success", func(t *testing.T) {
		ctx := t.Context()
		want := testModel{
			ID:    new("test-id"),
			Title: new("Example object"),
		}
		client.EXPECT().
			Get(ctx, objectType, &identity, result).
			SetArg(3, want).
			Return(true, nil)

		res := datasource.ReadResponse{
			State: tfsdk.State{
				Schema: dataSourceSchema,
			},
		}
		ds.Read(ctx, req, &res)
		if len(res.Diagnostics) != 0 {
			t.Fatalf("Read returned unexpected diagnostics: %v", res.Diagnostics)
		}

		var got testModel
		if diags := res.State.Get(ctx, &got); diags.HasError() {
			t.Fatalf("Decode response state: %v", diags)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("Read state = %+v, want %+v", got, want)
		}
	})

	t.Run("not_found", func(t *testing.T) {
		ctx := t.Context()
		client.EXPECT().
			Get(ctx, objectType, &identity, result).
			Return(false, nil)

		res := datasource.ReadResponse{
			State: tfsdk.State{
				Schema: dataSourceSchema,
			},
		}
		ds.Read(ctx, req, &res)
		if len(res.Diagnostics) != 1 || !res.Diagnostics.HasError() || res.Diagnostics[0].Summary() != "Object Not Found" {
			t.Errorf("Read diagnostics = %v, want one Object Not Found error", res.Diagnostics)
		}
	})

	t.Run("client_error", func(t *testing.T) {
		ctx := t.Context()
		clientError := newErrorDiagnostics("API Request Error", "The request failed.")
		client.EXPECT().
			Get(ctx, objectType, &identity, result).
			Return(false, clientError)

		res := datasource.ReadResponse{
			State: tfsdk.State{
				Schema: dataSourceSchema,
			},
		}
		ds.Read(ctx, req, &res)
		if !res.Diagnostics.Equal(clientError) {
			t.Errorf("Read diagnostics = %v, want %v", res.Diagnostics, clientError)
		}
	})
}
