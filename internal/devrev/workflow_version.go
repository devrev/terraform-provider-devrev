/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package devrev

import (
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

type workflowVersionModel struct {
	ID         *string                    `tfsdk:"id" json:"id,omitzero"`
	Steps      []workflowVersionStepModel `tfsdk:"steps" json:"steps,omitempty"`
	WorkflowID *string                    `tfsdk:"workflow_id" json:"workflow_id,omitzero"`
}

type workflowVersionStepModel struct {
	AssertionConfig       *workflowVersionStepAssertionConfigModel `tfsdk:"assertion_config" json:"assertion_config,omitzero"`
	BlockStepReferenceKey *string                                  `tfsdk:"block_step_reference_key" json:"block_step_reference_key,omitzero"`
	Description           *string                                  `tfsdk:"description" json:"description,omitzero"`
	InputPorts            []workflowVersionStepPortModel           `tfsdk:"input_ports" json:"input_ports,omitempty"`
	InputValues           []workflowVersionStepInputValueModel     `tfsdk:"input_values" json:"input_values,omitempty"`
	Keyrings              []workflowVersionStepKeyringModel        `tfsdk:"keyrings" json:"keyrings,omitempty"`
	Name                  *string                                  `tfsdk:"name" json:"name,omitzero"`
	NextSteps             []workflowVersionStepNextStepModel       `tfsdk:"next_steps" json:"next_steps,omitempty"`
	Operation             *workflowVersionStepOperationModel       `tfsdk:"operation" json:"operation,omitzero"`
	OutputPorts           []workflowVersionStepPortModel           `tfsdk:"output_ports" json:"output_ports,omitempty"`
	ReferenceKey          *string                                  `tfsdk:"reference_key" json:"reference_key,omitzero"`
	SystemOptions         *workflowVersionStepSystemOptionsModel   `tfsdk:"system_options" json:"system_options,omitzero"`
	UIMetadata            *workflowVersionStepUIMetadataModel      `tfsdk:"ui_metadata" json:"ui_metadata,omitzero"`
}

type workflowVersionStepAssertionConfigModel struct {
	ActionHandler *workflowVersionStepActionHandlerModel `tfsdk:"action_handler" json:"action_handler,omitzero"`
	Assertions    []workflowVersionStepAssertionModel    `tfsdk:"assertions" json:"assertions,omitempty"`
}

type workflowVersionStepActionHandlerModel struct {
	Type *string `tfsdk:"type" json:"type,omitzero"`
}

type workflowVersionStepAssertionModel struct {
	Condition *string `tfsdk:"condition" json:"condition,omitzero"`
	Name      *string `tfsdk:"name" json:"name,omitzero"`
	Severity  *string `tfsdk:"severity" json:"severity,omitzero"`
	Type      *string `tfsdk:"type" json:"type,omitzero"`
}

type workflowVersionStepPortModel struct {
	DisplayName *string `tfsdk:"display_name" json:"display_name,omitzero"`
	Name        *string `tfsdk:"name" json:"name,omitzero"`
	Type        *string `tfsdk:"type" json:"type,omitzero"`
}

type workflowVersionStepInputValueModel struct {
	Fields   []workflowVersionStepInputValueFieldModel `tfsdk:"fields" json:"fields,omitempty"`
	PortName *string                                   `tfsdk:"port_name" json:"port_name,omitzero"`
}

type workflowVersionStepInputValueFieldModel struct {
	Name  *string                                       `tfsdk:"name" json:"name,omitzero"`
	Value *workflowVersionStepInputValueDefinitionModel `tfsdk:"value" json:"value,omitzero"`
}

type workflowVersionStepInputValueDefinitionModel struct {
	Type  *string `tfsdk:"type" json:"type,omitzero"`
	Value *string `tfsdk:"value" json:"value,omitzero"`
}

type workflowVersionStepKeyringModel struct {
	Name      *string `tfsdk:"name" json:"name,omitzero"`
	Reference *string `tfsdk:"reference" json:"reference,omitzero"`
}

type workflowVersionStepNextStepModel struct {
	NextPortName         *string `tfsdk:"next_port_name" json:"next_port_name,omitzero"`
	NextStepReferenceKey *string `tfsdk:"next_step_reference_key" json:"next_step_reference_key,omitzero"`
	PortName             *string `tfsdk:"port_name" json:"port_name,omitzero"`
}

type workflowVersionStepOperationModel struct {
	Namespace *string `tfsdk:"namespace" json:"namespace,omitzero"`
	Slug      *string `tfsdk:"slug" json:"slug,omitzero"`
}

type workflowVersionStepSystemOptionsModel struct {
	ExecuteAsUser    *workflowVersionStepInputValueDefinitionModel `tfsdk:"execute_as_user" json:"execute_as_user,omitzero"`
	ExecutionTimeout *int32                                        `tfsdk:"execution_timeout" json:"execution_timeout,omitzero"`
}

type workflowVersionStepUIMetadataModel struct {
	Position *workflowVersionStepPositionModel `tfsdk:"position" json:"position,omitzero"`
}

type workflowVersionStepPositionModel struct {
	X *float64 `tfsdk:"x" json:"x,omitzero"`
	Y *float64 `tfsdk:"y" json:"y,omitzero"`
}

var (
	workflowVersionStepPortSchema = schema.NestedAttributeObject{
		Attributes: map[string]schema.Attribute{
			"display_name": schema.StringAttribute{
				Description: "The human-readable name of the port.",
				Optional:    true,
			},
			"name": schema.StringAttribute{
				Description: "The name of the port.",
				Optional:    true,
			},
			"type": schema.StringAttribute{
				Description: "The type of the port.",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOf(
						"assertion",
						"block_callback",
						"block_start",
						"default",
						"error",
						"system",
						"user_defined",
					),
				},
			},
		},
	}

	workflowVersionStepInputValueDefinitionSchema = schema.NestedAttributeObject{
		Attributes: map[string]schema.Attribute{
			"type": schema.StringAttribute{
				Description: "Identifies the nature of the input value, distinguishing between a literal constant and a dynamic expression.",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOf(
						"composite_value",
						"composite_value_list",
						"expression",
						"jsonata_expression",
						"list_value",
						"literal",
						"text_template",
						"text_template_list",
					),
				},
			},
			"value": schema.StringAttribute{
				Description: "The actual fixed value or expression defining the input.",
				Optional:    true,
			},
		},
	}

	workflowVersionSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The workflow version's globally unique object ID.",
			},
			"steps": schema.ListNestedAttribute{
				Description: "The steps that make up this workflow.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"assertion_config": schema.SingleNestedAttribute{
							Attributes: map[string]schema.Attribute{
								"assertions": schema.ListNestedAttribute{
									Description: "List of assertions to evaluate after step execution.",
									Optional:    true,
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"name": schema.StringAttribute{
												Description: "Name identifying the assertion.",
												Optional:    true,
											},
											"condition": schema.StringAttribute{
												Description: "condition payload whose shape depends on the assertion type.",
												Optional:    true,
											},
											"type": schema.StringAttribute{
												Description: "The assertion type.",
												Optional:    true,
												Validators: []validator.String{
													stringvalidator.OneOf(
														"conditional",
														"natural_language",
													),
												},
											},
											"severity": schema.StringAttribute{
												Description: "Severity of the assertion.",
												Optional:    true,
												Validators: []validator.String{
													stringvalidator.OneOf("warn"),
												},
											},
										},
									},
								},
								"action_handler": schema.SingleNestedAttribute{
									Attributes: map[string]schema.Attribute{
										"type": schema.StringAttribute{
											Description: "The action handler type.",
											Optional:    true,
											Validators: []validator.String{
												stringvalidator.OneOf("workflow"),
											},
										},
									},
									Description: "Action handler defining the engine's response on violation.",
									Optional:    true,
								},
							},
							Description: "Assertion configuration for this step, including conditions and the action handler invoked on violation.",
							Optional:    true,
						},
						"block_step_reference_key": schema.StringAttribute{
							Description: "Reference key of the block step this step belongs to, if any.",
							Optional:    true,
						},
						"description": schema.StringAttribute{
							Description: "Description of what this workflow step does.",
							Optional:    true,
						},
						"input_ports": schema.ListNestedAttribute{
							Description:  "Schema definitions for this step's input ports.",
							NestedObject: workflowVersionStepPortSchema,
							Optional:     true,
						},
						"input_values": schema.ListNestedAttribute{
							Description: "Default input values for this step's input ports.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"fields": schema.ListNestedAttribute{
										Description: "Specifications for the input values, including methods of provisioning and computation.",
										Optional:    true,
										NestedObject: schema.NestedAttributeObject{
											Attributes: map[string]schema.Attribute{
												"name": schema.StringAttribute{
													Description: "An identifier for the input value.",
													Optional:    true,
												},
												"value": schema.SingleNestedAttribute{
													Attributes:  workflowVersionStepInputValueDefinitionSchema.Attributes,
													Description: "The details of the input value, including its type and content.",
													Optional:    true,
												},
											},
										},
									},
									"port_name": schema.StringAttribute{
										Description: "The name of the input port.",
										Optional:    true,
									},
								},
							},
							Optional: true,
						},
						"keyrings": schema.ListNestedAttribute{
							Description: "Keyring references bound to this step (e.g. slack_connection). Emitted so that templatized workflows can be re-bound to the target org's connection at install time.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"name": schema.StringAttribute{
										Description: "Name by which the object is being referred in the snap-in version.",
										Required:    true,
									},
									"reference": schema.StringAttribute{
										Description: "Reference to the actual object.",
										Optional:    true,
									},
								},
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
								Attributes: map[string]schema.Attribute{
									"next_port_name": schema.StringAttribute{
										Description: "The name of the port on the next step that will establish the relationship.",
										Optional:    true,
									},
									"next_step_reference_key": schema.StringAttribute{
										Description: "The unique identifier of the next step to define the relationship.",
										Optional:    true,
									},
									"port_name": schema.StringAttribute{
										Description: "The name of the port through which the relationship is established.",
										Optional:    true,
									},
								},
							},
							Optional: true,
						},
						"operation": schema.SingleNestedAttribute{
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
							Description: "The operation this step will execute.",
							Optional:    true,
						},
						"output_ports": schema.ListNestedAttribute{
							Description:  "Schema definitions for this step's output ports.",
							NestedObject: workflowVersionStepPortSchema,
							Optional:     true,
						},
						"reference_key": schema.StringAttribute{
							Description: "Unique reference key for this step within the workflow template.",
							Optional:    true,
						},
						"system_options": schema.SingleNestedAttribute{
							Attributes: map[string]schema.Attribute{
								"execute_as_user": schema.SingleNestedAttribute{
									Attributes:  workflowVersionStepInputValueDefinitionSchema.Attributes,
									Description: "The ID of the user to execute the step as.",
									Optional:    true,
								},
								"execution_timeout": schema.Int32Attribute{
									Description: "The maximum time in seconds that the workflow step can run.",
									Optional:    true,
								},
							},
							Description: "System options for this step.",
							Optional:    true,
						},
						"ui_metadata": schema.SingleNestedAttribute{
							Attributes: map[string]schema.Attribute{
								"position": schema.SingleNestedAttribute{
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
									Optional:    true,
								},
							},
							Description: "Metadata for rendering this step in the UI.",
							Optional:    true,
						},
					},
				},
				Optional: true,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
			},
			"workflow_id": schema.StringAttribute{
				Description: "The associated workflow's ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Required: true,
			},
		},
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
