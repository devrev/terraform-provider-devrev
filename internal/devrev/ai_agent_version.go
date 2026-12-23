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

type aiAgentVersionModel struct {
	AiAgentID *string `tfsdk:"ai_agent_id" json:"ai_agent_id,omitzero"`
	ID        *string `tfsdk:"id" json:"id,omitzero"`
}

var aiAgentVersionSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"ai_agent_id": schema.StringAttribute{
			Description: "The associated AI agent's ID.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
			Required: true,
		},
		"id": schema.StringAttribute{
			Computed:    true,
			Description: "The AI agent version's globally unique object ID.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
	},
}

func NewAIAgentVersionResource() resource.Resource {
	return common.NewResource(
		"ai_agent_version",
		func() any { return new(aiAgentVersionModel) },
		aiAgentVersionSchema)
}

func NewAIAgentVersionDataSource() datasource.DataSource {
	return common.NewDataSource(
		"ai_agent_version",
		func() any { return new(aiAgentVersionModel) },
		common.ResourceToDataSourceSchema(aiAgentVersionSchema, "id"))
}
