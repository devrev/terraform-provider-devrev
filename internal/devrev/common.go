/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package devrev

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type caveatModel struct {
	Key      *selectorModel       `tfsdk:"key" json:"key,omitzero"`
	Operator *string              `tfsdk:"operator" json:"operator,omitzero"`
	Value    *primitiveValueModel `tfsdk:"value" json:"value,omitzero"`
}

type primitiveValueModel struct {
	AttributeValue           *selectorModel `tfsdk:"attribute_value" json:"attribute_value,omitzero"`
	BoolValue                *bool          `tfsdk:"bool_value" json:"bool_value,omitzero"`
	IDListValueIDs           []string       `tfsdk:"id_list_value_ids" json:"id_list_value_ids,omitempty"`
	IDValueID                *string        `tfsdk:"id_value_id" json:"id_value_id,omitzero"`
	IntListValue             []int64        `tfsdk:"int_list_value" json:"int_list_value,omitempty"`
	IntValue                 *int64         `tfsdk:"int_value" json:"int_value,omitzero"`
	OverridableEnumListValue []string       `tfsdk:"overridable_enum_list_value" json:"overridable_enum_list_value,omitempty"`
	OverridableEnumValue     *string        `tfsdk:"overridable_enum_value" json:"overridable_enum_value,omitzero"`
	StringListValue          []string       `tfsdk:"string_list_value" json:"string_list_value,omitempty"`
	StringValue              *string        `tfsdk:"string_value" json:"string_value,omitzero"`
	Type                     *string        `tfsdk:"type" json:"type,omitzero"`
}

type relationalAccessGrantModel struct {
	Privileges       []string `tfsdk:"privileges" json:"privileges,omitempty"`
	TargetObjectType *string  `tfsdk:"target_object_type" json:"target_object_type,omitzero"`
}

type schemaEnumValueModel struct {
	Color   *string `tfsdk:"color" json:"color,omitzero"`
	ID      *int64  `tfsdk:"id" json:"id,omitzero"`
	Label   *string `tfsdk:"label" json:"label,omitzero"`
	Ordinal *int64  `tfsdk:"ordinal" json:"ordinal,omitzero"`
	Value   *string `tfsdk:"value" json:"value,omitzero"`
}

type selectorModel struct {
	Attribute *string `tfsdk:"attribute" json:"attribute,omitzero"`
	Object    *string `tfsdk:"object" json:"object,omitzero"`
}

type sharedWithMembershipModel struct {
	MemberID         *string                      `tfsdk:"member_id" json:"member_id,omitzero"`
	RelationalAccess []relationalAccessGrantModel `tfsdk:"relational_access" json:"relational_access,omitempty"`
	RoleID           *string                      `tfsdk:"role_id" json:"role_id,omitzero"`
}

var (
	caveatSchema = schema.Schema{
		Description: "Caveats for the role.",
		Attributes: map[string]schema.Attribute{
			"key": schema.SingleNestedAttribute{
				Required:    true,
				Description: "Key used to fetch the object value.",
				Attributes:  selectoschema.Attributes,
			},
			"operator": schema.StringAttribute{
				Required:    true,
				Description: "The operator used to compare the key and the value.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						"eq",
						"gt",
						"gte",
						"in",
						"intersects",
						"lt",
						"lte",
						"not_eq",
					),
				},
			},
			"value": schema.SingleNestedAttribute{
				Required:    true,
				Description: "Values valid for the key.",
				Attributes:  primitiveValueSchema.Attributes,
			},
		},
	}

	primitiveValueSchema = schema.Schema{
		Description: "Primitive Value.",
		Attributes: map[string]schema.Attribute{
			"attribute_value": schema.SingleNestedAttribute{
				Computed:    true,
				Description: "Attribute value.",
				Attributes:  selectoschema.Attributes,
			},
			"bool_value": schema.BoolAttribute{
				Computed:    true,
				Description: "Boolean value.",
			},
			"id_list_value_ids": schema.ListAttribute{
				Computed:    true,
				Description: "List of ID values.",
				ElementType: types.StringType,
			},
			"id_value_id": schema.StringAttribute{
				Computed:    true,
				Description: "ID value.",
			},
			"int_list_value": schema.ListAttribute{
				Computed:    true,
				Description: "List of integer values.",
				ElementType: types.Int64Type,
			},
			"int_value": schema.Int64Attribute{
				Computed:    true,
				Description: "Integer value.",
			},
			"overridable_enum_list_value": schema.ListAttribute{
				Computed:    true,
				Description: "List of overridable enum values.",
				ElementType: types.StringType,
			},
			"overridable_enum_value": schema.StringAttribute{
				Computed:    true,
				Description: "Overridable enum value.",
			},
			"string_list_value": schema.ListAttribute{
				Computed:    true,
				Description: "List of string values.",
				ElementType: types.StringType,
			},
			"string_value": schema.StringAttribute{
				Computed:    true,
				Description: "String value.",
			},
			"type": schema.StringAttribute{
				Required:    true,
				Description: "Type of the value.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						"attribute",
						"bool",
						"id",
						"id_list",
						"int",
						"int_list",
						"overridable_enum",
						"overridable_enum_list",
						"string",
						"string_list",
					),
				},
			},
		},
	}

	relationalAccessGrantSchema = schema.Schema{
		Description: "Privileges a share grants on objects linked to the shared object, scoped to one linked object type.",
		Attributes: map[string]schema.Attribute{
			"privileges": schema.ListAttribute{
				Required:    true,
				Description: "Privileges the member receives on linked objects of the target object type.",
				ElementType: types.StringType,
				Validators: []validator.List{
					listvalidator.ValueStringsAre(stringvalidator.OneOf(
						"create",
						"delete",
						"execute",
						"read",
						"update",
					)),
				},
			},
			"target_object_type": schema.StringAttribute{
				Computed:    true,
				Description: "Object type of the linked objects this grant applies to.",
			},
		},
	}

	schemaEnumValueSchema = schema.Schema{
		Description: "The properties of an enum value.",
		Attributes: map[string]schema.Attribute{
			"color": schema.StringAttribute{
				Computed:    true,
				Description: "Color of the enum value (e.g., red, green, teal).",
			},
			"id": schema.Int64Attribute{
				Required:    true,
				Description: "The unique ID of the enum value.",
			},
			"label": schema.StringAttribute{
				Required:    true,
				Description: "The display label of the enum value.",
			},
			"ordinal": schema.Int64Attribute{
				Required:    true,
				Description: "Used for determining the relative order of the enum value.",
			},
			"value": schema.StringAttribute{
				Computed:    true,
				Description: "The actual value of the enum value.",
			},
		},
	}

	selectoschema = schema.Schema{
		Description: "Selector.",
		Attributes: map[string]schema.Attribute{
			"attribute": schema.StringAttribute{
				Required:    true,
				Description: "Attribute of the object.",
			},
			"object": schema.StringAttribute{
				Required:    true,
				Description: "The object.",
				Validators: []validator.String{
					stringvalidator.OneOf("actor", "source", "target"),
				},
			},
		},
	}

	sharedWithMembershipSchema = schema.Schema{
		Description: "Information about the role the member receives due to the share.",
		Attributes: map[string]schema.Attribute{
			"member_id": schema.StringAttribute{
				Computed:    true,
				Description: "The member the object is shared with.",
			},
			"relational_access": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Access the member receives on objects linked to the shared object, per linked object type. Absent or empty means the share grants nothing beyond role.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: relationalAccessGrantSchema.Attributes,
				},
			},
			"role_id": schema.StringAttribute{
				Computed:    true,
				Description: "The role assigned to the member.",
			},
		},
	}
)
