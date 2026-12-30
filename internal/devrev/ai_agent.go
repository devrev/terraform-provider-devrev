/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package devrev

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"

	"github.com/devrev/terraform-provider-devrev/internal/common"
)

type aiAgentModel struct {
	ID   *string `tfsdk:"id" json:"id,omitzero"`
	Type *string `tfsdk:"type" json:"type,omitzero"`
}

var aiAgentSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Computed:    true,
			CustomType:  common.DONType{},
			Description: "The AI agent's globally unique ID.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"type": schema.StringAttribute{
			Computed:    true,
			Description: "The kind of AI agent. Defaults to 'default' when omitted.",
			Optional:    true,
			Validators: []validator.String{
				stringvalidator.OneOf("default", "operator"),
			},
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
	},
	Description: "The definition of an AI agent.",
}

func NewAIAgentResource() resource.Resource {
	return common.NewResource(
		"ai_agent",
		func() any { return new(aiAgentModel) },
		aiAgentSchema)
}

func NewAIAgentDataSource() datasource.DataSource {
	return common.NewDataSource(
		"ai_agent",
		func() any { return new(aiAgentModel) },
		common.ResourceToDataSourceSchema(aiAgentSchema, "id"))
}
