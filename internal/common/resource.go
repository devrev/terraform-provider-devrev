/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package common

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

type Resource struct {
	// The object type of the resource (snake case).
	objectType string

	// The schema for the resource.
	schema schema.Schema

	// Constructs and returns a new model.
	newModel func() any

	// The client to use.
	client Client
}

var _ resource.Resource = (*Resource)(nil)
var _ resource.ResourceWithConfigure = (*Resource)(nil)
var _ resource.ResourceWithImportState = (*Resource)(nil)

func NewResource(objectType string, newModel func() any, schema schema.Schema) *Resource {
	return &Resource{
		objectType: objectType,
		newModel:   newModel,
		schema:     schema,
	}
}

func (r *Resource) Metadata(ctx context.Context, req resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = req.ProviderTypeName + "_" + r.objectType
}

func (r *Resource) Configure(ctx context.Context, req resource.ConfigureRequest, res *resource.ConfigureResponse) {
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

	r.client = client
}

func (r *Resource) Schema(ctx context.Context, req resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = r.schema
}

func (r *Resource) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan types.Object
	if !appendOK(&res.Diagnostics, req.Plan.Get(ctx, &plan)) {
		return
	}

	planM := r.newModel()
	if !appendOK(&res.Diagnostics, ToModel(ctx, plan, planM)) {
		return
	}

	result := r.newModel()
	if !appendOK(&res.Diagnostics, r.client.Create(ctx, r.objectType, planM, result)) {
		return
	}

	modelType := r.schema.Type().(basetypes.ObjectType).AttributeTypes()
	state, diags := FromModel(ctx, modelType, result)
	if !appendOK(&res.Diagnostics, diags) {
		return
	}

	if !appendOK(&res.Diagnostics, res.State.Set(ctx, state)) {
		return
	}
}

func (r *Resource) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var state types.Object
	if !appendOK(&res.Diagnostics, req.State.Get(ctx, &state)) {
		return
	}

	identity := r.newModel()
	if !appendOK(&res.Diagnostics, ToModel(ctx, state, identity)) {
		return
	}

	result := r.newModel()
	found, diags := r.client.Get(ctx, r.objectType, identity, result)
	if !appendOK(&res.Diagnostics, diags) {
		return
	}
	if !found {
		res.State.RemoveResource(ctx)
		return
	}

	modelType := r.schema.Type().(basetypes.ObjectType).AttributeTypes()
	state, diags = FromModel(ctx, modelType, result)
	if !appendOK(&res.Diagnostics, diags) {
		return
	}

	if !appendOK(&res.Diagnostics, res.State.Set(ctx, state)) {
		return
	}
}

func (r *Resource) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var state types.Object
	if !appendOK(&res.Diagnostics, req.State.Get(ctx, &state)) {
		return
	}

	stateM := r.newModel()
	if !appendOK(&res.Diagnostics, ToModel(ctx, state, stateM)) {
		return
	}

	var plan types.Object
	if !appendOK(&res.Diagnostics, req.Plan.Get(ctx, &plan)) {
		return
	}

	planM := r.newModel()
	if !appendOK(&res.Diagnostics, ToModel(ctx, plan, planM)) {
		return
	}

	result := r.newModel()
	if !appendOK(&res.Diagnostics, r.client.Update(ctx, r.objectType, stateM, planM, result)) {
		return
	}

	modelType := r.schema.Type().(basetypes.ObjectType).AttributeTypes()
	state, diags := FromModel(ctx, modelType, result)
	if !appendOK(&res.Diagnostics, diags) {
		return
	}

	if !appendOK(&res.Diagnostics, res.State.Set(ctx, state)) {
		return
	}
}

func (r *Resource) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state types.Object
	if !appendOK(&res.Diagnostics, req.State.Get(ctx, &state)) {
		return
	}

	stateM := r.newModel()
	if !appendOK(&res.Diagnostics, ToModel(ctx, state, stateM)) {
		return
	}

	if !appendOK(&res.Diagnostics, r.client.Delete(ctx, r.objectType, stateM)) {
		return
	}

	res.State.RemoveResource(ctx)
}

func (r *Resource) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, res)
}
