/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package devrev

import (
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/devrev/terraform-provider-devrev/internal/common"
)

type accessScopesModel struct {
	Impersonation []impersonationScopeEntryModel `tfsdk:"impersonation" json:"impersonation,omitzero"`
	Self          []scopeEntryModel              `tfsdk:"self" json:"self,omitzero"`
}

type assertionActionHandlerModel struct {
	Type *string `tfsdk:"type" json:"type,omitzero"`
}

type assertionConfigModel struct {
	ActionHandler *assertionActionHandlerModel `tfsdk:"action_handler" json:"action_handler,omitzero"`
	Assertions    []assertionEntryModel        `tfsdk:"assertions" json:"assertions,omitzero"`
}

type assertionEntryModel struct {
	Condition *string `tfsdk:"condition" json:"condition,omitzero"`
	Name      *string `tfsdk:"name" json:"name,omitzero"`
	Severity  *string `tfsdk:"severity" json:"severity,omitzero"`
	Type      *string `tfsdk:"type" json:"type,omitzero"`
}

type compositeSchemaModel struct {
	Description *string  `tfsdk:"description" json:"description,omitzero"`
	Fields      []string `tfsdk:"fields" json:"fields,omitzero"`
	Name        *string  `tfsdk:"name" json:"name,omitzero"`
}

type customSchemaFragmentConditionModel struct {
	Effects       []customSchemaFragmentEffectModel `tfsdk:"effects" json:"effects,omitzero"`
	Expression    *string                           `tfsdk:"expression" json:"expression,omitzero"`
	ExpressionAST *string                           `tfsdk:"expression_ast" json:"expression_ast,omitzero"`
}

type customSchemaFragmentEffectModel struct {
	AllowedValues []string `tfsdk:"allowed_values" json:"allowed_values,omitzero"`
	Fields        []string `tfsdk:"fields" json:"fields,omitzero"`
	Immutable     *bool    `tfsdk:"immutable" json:"immutable,omitzero"`
	Invalid       *bool    `tfsdk:"invalid" json:"invalid,omitzero"`
	Require       *bool    `tfsdk:"require" json:"require,omitzero"`
	Show          *bool    `tfsdk:"show" json:"show,omitzero"`
	UenumValues   []int64  `tfsdk:"uenum_values" json:"uenum_values,omitzero"`
}

type impersonationScopeEntryModel struct {
	ActAs  *string           `tfsdk:"act_as" json:"act_as,omitzero"`
	Scopes []scopeEntryModel `tfsdk:"scopes" json:"scopes,omitzero"`
}

type operationIOPortFieldsSchemaModel struct {
	CompositeSchemas        []compositeSchemaModel               `tfsdk:"composite_schemas" json:"composite_schemas,omitzero"`
	Conditions              []customSchemaFragmentConditionModel `tfsdk:"conditions" json:"conditions,omitzero"`
	FieldDescriptors        []schemaFieldDescriptorModel         `tfsdk:"field_descriptors" json:"field_descriptors,omitzero"`
	InvalidateOnFieldUpdate []string                             `tfsdk:"invalidate_on_field_update" json:"invalidate_on_field_update,omitzero"`
	Type                    *string                              `tfsdk:"type" json:"type,omitzero"`
}

type operationPortIOSchemaModel struct {
	DisplayName    *string                           `tfsdk:"display_name" json:"display_name,omitzero"`
	Name           *string                           `tfsdk:"name" json:"name,omitzero"`
	Schema         *operationIOPortFieldsSchemaModel `tfsdk:"schema" json:"schema,omitzero"`
	ScopeVariables []scopeVariableDefinitionModel    `tfsdk:"scope_variables" json:"scope_variables,omitzero"`
	Type           *string                           `tfsdk:"type" json:"type,omitzero"`
}

type scopeEntryModel struct {
	Optional *bool   `tfsdk:"optional" json:"optional,omitzero"`
	Reason   *string `tfsdk:"reason" json:"reason,omitzero"`
	Scope    *string `tfsdk:"scope" json:"scope,omitzero"`
}

type scopeVariableDefinitionModel struct {
	CompositeSchemas []compositeSchemaModel      `tfsdk:"composite_schemas" json:"composite_schemas,omitzero"`
	FieldDescriptor  *schemaFieldDescriptorModel `tfsdk:"field_descriptor" json:"field_descriptor,omitzero"`
}

type snapInNameReferenceMappingModel struct {
	Name        *string `tfsdk:"name" json:"name,omitzero"`
	ReferenceID *string `tfsdk:"reference_id" json:"reference_id,omitzero"`
}

type snapInSemanticVersionModel struct {
	Major      *int32  `tfsdk:"major" json:"major,omitzero"`
	Minor      *int32  `tfsdk:"minor" json:"minor,omitzero"`
	Patch      *int32  `tfsdk:"patch" json:"patch,omitzero"`
	PreRelease *string `tfsdk:"pre_release" json:"pre_release,omitzero"`
}

type tagWithValueModel struct {
	TagID *string `tfsdk:"tag_id" json:"tag_id,omitzero"`
	Value *string `tfsdk:"value" json:"value,omitzero"`
}

var (
	accessScopesSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"impersonation": schema.ListNestedAttribute{
				Description: "Scopes required the service account while impersonating.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: impersonationScopeEntrySchema.Attributes,
				},
				Optional: true,
			},
			"self": schema.ListNestedAttribute{
				Description: "Scopes required by the service account of the object itself.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: scopeEntrySchema.Attributes,
				},
				Optional: true,
			},
		},
		Description: "Contains fields storing the scopes required by the object.",
	}

	assertionActionHandlerSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"type": schema.StringAttribute{
				Description: "The action handler type.",
				Optional:    true,
				Validators:  []validator.String{stringvalidator.OneOf("workflow")},
			},
		},
		Description: "Defines the engine's response on assertion violation.",
	}

	assertionConfigSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"action_handler": schema.SingleNestedAttribute{
				Attributes:  assertionActionHandlerSchema.Attributes,
				Description: "Action handler defining the engine's response on violation.",
				Optional:    true,
			},
			"assertions": schema.ListNestedAttribute{
				Description: "List of assertions to evaluate after step execution.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: assertionEntrySchema.Attributes,
				},
				Optional: true,
			},
		},
		Description: "Optional assertion configuration on a workflow step. If absent, step behavior is unchanged.",
	}

	assertionEntrySchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"condition": schema.StringAttribute{
				CustomType:  jsontypes.NormalizedType{},
				Description: "Condition payload whose shape depends on the assertion type.",
				Optional:    true,
			},
			"name": schema.StringAttribute{
				Description: "Name identifying the assertion.",
				Optional:    true,
			},
			"severity": schema.StringAttribute{
				Description: "Severity of the assertion.",
				Optional:    true,
				Validators:  []validator.String{stringvalidator.OneOf("warn")},
			},
			"type": schema.StringAttribute{
				Description: "The assertion type.",
				Optional:    true,
				Validators:  []validator.String{stringvalidator.OneOf("conditional", "natural_language")},
			},
		},
		Description: "A single named assertion within an assertion_config.",
	}

	compositeSchemaSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"description": schema.StringAttribute{
				Description: "Description of this composite type.",
				Optional:    true,
			},
			"fields": schema.ListAttribute{
				Description: "List of all fields in this schema.",
				ElementType: jsontypes.NormalizedType{},
				Required:    true,
			},
			"name": schema.StringAttribute{
				Description: "Name of this composite type.",
				Optional:    true,
			},
		},
		Description: "The schema of a composite type.",
	}

	customSchemaFragmentConditionSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"effects": schema.ListNestedAttribute{
				Description: "The associated effects when the expression evaluates to true.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: customSchemaFragmentEffectSchema.Attributes,
				},
				Optional: true,
			},
			"expression": schema.StringAttribute{
				Description: "The expression to evaluate.",
				Optional:    true,
			},
			"expression_ast": schema.StringAttribute{
				CustomType:  jsontypes.NormalizedType{},
				Description: "The AST based expression to evaluate.",
				Optional:    true,
			},
		},
		Description: "The condition associated with a field.",
	}

	customSchemaFragmentEffectSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"allowed_values": schema.ListAttribute{
				Description: "Allowed values for the fields based on the condition. This takes precedence over allowed_values in field_descriptor.",
				ElementType: types.StringType,
				Optional:    true,
			},
			"fields": schema.ListAttribute{
				Description: "The fields which are affected by the condition.",
				ElementType: types.StringType,
				Required:    true,
			},
			"immutable": schema.BoolAttribute{
				Description: "Whether the fields should be made immutable or not based on the condition.",
				Optional:    true,
			},
			"invalid": schema.BoolAttribute{
				Description: "Whether the field values are invalid based on the condition.",
				Optional:    true,
			},
			"require": schema.BoolAttribute{
				Description: "Whether the fields are required or not based on the condition. This takes precedence over is_required in field_descriptor.",
				Optional:    true,
			},
			"show": schema.BoolAttribute{
				Description: "Whether the fields are shown or not based on the condition.",
				Optional:    true,
			},
			"uenum_values": schema.ListAttribute{
				Description: "Allowed uenum IDs of the field.",
				ElementType: types.Int64Type,
				Optional:    true,
			},
		},
		Description: "An effect associated with a condition.",
	}

	impersonationScopeEntrySchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"act_as": schema.StringAttribute{
				Description: "Principal or group to impersonate, e.g. 'all_devusers'.",
				Optional:    true,
				Validators:  []validator.String{stringvalidator.OneOf("all_devusers", "all_revusers", "devusers_explicit")},
			},
			"scopes": schema.ListNestedAttribute{
				Description: "Scopes for the service account on behalf of the act_as principal.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: scopeEntrySchema.Attributes,
				},
				Optional: true,
			},
		},
		Description: "A single scope entry for impersonating a specific principal or group.",
	}

	operationIOPortFieldsSchemaSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"composite_schemas": schema.ListNestedAttribute{
				Description: "List of composite schemas.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: compositeSchemaSchema.Attributes,
				},
				Optional: true,
			},
			"conditions": schema.ListNestedAttribute{
				Description: "The conditions associated with the fields.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: customSchemaFragmentConditionSchema.Attributes,
				},
				Optional: true,
			},
			"field_descriptors": schema.ListNestedAttribute{
				Description: "Schema used to describe fields using field descriptors.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: schemaFieldDescriptorSchema.Attributes,
				},
				Optional: true,
			},
			"invalidate_on_field_update": schema.ListAttribute{
				Description: "List of field names that, whose value when changed, invalidate this schema.",
				ElementType: types.StringType,
				Optional:    true,
			},
			"type": schema.StringAttribute{
				Description: "Schema type used to describe fields.",
				Optional:    true,
				Validators:  []validator.String{stringvalidator.OneOf("field_descriptor")},
			},
		},
		Description: "Schema used to define fields of an input/output port.",
	}

	operationPortIOSchemaSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"display_name": schema.StringAttribute{
				Description: "The human-readable name of the port.",
				Optional:    true,
			},
			"name": schema.StringAttribute{
				Description: "The name of the port.",
				Optional:    true,
			},
			"schema": schema.SingleNestedAttribute{
				Attributes:  operationIOPortFieldsSchemaSchema.Attributes,
				Description: "The detailed schema for the port's fields.",
				Optional:    true,
			},
			"scope_variables": schema.ListNestedAttribute{
				Description: "List of scope variables defined by the port.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: scopeVariableDefinitionSchema.Attributes,
				},
				Optional: true,
			},
			"type": schema.StringAttribute{
				Description: "The type of the port.",
				Optional:    true,
				Validators:  []validator.String{stringvalidator.OneOf("assertion", "block_callback", "block_start", "default", "error", "system", "user_defined")},
			},
		},
		Description: "Describes the schema for a step's port, detailing the expected data structure and types for either input or output data.",
	}

	scopeEntrySchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"optional": schema.BoolAttribute{
				Description: "Whether the scope is optional.",
				Optional:    true,
			},
			"reason": schema.StringAttribute{
				Description: "Reason for the scope.",
				Optional:    true,
			},
			"scope": schema.StringAttribute{
				Description: "Name of the scope.",
				Optional:    true,
			},
		},
		Description: "A single scope entry.",
	}

	scopeVariableDefinitionSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"composite_schemas": schema.ListNestedAttribute{
				Description: "List of composite schemas.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: compositeSchemaSchema.Attributes,
				},
				Optional: true,
			},
			"field_descriptor": schema.SingleNestedAttribute{
				Attributes:  schemaFieldDescriptorSchema.Attributes,
				Description: "Field descriptor used to describe the variable.",
				Optional:    true,
			},
		},
		Description: "Schema of a scope variable.",
	}

	snapInNameReferenceMappingSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Description: "Name by which the object is being referred in the snap-in version.",
				Required:    true,
			},
			"reference_id": schema.StringAttribute{
				CustomType:  common.DONType{},
				Description: "Reference to the actual object.",
				Optional:    true,
			},
		},
		Description: "Stores mapping from snap-in version defined name to the corresponding ID.",
	}

	snapInSemanticVersionSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"major": schema.Int32Attribute{
				Description: "Major version.",
				Optional:    true,
			},
			"minor": schema.Int32Attribute{
				Description: "Minor version.",
				Optional:    true,
			},
			"patch": schema.Int32Attribute{
				Description: "Patch version.",
				Optional:    true,
			},
			"pre_release": schema.StringAttribute{
				Description: "Pre-release version.",
				Optional:    true,
			},
		},
		Description: "Semversion of the package.",
	}

	tagWithValueSchema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"tag_id": schema.StringAttribute{
				CustomType:  common.DONType{},
				Description: "The associated tag.",
				Required:    true,
			},
			"value": schema.StringAttribute{
				Description: "The value for the object's association with the tag. If specified, the value must be one that's specified in the tag's allowed values.",
				Optional:    true,
			},
		},
	}
)
