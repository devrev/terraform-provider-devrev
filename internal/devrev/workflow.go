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

	"github.com/devrev/terraform-provider-devrev/internal/common"
)

type workflowModel struct {
	ID *string `tfsdk:"id" json:"id,omitzero"`
}

var workflowSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Computed:    true,
			CustomType:  common.DONType{},
			Description: "The workflow's globally unique ID.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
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
