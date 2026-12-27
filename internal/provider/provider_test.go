/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package provider

import (
	"reflect"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/devrev/terraform-provider-devrev/internal/common"
)

func TestProviderMetadata(t *testing.T) {
	const version = "v1.2.3"
	p := New(version)()
	var res provider.MetadataResponse
	p.Metadata(t.Context(), provider.MetadataRequest{}, &res)
	if res.TypeName != "devrev" || res.Version != version {
		t.Errorf("Metadata = %+v, want type name devrev and version %s", res, version)
	}
}

func TestProviderSchema(t *testing.T) {
	p := New("test")()
	var res provider.SchemaResponse
	p.Schema(t.Context(), provider.SchemaRequest{}, &res)
	if len(res.Diagnostics) != 0 {
		t.Fatalf("Schema returned unexpected diagnostics: %v", res.Diagnostics)
	}

	for _, name := range []string{"host", "token"} {
		attribute, ok := res.Schema.Attributes[name].(schema.StringAttribute)
		if !ok {
			t.Errorf("Schema attribute %q = %T, want schema.StringAttribute", name, res.Schema.Attributes[name])
			continue
		}
		if !attribute.Optional || attribute.Required || attribute.Sensitive != (name == "token") {
			t.Errorf("Schema attribute %q = %+v, want optional input with sensitive=%t", name, attribute, name == "token")
		}
	}
}

func TestProviderConfigure(t *testing.T) {
	const version = "v1.2.3"
	const envHost = "https://env.devrev.ai"
	const envToken = "env-token"
	const configHost = "https://config.devrev.ai"
	const configToken = "config-token"
	const defaultHost = "https://api.devrev.ai"

	p := New(version)()
	var schemaRes provider.SchemaResponse
	p.Schema(t.Context(), provider.SchemaRequest{}, &schemaRes)
	if schemaRes.Diagnostics.HasError() {
		t.Fatalf("Schema returned errors: %v", schemaRes.Diagnostics)
	}

	tests := []struct {
		name       string
		host       types.String
		token      types.String
		envHost    string
		envToken   string
		wantHost   string
		wantToken  string
		wantErrors map[string]string
	}{
		{
			name:      "explicit_configuration_overrides_environment",
			host:      types.StringValue(configHost),
			token:     types.StringValue(configToken),
			envHost:   envHost,
			envToken:  envToken,
			wantHost:  configHost,
			wantToken: configToken,
		},
		{
			name:      "environment_fallback",
			envHost:   envHost,
			envToken:  envToken,
			wantHost:  envHost,
			wantToken: envToken,
		},
		{
			name:      "default_host",
			token:     types.StringValue(configToken),
			wantHost:  defaultHost,
			wantToken: configToken,
		},
		{
			name: "missing_token",
			wantErrors: map[string]string{
				"token": "Missing DevRev Token",
			},
		},
		{
			name:     "explicit_empty_token_overrides_environment",
			token:    types.StringValue(""),
			envToken: envToken,
			wantErrors: map[string]string{
				"token": "Missing DevRev Token",
			},
		},
		{
			name:     "unknown_values",
			host:     types.StringUnknown(),
			token:    types.StringUnknown(),
			envHost:  envHost,
			envToken: envToken,
			wantErrors: map[string]string{
				"host":  "Unknown DevRev Host",
				"token": "Unknown DevRev Token",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			t.Setenv("DEVREV_HOST", tt.envHost)
			t.Setenv("DEVREV_TOKEN", tt.envToken)

			config := tfsdk.State{Schema: schemaRes.Schema}
			values := struct {
				Host  types.String `tfsdk:"host"`
				Token types.String `tfsdk:"token"`
			}{
				Host:  tt.host,
				Token: tt.token,
			}
			if diags := config.Set(ctx, values); diags.HasError() {
				t.Fatalf("Set test configuration: %v", diags)
			}

			var res provider.ConfigureResponse
			p.Configure(ctx, provider.ConfigureRequest{Config: tfsdk.Config{
				Schema: config.Schema,
				Raw:    config.Raw,
			}}, &res)
			if len(res.Diagnostics) != len(tt.wantErrors) {
				t.Fatalf("Configure diagnostics = %v, want errors %v", res.Diagnostics, tt.wantErrors)
			}
			for name, summary := range tt.wantErrors {
				if !slices.ContainsFunc(res.Diagnostics, func(d diag.Diagnostic) bool {
					attribute, ok := d.(diag.DiagnosticWithPath)
					return ok && attribute.Path().Equal(path.Root(name)) && d.Severity() == diag.SeverityError && d.Summary() == summary
				}) {
					t.Errorf("Configure diagnostics = %v, want %q error at %q", res.Diagnostics, summary, name)
				}
			}
			if len(tt.wantErrors) > 0 {
				if res.ResourceData != nil || res.DataSourceData != nil {
					t.Error("Configure returned provider data after a configuration error")
				}
				return
			}

			client, ok := res.ResourceData.(*common.HTTPClient)
			if !ok || client == nil {
				t.Fatalf("Configure resource data = %T, want a non-nil *common.HTTPClient", res.ResourceData)
			}
			if res.DataSourceData != client {
				t.Error("Configure should share the client between resources and data sources")
			}
			if !reflect.DeepEqual(client, common.NewHTTPClient(tt.wantHost, tt.wantToken, version)) {
				t.Error("Configure client differs from a client built with the expected host, token, and version")
			}
		})
	}
}
