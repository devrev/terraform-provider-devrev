/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/devrev/terraform-provider-devrev/internal/common"
	"github.com/devrev/terraform-provider-devrev/internal/devrev"
)

var _ provider.Provider = (*Provider)(nil)

type Provider struct {
	// The provider's version.
	version string
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &Provider{
			version: version,
		}
	}
}

func (p *Provider) Metadata(ctx context.Context, req provider.MetadataRequest, res *provider.MetadataResponse) {
	res.TypeName = "devrev"
	res.Version = p.version
}

func (p *Provider) Schema(ctx context.Context, req provider.SchemaRequest, res *provider.SchemaResponse) {
	res.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"host": schema.StringAttribute{
				Description: "The target host. Defaults to 'https://api.devrev.ai'.",
				Optional:    true,
			},
			"token": schema.StringAttribute{
				Description: "The authorization token to use.",
				Optional:    true,
				Sensitive:   true,
			},
		},
	}
}

func (p *Provider) Configure(ctx context.Context, req provider.ConfigureRequest, res *provider.ConfigureResponse) {
	// Read the configuration.
	var config struct {
		Host  types.String `tfsdk:"host"`
		Token types.String `tfsdk:"token"`
	}
	res.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if res.Diagnostics.HasError() {
		return
	}

	// Ensure no unknown configuration values are provided.
	if config.Host.IsUnknown() {
		res.Diagnostics.AddAttributeError(
			path.Root("host"),
			"Unknown DevRev Host",
			"Cannot instantiate the provider's API client because the host is unknown.")
	}
	if config.Token.IsUnknown() {
		res.Diagnostics.AddAttributeError(
			path.Root("token"),
			"Unknown DevRev Token",
			"Cannot instantiate the provider's API client because the token is unknown.")
	}
	if res.Diagnostics.HasError() {
		return
	}

	// Resolve the configuration values.
	host := os.Getenv("DEVREV_HOST")
	if !config.Host.IsNull() {
		host = config.Host.ValueString()
	}
	if host == "" {
		host = "https://api.devrev.ai"
	}
	token := os.Getenv("DEVREV_TOKEN")
	if !config.Token.IsNull() {
		token = config.Token.ValueString()
	}
	if token == "" {
		res.Diagnostics.AddAttributeError(
			path.Root("token"),
			"Missing DevRev Token",
			"Cannot instantiate the provider's API client because the token is missing.")
	}
	if res.Diagnostics.HasError() {
		return
	}

	// Construct the client.
	client := common.NewHTTPClient(host, token, p.version)
	res.DataSourceData = client
	res.ResourceData = client
}

func (p *Provider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		devrev.NewAIAgentResource,
		devrev.NewAIAgentVersionResource,
		devrev.NewWorkflowResource,
		devrev.NewWorkflowVersionResource,
	}
}

func (p *Provider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		devrev.NewAIAgentDataSource,
		devrev.NewAIAgentVersionDataSource,
		devrev.NewWorkflowDataSource,
		devrev.NewWorkflowVersionDataSource,
	}
}
