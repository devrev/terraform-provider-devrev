/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package devrev

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/devrev/terraform-provider-devrev/internal/common"
)

type aiAgentModel struct {
	AccessLevel       *string                        `tfsdk:"access_level" json:"access_level,omitzero"`
	AgentType         *string                        `tfsdk:"agent_type" json:"agent_type,omitzero"`
	AIAgentConfigID   *string                        `tfsdk:"ai_agent_config_id" json:"ai_agent_config_id,omitzero"`
	DefaultVersionID  *string                        `tfsdk:"default_version_id" json:"default_version_id,omitzero"`
	DeploymentDetails *aiAgentDeploymentDetailsModel `tfsdk:"deployment_details" json:"deployment_details,omitzero"`
	DisplayID         *string                        `tfsdk:"display_id" json:"display_id,omitzero"`
	EvalConfig        *aiAgentEvalConfigModel        `tfsdk:"eval_config" json:"eval_config,omitzero"`
	Goal              *string                        `tfsdk:"goal" json:"goal,omitzero"`
	Guardrails        []aiAgentGuardrailModel        `tfsdk:"guardrails" json:"guardrails,omitempty"`
	Guidance          *string                        `tfsdk:"guidance" json:"guidance,omitzero"`
	ID                *string                        `tfsdk:"id" json:"id,omitzero"`
	Knowledge         *aiAgentKnowledgeModel         `tfsdk:"knowledge" json:"knowledge,omitzero"`
	MCPConfigs        *string                        `tfsdk:"mcp_configs" json:"mcp_configs,omitzero"`
	MemoryConfig      *aiAgentMemoryConfigModel      `tfsdk:"memory_config" json:"memory_config,omitzero"`
	Name              *string                        `tfsdk:"name" json:"name,omitzero"`
	ResponseOptions   *aiAgentResponseOptionsModel   `tfsdk:"response_options" json:"response_options,omitzero"`
	SecretBindings    *string                        `tfsdk:"secret_bindings" json:"secret_bindings,omitzero"`
	ServiceAccountID  *string                        `tfsdk:"service_account_id" json:"service_account_id,omitzero"`
	SharedWith        []sharedWithMembershipModel    `tfsdk:"shared_with" json:"shared_with,omitempty"`
	Skills            *string                        `tfsdk:"skills" json:"skills,omitzero"`
	Slug              *string                        `tfsdk:"slug" json:"slug,omitzero"`
	SpaceID           *string                        `tfsdk:"space_id" json:"space_id,omitzero"`
	Visibility        *schemaEnumValueModel          `tfsdk:"visibility" json:"visibility,omitzero"`
}

type aiAgentDeploymentDetailsModel struct {
	WorkflowID *string `tfsdk:"workflow_id" json:"workflow_id,omitzero"`
}

type aiAgentEvalConfigModel struct {
	Enabled   *bool                          `tfsdk:"enabled" json:"enabled,omitzero"`
	Scorers   []aiAgentEvalScorerConfigModel `tfsdk:"scorers" json:"scorers,omitempty"`
	UseTraces *bool                          `tfsdk:"use_traces" json:"use_traces,omitzero"`
}

type aiAgentEvalScorerConfigModel struct {
	ScorerID *string `tfsdk:"scorer_id" json:"scorer_id,omitzero"`
}

type aiAgentGuardrailModel struct {
	AppliesTo      []string                            `tfsdk:"applies_to" json:"applies_to,omitempty"`
	DefaultMessage *string                             `tfsdk:"default_message" json:"default_message,omitzero"`
	Enabled        *bool                               `tfsdk:"enabled" json:"enabled,omitzero"`
	TopicBoundary  *aiAgentTopicBoundaryGuardrailModel `tfsdk:"topic_boundary" json:"topic_boundary,omitzero"`
	Type           *string                             `tfsdk:"type" json:"type,omitzero"`
}

type aiAgentTopicBoundaryGuardrailModel struct {
	Description *string `tfsdk:"description" json:"description,omitzero"`
	TopicName   *string `tfsdk:"topic_name" json:"topic_name,omitzero"`
}

type aiAgentKnowledgeModel struct {
	IncludeAllObjects *bool                                   `tfsdk:"include_all_objects" json:"include_all_objects,omitzero"`
	Objects           []aiAgentKnowledgeObjectDescriptorModel `tfsdk:"objects" json:"objects,omitempty"`
	Sources           *string                                 `tfsdk:"sources" json:"sources,omitzero"`
}

type aiAgentKnowledgeObjectDescriptorModel struct {
	Caveats            []caveatModel `tfsdk:"caveats" json:"caveats,omitempty"`
	CustomObjectTarget *string       `tfsdk:"custom_object_target" json:"custom_object_target,omitzero"`
	Enabled            *bool         `tfsdk:"enabled" json:"enabled,omitzero"`
	IncludeAllSubtypes *bool         `tfsdk:"include_all_subtypes" json:"include_all_subtypes,omitzero"`
	ObjectType         *string       `tfsdk:"object_type" json:"object_type,omitzero"`
	TargetSubtype      *string       `tfsdk:"target_subtype" json:"target_subtype,omitzero"`
}

type aiAgentMemoryConfigModel struct {
	MemoryStoreEnabled *bool `tfsdk:"memory_store_enabled" json:"memory_store_enabled,omitzero"`
	RecallChatsEnabled *bool `tfsdk:"recall_chats_enabled" json:"recall_chats_enabled,omitzero"`
}

type aiAgentResponseOptionsModel struct {
	Citations *string `tfsdk:"citations" json:"citations,omitzero"`
	Streaming *string `tfsdk:"streaming" json:"streaming,omitzero"`
}

var (
	aiAgentDeploymentDetailsSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"workflow_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the talk to agent workflow which triggers the agent.",
			},
		},
		Description: "Details about the agent deployment. For internal agents, it will have the workflow ID of the talk to agent workflow which triggers the agent.",
	}

	aiAgentEvalConfigSchema = schema.Schema{
		Description: "Configuration for agent evaluation settings.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether evaluations are enabled for this agent.",
			},
			"scorers": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Scorers configured for evaluating this agent.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: aiAgentEvalScorerConfigSchema.Attributes,
				},
			},
			"use_traces": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether evaluations for this agent use MELTS traces.",
			},
		},
	}

	aiAgentEvalScorerConfigSchema = schema.Schema{
		Description: "Per-agent configuration for an attached scorer.",
		Attributes: map[string]schema.Attribute{
			"scorer_id": schema.StringAttribute{
				Optional:    true,
				Description: "ID of the eval scorer to use for evaluation.",
			},
		},
	}

	aiAgentTopicBoundaryGuardrailSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "The description of the topic boundary defining what is allowed for the agent within this topic.",
			},
			"topic_name": schema.StringAttribute{
				Optional:    true,
				Description: "The name of the topic.",
			},
		},
		Description: "Configurable parameters for a topic boundary guardrail.",
	}

	aiAgentGuardrailSchema = schema.Schema{
		Description: "A guardrail for the agent.",
		Attributes: map[string]schema.Attribute{
			"applies_to": schema.ListAttribute{
				Required:    true,
				Description: "Whether the guardrail applies to input or output or both.",
				ElementType: types.StringType,
				Validators:  []validator.List{listvalidator.ValueStringsAre(stringvalidator.OneOf("input", "output"))},
			},
			"default_message": schema.StringAttribute{
				Optional:    true,
				Description: "The default message when the guardrail fails.",
			},
			"enabled": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether the guardrail is enabled.",
			},
			"topic_boundary": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Configuration for topic boundary guardrail. Only valid when type is 'topic_boundary'.",
				Attributes:  aiAgentTopicBoundaryGuardrailSchema.Attributes,
			},
			"type": schema.StringAttribute{
				Required:    true,
				Description: "The type of guardrail.",
				Validators:  []validator.String{stringvalidator.OneOf("topic_boundary")},
			},
		},
	}

	aiAgentMemoryConfigSchema = schema.Schema{
		Description: "Configuration for agent memory and recall capabilities.",
		Attributes: map[string]schema.Attribute{
			"memory_store_enabled": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether persistent memory is enabled for this agent.",
			},
			"recall_chats_enabled": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether the recall chats skill is enabled for this agent.",
			},
		},
	}

	aiAgentKnowledgeObjectDescriptorSchema = schema.Schema{
		Description: "Knowledge object in the devrev SOR with optional MFZ caveats for scoping.",
		Attributes: map[string]schema.Attribute{
			"caveats": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Additional MFZ caveats for this target. Aligns with Role.caveats.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: caveatSchema.Attributes,
				},
			},
			"custom_object_target": schema.StringAttribute{
				Optional:    true,
				Description: "Leaf type of the custom object target. Aligns with Role.custom_object_target.",
			},
			"enabled": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether this knowledge object descriptor is enabled.",
			},
			"include_all_subtypes": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to include all subtypes in role target along with the leaf type. Aligns with Role.include_all_subtypes.",
			},
			"object_type": schema.StringAttribute{
				Optional:    true,
				Description: "The base object type in the devrev SOR (e.g. ticket, article, custom_object). Uses donv2.ObjectTypeToString() values.",
			},
			"target_subtype": schema.StringAttribute{
				Optional:    true,
				Description: "Optional subtype within the target object_type (e.g. incident for tickets). Empty means all subtypes. Aligns with Role.target_subtype.",
			},
		},
	}

	aiAgentKnowledgeSchema = schema.Schema{
		Description: "Knowledge which agent has access to.",
		Attributes: map[string]schema.Attribute{
			"include_all_objects": schema.BoolAttribute{
				Optional:    true,
				Description: "If true, the agent has access to all stock and custom objects dynamically. If false, access is restricted to the specific objects listed, or none if the list is empty.",
			},
			"objects": schema.ListNestedAttribute{
				Optional:    true,
				Description: "The knowledge objects the agent has access to.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: aiAgentKnowledgeObjectDescriptorSchema.Attributes,
				},
			},
			"sources": schema.StringAttribute{
				Optional:    true,
				Description: "The knowledge sources the agent has access to.",
			},
		},
	}

	aiAgentResponseOptionsSchema = schema.Schema{
		Description: "Options to control the mode and format of the agent response.",
		Attributes: map[string]schema.Attribute{
			"citations": schema.StringAttribute{
				Optional:    true,
				Description: "Format of citations generated by this agent.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						"disabled",
						"inline",
						"sources",
					),
				},
			},
			"streaming": schema.StringAttribute{
				Optional:    true,
				Description: "Mode of response streaming for this agent.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						"disabled",
						"final_response",
						"intermediate_thoughts",
					),
				},
			},
		},
	}

	aiAgentSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"access_level": schema.StringAttribute{
				Optional:    true,
				Description: "Default access level for the object.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						"external",
						"internal",
						"private",
						"public",
						"restricted",
					),
				},
			},
			"agent_type": schema.StringAttribute{
				Optional:    true,
				Description: "The kind of AI agent. Set at creation and cannot be changed. If unset, the agent is treated as default.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						"default",
						"operator",
					),
				},
			},
			"ai_agent_config_id": schema.StringAttribute{
				Optional:    true,
				Description: "The AI agent config associated with this AI agent.",
			},
			"default_version_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the default version of the agent.",
			},
			"deployment_details": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Details about the agent deployment.",
				Attributes:  aiAgentDeploymentDetailsSchema.Attributes,
			},
			"display_id": schema.StringAttribute{
				Optional:    true,
				Description: "Human-readable object ID unique to the Dev organization.",
			},
			"eval_config": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Configuration for agent evaluation.",
				Attributes:  aiAgentEvalConfigSchema.Attributes,
			},
			"goal": schema.StringAttribute{
				Required:    true,
				Description: "The goal the agent is trying to achieve.",
			},
			"guardrails": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Guardrails for the agent.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: aiAgentGuardrailSchema.Attributes,
				},
			},
			"guidance": schema.StringAttribute{
				Optional:    true,
				Description: "The guidance to follow to achieve the goal.",
			},
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The AI agent's globally unique object ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"knowledge": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Knowledge which agent has access to. Knowledge can consist of different sources (DevRev SoR or external systems) which agent can search through.",
				Attributes:  aiAgentKnowledgeSchema.Attributes,
			},
			"mcp_configs": schema.StringAttribute{
				Optional:    true,
				Description: "MCP servers configured on this agent and their per-server settings.",
			},
			"memory_config": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Configuration for agent memory and recall capabilities. Controls both persistent memory storage and recall_chats skill.",
				Attributes:  aiAgentMemoryConfigSchema.Attributes,
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Description: "Human-readable name of the AI agent.",
			},
			"response_options": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Options to control the mode and format of the agent response.",
				Attributes:  aiAgentResponseOptionsSchema.Attributes,
			},
			"secret_bindings": schema.StringAttribute{
				Optional:    true,
				Description: "The secrets this agent needs at runtime. Each binding names the secret, the keyring type, and whether the keyring is org-scoped or user-scoped. The keyring DON is stored on a skill config override.",
			},
			"service_account_id": schema.StringAttribute{
				Optional:    true,
				Description: "Service account associated with this AI agent.",
			},
			"shared_with": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Members that this object is shared with.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: sharedWithMembershipSchema.Attributes,
				},
			},
			"skills": schema.StringAttribute{
				Optional:    true,
				Description: "The available skills.",
			},
			"slug": schema.StringAttribute{
				Optional:    true,
				Description: "The slug of the agent.",
			},
			"space_id": schema.StringAttribute{
				Optional:    true,
				Description: "The space associated with the object.",
			},
			"visibility": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "The visibility of the object. If 'internal', the object is visible within the Dev organization. If 'external', it is visible to both the Dev organization and Rev users. If 'private', only the users with whom the object is shared with will have the access. If not set, the default visibility is 'external'.",
				Attributes:  schemaEnumValueSchema.Attributes,
			},
		},
	}
)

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
