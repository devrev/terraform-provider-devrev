/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package devrev

import (
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"

	"github.com/devrev/terraform-provider-devrev/internal/common"
)

type workflowNextStepInfoModel struct {
	NextPortName         *string `tfsdk:"next_port_name" json:"next_port_name,omitzero"`
	NextStepReferenceKey *string `tfsdk:"next_step_reference_key" json:"next_step_reference_key,omitzero"`
	PortName             *string `tfsdk:"port_name" json:"port_name,omitzero"`
}

type workflowStepInputValueModel struct {
	Fields   []workflowStepInputValueSpecModel `tfsdk:"fields" json:"fields,omitzero"`
	PortName *string                           `tfsdk:"port_name" json:"port_name,omitzero"`
}

type workflowStepInputValueDefinitionModel struct {
	Type  *string `tfsdk:"type" json:"type,omitzero"`
	Value *string `tfsdk:"value" json:"value,omitzero"`
}

type workflowStepInputValueSpecModel struct {
	Name  *string                                `tfsdk:"name" json:"name,omitzero"`
	Value *workflowStepInputValueDefinitionModel `tfsdk:"value" json:"value,omitzero"`
}

type workflowStepOperationInfoModel struct {
	Namespace *string `tfsdk:"namespace" json:"namespace,omitzero"`
	Slug      *string `tfsdk:"slug" json:"slug,omitzero"`
}

type workflowStepSystemOptionsModel struct {
	ExecuteAsUser    *workflowStepInputValueDefinitionModel `tfsdk:"execute_as_user" json:"execute_as_user,omitzero"`
	ExecutionTimeout *int32                                 `tfsdk:"execution_timeout" json:"execution_timeout,omitzero"`
}

type workflowStepModel struct {
	AssertionConfig       *assertionConfigModel             `tfsdk:"assertion_config" json:"assertion_config,omitzero"`
	BlockStepReferenceKey *string                           `tfsdk:"block_step_reference_key" json:"block_step_reference_key,omitzero"`
	Description           *string                           `tfsdk:"description" json:"description,omitzero"`
	InputPorts            []operationPortIOSchemaModel      `tfsdk:"input_ports" json:"input_ports,omitzero"`
	InputValues           []workflowStepInputValueModel     `tfsdk:"input_values" json:"input_values,omitzero"`
	Keyrings              []snapInNameReferenceMappingModel `tfsdk:"keyrings" json:"keyrings,omitzero"`
	Name                  *string                           `tfsdk:"name" json:"name,omitzero"`
	NextSteps             []workflowNextStepInfoModel       `tfsdk:"next_steps" json:"next_steps,omitzero"`
	Operation             *workflowStepOperationInfoModel   `tfsdk:"operation" json:"operation,omitzero"`
	OutputPorts           []operationPortIOSchemaModel      `tfsdk:"output_ports" json:"output_ports,omitzero"`
	ReferenceKey          *string                           `tfsdk:"reference_key" json:"reference_key,omitzero"`
	Scopes                *accessScopesModel                `tfsdk:"scopes" json:"scopes,omitzero"`
	SystemOptions         *workflowStepSystemOptionsModel   `tfsdk:"system_options" json:"system_options,omitzero"`
	UIMetadata            *workflowStepUIMetadataModel      `tfsdk:"ui_metadata" json:"ui_metadata,omitzero"`
}

type workflowStepUIMetadataModel struct {
	Position *workflowStepUIMetadataPositionModel `tfsdk:"position" json:"position,omitzero"`
}

type workflowStepUIMetadataPositionModel struct {
	X *float64 `tfsdk:"x" json:"x,omitzero"`
	Y *float64 `tfsdk:"y" json:"y,omitzero"`
}

type workflowVersionModel struct {
	ID         *string             `tfsdk:"id" json:"id,omitzero"`
	Steps      []workflowStepModel `tfsdk:"steps" json:"steps,omitzero"`
	WorkflowID *string             `tfsdk:"workflow_id" json:"workflow_id,omitzero"`
}

var (
	workflowNextStepInfoSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"next_port_name": schema.StringAttribute{
				Description: "Name of the input port on the next step to connect to.",
				Required:    true,
			},
			"next_step_reference_key": schema.StringAttribute{
				Description: "Reference key of the next step to connect to.",
				Required:    true,
			},
			"port_name": schema.StringAttribute{
				Description: "Name of the output port on this step to connect from.",
				Required:    true,
			},
		},
		Description: "Configuration for connecting a workflow step to a subsequent step.",
	}

	workflowStepInputValueSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"fields": schema.ListNestedAttribute{
				Description: "Specifications for the input values, including methods of provisioning and computation.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: workflowStepInputValueSpecSchema.Attributes,
				},
				Optional: true,
			},
			"port_name": schema.StringAttribute{
				Description: "The name of the input port.",
				Optional:    true,
			},
		},
		Description: "Represents an input value for the step, which can be a fixed value or a dynamic expression evaluated at runtime.",
	}

	workflowStepInputValueDefinitionSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"type": schema.StringAttribute{
				Description: "Identifies the nature of the input value, distinguishing between a literal constant and a dynamic expression.",
				Optional:    true,
				Validators:  []validator.String{stringvalidator.OneOf("composite_value", "composite_value_list", "expression", "jsonata_expression", "list_value", "literal", "text_template", "text_template_list")},
			},
			"value": schema.StringAttribute{
				CustomType:  jsontypes.NormalizedType{},
				Description: "The actual fixed value or expression defining the input.",
				Optional:    true,
			},
		},
		Description: "Provides the specifics of an input value, detailing whether it is a literal constant or a dynamic expression and its corresponding content.",
	}

	workflowStepInputValueSpecSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Description: "An identifier for the input value.",
				Optional:    true,
			},
			"value": schema.SingleNestedAttribute{
				Attributes:  workflowStepInputValueDefinitionSchema.Attributes,
				Description: "The details of the input value, including its type and content.",
				Optional:    true,
			},
		},
		Description: "Specifies how an input value is sourced, whether through a direct fixed value or a computed expression based on other step outputs.",
	}

	workflowStepOperationInfoSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"namespace": schema.StringAttribute{
				Description: "Namespace the operation belongs to.",
				Required:    true,
			},
			"slug": schema.StringAttribute{
				Description: "Unique identifier for the operation within its namespace.",
				Required:    true,
			},
		},
		Description: "Identifies an operation to be executed by a workflow step.",
	}

	workflowStepSystemOptionsSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"execute_as_user": schema.SingleNestedAttribute{
				Attributes:  workflowStepInputValueDefinitionSchema.Attributes,
				Description: "The ID of the user to execute the step as.",
				Optional:    true,
			},
			"execution_timeout": schema.Int32Attribute{
				Description: "The maximum time in seconds that the workflow step can run.",
				Optional:    true,
			},
		},
		Description: "System options for the workflow-step. These options are understood by the workflow engine and are used to configure the step's behavior.",
	}

	workflowStepSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"assertion_config": schema.SingleNestedAttribute{
				Attributes:  assertionConfigSchema.Attributes,
				Description: "Assertion configuration for this step, including conditions and the action handler invoked on violation.",
				Optional:    true,
			},
			"block_step_reference_key": schema.StringAttribute{
				Description: "Reference key of the block step this step belongs to, if any.",
				Optional:    true,
			},
			"description": schema.StringAttribute{
				Description: "Description of what this workflow step does.",
				Required:    true,
			},
			"input_ports": schema.ListNestedAttribute{
				Description: "Schema definitions for this step's input ports.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: operationPortIOSchemaSchema.Attributes,
				},
				Optional: true,
			},
			"input_values": schema.ListNestedAttribute{
				Description: "Default input values for this step's input ports.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: workflowStepInputValueSchema.Attributes,
				},
				Optional: true,
			},
			"keyrings": schema.ListNestedAttribute{
				Description: "Keyring references bound to this step (e.g. slack_connection). Emitted so that templatized workflows can be re-bound to the target org's connection at install time.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: snapInNameReferenceMappingSchema.Attributes,
				},
				Optional: true,
			},
			"name": schema.StringAttribute{
				Description: "Name of the workflow step.",
				Required:    true,
			},
			"next_steps": schema.ListNestedAttribute{
				Description: "Configuration for which steps can follow this step.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: workflowNextStepInfoSchema.Attributes,
				},
				Optional: true,
			},
			"operation": schema.SingleNestedAttribute{
				Attributes:  workflowStepOperationInfoSchema.Attributes,
				Description: "The operation this step will execute.",
				Required:    true,
			},
			"output_ports": schema.ListNestedAttribute{
				Description: "Schema definitions for this step's output ports.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: operationPortIOSchemaSchema.Attributes,
				},
				Optional: true,
			},
			"reference_key": schema.StringAttribute{
				Description: "Unique reference key for this step within the workflow template.",
				Required:    true,
			},
			"scopes": schema.SingleNestedAttribute{
				Attributes:  accessScopesSchema.Attributes,
				Description: "Scopes required by this step.",
				Optional:    true,
			},
			"system_options": schema.SingleNestedAttribute{
				Attributes:  workflowStepSystemOptionsSchema.Attributes,
				Description: "System options for this step.",
				Optional:    true,
			},
			"ui_metadata": schema.SingleNestedAttribute{
				Attributes:  workflowStepUIMetadataSchema.Attributes,
				Description: "Metadata for rendering this step in the UI.",
				Optional:    true,
			},
		},
		Description: "Template definition for a single step within a workflow template.",
	}

	workflowStepUIMetadataSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"position": schema.SingleNestedAttribute{
				Attributes:  workflowStepUIMetadataPositionSchema.Attributes,
				Description: "Position of the workflow-step in the UI.",
				Optional:    true,
			},
		},
		Description: "Metadata of the workflow-step used by the UI.",
	}

	workflowStepUIMetadataPositionSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"x": schema.Float64Attribute{
				Description: "React-flow viewport X-coordinate of the top-left vertex of workflow-step.",
				Optional:    true,
			},
			"y": schema.Float64Attribute{
				Description: "React-flow viewport Y-coordinate of the top-left vertex of workflow-step.",
				Optional:    true,
			},
		},
		Description: "Position of the workflow-step in the UI.",
	}

	workflowVersionSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				CustomType:  common.DONType{},
				Description: "The workflow's version's globally unique ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"steps": schema.ListNestedAttribute{
				Description: "The steps that make up this workflow template.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: workflowStepSchema.Attributes,
				},
				Optional: true,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
			},
			"workflow_id": schema.StringAttribute{
				Required:    true,
				CustomType:  common.DONType{},
				Description: "The parent workflow for the workflow version.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
		Description: "The definition of a workflow version.",
	}
)

func NewWorkflowVersionResource() resource.Resource {
	return common.NewResource(
		"workflow_version",
		func() any { return new(workflowVersionModel) },
		workflowVersionSchema)
}

func NewWorkflowVersionDataSource() datasource.DataSource {
	return common.NewDataSource(
		"workflow_version",
		func() any { return new(workflowVersionModel) },
		common.ResourceToDataSourceSchema(workflowVersionSchema, "id"))
}
