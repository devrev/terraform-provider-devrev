/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package common

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

type DataSource struct {
	// The object type of the data source (snake case).
	objectType string

	// The schema for the data source.
	schema schema.Schema

	// Constructs and returns a new model.
	newModel func() any

	// The client to use.
	client Client
}

var _ datasource.DataSource = (*DataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*DataSource)(nil)

func NewDataSource(objectType string, newModel func() any, schema schema.Schema) *DataSource {
	return &DataSource{
		objectType: objectType,
		newModel:   newModel,
		schema:     schema,
	}
}

func (ds *DataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, res *datasource.MetadataResponse) {
	res.TypeName = req.ProviderTypeName + "_" + ds.objectType
}

func (ds *DataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, res *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(Client)
	if !ok {
		res.Diagnostics.AddError(
			"Unexpected Provider Configuration",
			"Unexpected provider client type. Please report this issue to DevRev.")
		return
	}

	ds.client = client
}

func (ds *DataSource) Schema(ctx context.Context, req datasource.SchemaRequest, res *datasource.SchemaResponse) {
	res.Schema = ds.schema
}

func (ds *DataSource) Read(ctx context.Context, req datasource.ReadRequest, res *datasource.ReadResponse) {
	var config types.Object
	if !appendOK(&res.Diagnostics, req.Config.Get(ctx, &config)) {
		return
	}

	identity := ds.newModel()
	if !appendOK(&res.Diagnostics, ToModel(ctx, config, identity)) {
		return
	}

	result := ds.newModel()
	found, diags := ds.client.Get(ctx, ds.objectType, identity, result)
	if !appendOK(&res.Diagnostics, diags) {
		return
	}
	if !found {
		res.Diagnostics.AddError("Object Not Found", "The object wasn't found.")
		return
	}

	modelType := ds.schema.Type().(basetypes.ObjectType).AttributeTypes()
	state, diags := FromModel(ctx, modelType, result)
	if !appendOK(&res.Diagnostics, diags) {
		return
	}

	if !appendOK(&res.Diagnostics, res.State.Set(ctx, state)) {
		return
	}
}
