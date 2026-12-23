/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package devrev

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/devrev/terraform-provider-devrev/internal/common"
)

type workflowModel struct {
	Description       *string  `tfsdk:"description" json:"description,omitzero"`
	ID                *string  `tfsdk:"id" json:"id,omitzero"`
	Labels            []string `tfsdk:"labels" json:"labels,omitempty"`
	SpaceID           *string  `tfsdk:"space_id" json:"space_id,omitzero"`
	Title             *string  `tfsdk:"title" json:"title,omitzero"`
	WorkflowVersionID *string  `tfsdk:"workflow_version_id" json:"workflow_version_id,omitzero"`
}

var workflowSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"description": schema.StringAttribute{
			Description: "Description of the workflow.",
			Optional:    true,
		},
		"id": schema.StringAttribute{
			Computed:    true,
			Description: "The workflow's globally unique object ID.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"labels": schema.ListAttribute{
			Description: "List of filterable labels to be associated with each workflow to define the usecases where these might be relevant. These are meant to be open-ended for now and the service will handle the migration and validation for allowed values.",
			ElementType: types.StringType,
			Optional:    true,
		},
		"space_id": schema.StringAttribute{
			Description: "The space associated with the object.",
			Optional:    true,
		},
		"title": schema.StringAttribute{
			Description: "Title of the workflow.",
			Required:    true,
		},
		"workflow_version_id": schema.StringAttribute{
			Description: "ID of the workflow version associated to the workflow.",
			Computed:    true,
		},
	},
}

func NewWorkflowResource() resource.Resource {
	return common.NewResource(
		"workflow",
		func() any { return new(workflowModel) },
		workflowSchema)
}

func NewWorkflowDataSource() datasource.DataSource {
	return common.NewDataSource(
		"workflow",
		func() any { return new(workflowModel) },
		common.ResourceToDataSourceSchema(workflowSchema, "id"))
}
