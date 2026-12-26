/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package common

import (
	"fmt"
	"maps"

	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

// ResourceToDataSourceSchema converts resource attributes and blocks to data
// source attributes. The top-level id is required and all other attributes are
// computed. Resource configuration validators, defaults, and plan modifiers are
// omitted.
func ResourceToDataSourceSchema(resource rschema.Schema, idName string) dsschema.Schema {
	if len(resource.Blocks) > 0 {
		panic("Resource blocks are unexpected")
	}
	return dsschema.Schema{
		Attributes:          dataSourceAttributes(resource.Attributes, idName),
		Description:         resource.Description,
		MarkdownDescription: resource.MarkdownDescription,
		DeprecationMessage:  resource.DeprecationMessage,
	}
}

func dataSourceAttributes(attributes map[string]rschema.Attribute, idName string) map[string]dsschema.Attribute {
	result := make(map[string]dsschema.Attribute, len(attributes))
	for name, attribute := range attributes {
		result[name] = dataSourceAttribute(attribute, name == idName)
	}
	return result
}

func dataSourceAttribute(attribute rschema.Attribute, required bool) dsschema.Attribute {
	switch attr := attribute.(type) {
	case rschema.BoolAttribute:
		return dsschema.BoolAttribute{
			CustomType:          attr.CustomType,
			Required:            required,
			Computed:            !required,
			Sensitive:           attr.Sensitive,
			Description:         attr.Description,
			MarkdownDescription: attr.MarkdownDescription,
			DeprecationMessage:  attr.DeprecationMessage,
		}
	case rschema.DynamicAttribute:
		return dsschema.DynamicAttribute{
			CustomType:          attr.CustomType,
			Required:            required,
			Computed:            !required,
			Sensitive:           attr.Sensitive,
			Description:         attr.Description,
			MarkdownDescription: attr.MarkdownDescription,
			DeprecationMessage:  attr.DeprecationMessage,
		}
	case rschema.Float32Attribute:
		return dsschema.Float32Attribute{
			CustomType:          attr.CustomType,
			Required:            required,
			Computed:            !required,
			Sensitive:           attr.Sensitive,
			Description:         attr.Description,
			MarkdownDescription: attr.MarkdownDescription,
			DeprecationMessage:  attr.DeprecationMessage,
		}
	case rschema.Float64Attribute:
		return dsschema.Float64Attribute{
			CustomType:          attr.CustomType,
			Required:            required,
			Computed:            !required,
			Sensitive:           attr.Sensitive,
			Description:         attr.Description,
			MarkdownDescription: attr.MarkdownDescription,
			DeprecationMessage:  attr.DeprecationMessage,
		}
	case rschema.Int32Attribute:
		return dsschema.Int32Attribute{
			CustomType:          attr.CustomType,
			Required:            required,
			Computed:            !required,
			Sensitive:           attr.Sensitive,
			Description:         attr.Description,
			MarkdownDescription: attr.MarkdownDescription,
			DeprecationMessage:  attr.DeprecationMessage,
		}
	case rschema.Int64Attribute:
		return dsschema.Int64Attribute{
			CustomType:          attr.CustomType,
			Required:            required,
			Computed:            !required,
			Sensitive:           attr.Sensitive,
			Description:         attr.Description,
			MarkdownDescription: attr.MarkdownDescription,
			DeprecationMessage:  attr.DeprecationMessage,
		}
	case rschema.ListAttribute:
		return dsschema.ListAttribute{
			ElementType:         attr.ElementType,
			CustomType:          attr.CustomType,
			Required:            required,
			Computed:            !required,
			Sensitive:           attr.Sensitive,
			Description:         attr.Description,
			MarkdownDescription: attr.MarkdownDescription,
			DeprecationMessage:  attr.DeprecationMessage,
		}
	case rschema.ListNestedAttribute:
		return dsschema.ListNestedAttribute{
			NestedObject: dsschema.NestedAttributeObject{
				Attributes: dataSourceAttributes(attr.NestedObject.Attributes, ""),
				CustomType: attr.NestedObject.CustomType,
			},
			CustomType:          attr.CustomType,
			Required:            required,
			Computed:            !required,
			Sensitive:           attr.Sensitive,
			Description:         attr.Description,
			MarkdownDescription: attr.MarkdownDescription,
			DeprecationMessage:  attr.DeprecationMessage,
		}
	case rschema.MapAttribute:
		return dsschema.MapAttribute{
			ElementType:         attr.ElementType,
			CustomType:          attr.CustomType,
			Required:            required,
			Computed:            !required,
			Sensitive:           attr.Sensitive,
			Description:         attr.Description,
			MarkdownDescription: attr.MarkdownDescription,
			DeprecationMessage:  attr.DeprecationMessage,
		}
	case rschema.MapNestedAttribute:
		return dsschema.MapNestedAttribute{
			NestedObject: dsschema.NestedAttributeObject{
				Attributes: dataSourceAttributes(attr.NestedObject.Attributes, ""),
				CustomType: attr.NestedObject.CustomType,
			},
			CustomType:          attr.CustomType,
			Required:            required,
			Computed:            !required,
			Sensitive:           attr.Sensitive,
			Description:         attr.Description,
			MarkdownDescription: attr.MarkdownDescription,
			DeprecationMessage:  attr.DeprecationMessage,
		}
	case rschema.NumberAttribute:
		return dsschema.NumberAttribute{
			CustomType:          attr.CustomType,
			Required:            required,
			Computed:            !required,
			Sensitive:           attr.Sensitive,
			Description:         attr.Description,
			MarkdownDescription: attr.MarkdownDescription,
			DeprecationMessage:  attr.DeprecationMessage,
		}
	case rschema.ObjectAttribute:
		return dsschema.ObjectAttribute{
			AttributeTypes:      maps.Clone(attr.AttributeTypes),
			CustomType:          attr.CustomType,
			Required:            required,
			Computed:            !required,
			Sensitive:           attr.Sensitive,
			Description:         attr.Description,
			MarkdownDescription: attr.MarkdownDescription,
			DeprecationMessage:  attr.DeprecationMessage,
		}
	case rschema.SetAttribute:
		return dsschema.SetAttribute{
			ElementType:         attr.ElementType,
			CustomType:          attr.CustomType,
			Required:            required,
			Computed:            !required,
			Sensitive:           attr.Sensitive,
			Description:         attr.Description,
			MarkdownDescription: attr.MarkdownDescription,
			DeprecationMessage:  attr.DeprecationMessage,
		}
	case rschema.SetNestedAttribute:
		return dsschema.SetNestedAttribute{
			NestedObject: dsschema.NestedAttributeObject{
				Attributes: dataSourceAttributes(attr.NestedObject.Attributes, ""),
				CustomType: attr.NestedObject.CustomType,
			},
			CustomType:          attr.CustomType,
			Required:            required,
			Computed:            !required,
			Sensitive:           attr.Sensitive,
			Description:         attr.Description,
			MarkdownDescription: attr.MarkdownDescription,
			DeprecationMessage:  attr.DeprecationMessage,
		}
	case rschema.SingleNestedAttribute:
		return dsschema.SingleNestedAttribute{
			Attributes:          dataSourceAttributes(attr.Attributes, ""),
			CustomType:          attr.CustomType,
			Required:            required,
			Computed:            !required,
			Sensitive:           attr.Sensitive,
			Description:         attr.Description,
			MarkdownDescription: attr.MarkdownDescription,
			DeprecationMessage:  attr.DeprecationMessage,
		}
	case rschema.StringAttribute:
		return dsschema.StringAttribute{
			CustomType:          attr.CustomType,
			Required:            required,
			Computed:            !required,
			Sensitive:           attr.Sensitive,
			Description:         attr.Description,
			MarkdownDescription: attr.MarkdownDescription,
			DeprecationMessage:  attr.DeprecationMessage,
		}
	default:
		panic(fmt.Sprintf("unsupported resource schema attribute: %T", attribute))
	}
}
