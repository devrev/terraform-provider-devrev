/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package devrev

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/devrev/terraform-provider-devrev/internal/common"
)

type workflowModel struct {
	Description       *string             `tfsdk:"description" json:"description,omitzero"`
	ID                *string             `tfsdk:"id" json:"id,omitzero"`
	Labels            []string            `tfsdk:"labels" json:"labels,omitzero"`
	ServiceAccountID  *string             `tfsdk:"service_account_id" json:"service_account_id,omitzero"`
	SpaceID           *string             `tfsdk:"space_id" json:"space_id,omitzero"`
	Tags              []tagWithValueModel `tfsdk:"tags" json:"tags,omitzero"`
	Title             *string             `tfsdk:"title" json:"title,omitzero"`
	Tier              *int32              `tfsdk:"tier" json:"tier,omitzero"`
	WorkflowVersionID *string             `tfsdk:"workflow_version_id" json:"workflow_version_id,omitzero"`
}

var workflowSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"description": schema.StringAttribute{
			Description: "Description of the workflow.",
			Optional:    true,
		},
		"id": schema.StringAttribute{
			Computed:    true,
			CustomType:  common.DONType{},
			Description: "The workflow's globally unique ID.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"labels": schema.ListAttribute{
			Description: "List of filterable labels to be associated with each workflow to define the usecases where these might be relevant. These are meant to be open-ended for now and the service will handle the migration and validation for allowed values.",
			ElementType: types.StringType,
			Optional:    true,
		},
		"service_account_id": schema.StringAttribute{
			CustomType:  common.DONType{},
			Description: "The service account associated with the workflow.",
			Optional:    true,
		},
		"space_id": schema.StringAttribute{
			CustomType:  common.DONType{},
			Description: "The space associated with the workflow.",
			Optional:    true,
		},
		"tags": schema.ListNestedAttribute{
			Description: "The tags associated with the workflow.",
			Optional:    true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: tagWithValueSchema.Attributes,
			},
		},
		"tier": schema.Int32Attribute{
			Computed:    true,
			Description: "Tier of the workflow indicating its importance level. Tier 1 represents the most important user-facing workflows, tier 2 represents moderately important workflows, and tier 3 represents less critical workflows.",
			Optional:    true,
			Validators: []validator.Int32{
				int32validator.Between(1, 3),
			},
		},
		"title": schema.StringAttribute{
			Description: "Title of the workflow.",
			Required:    true,
		},
		"workflow_version_id": schema.StringAttribute{
			CustomType:  common.DONType{},
			Description: "ID of the workflow version associated to the workflow.",
			Computed:    true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
	},
	Description: "The definition of a workflow.",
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
