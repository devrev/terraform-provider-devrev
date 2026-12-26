/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package common

import (
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestResourceToDataSourceSchema(t *testing.T) {
	resource := rschema.Schema{
		Description:         "Example resource.",
		MarkdownDescription: "An **example** resource.",
		DeprecationMessage:  "Use the replacement schema.",
		Attributes: map[string]rschema.Attribute{
			"lookup_id": rschema.StringAttribute{
				Computed: true,
			},
			"name": rschema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Sensitive:           true,
				Description:         "The name.",
				MarkdownDescription: "The **name**.",
				DeprecationMessage:  "Use the display name.",
				Default:             stringdefault.StaticString("example"),
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"items": rschema.ListNestedAttribute{
				Required: true,
				NestedObject: rschema.NestedAttributeObject{
					Attributes: map[string]rschema.Attribute{
						"lookup_id": rschema.StringAttribute{
							Required: true,
						},
						"tags": rschema.SetAttribute{
							Optional:    true,
							ElementType: types.StringType,
						},
					},
				},
			},
		},
	}
	want := dsschema.Schema{
		Description:         "Example resource.",
		MarkdownDescription: "An **example** resource.",
		DeprecationMessage:  "Use the replacement schema.",
		Attributes: map[string]dsschema.Attribute{
			"lookup_id": dsschema.StringAttribute{
				Required: true,
			},
			"name": dsschema.StringAttribute{
				Computed:            true,
				Sensitive:           true,
				Description:         "The name.",
				MarkdownDescription: "The **name**.",
				DeprecationMessage:  "Use the display name.",
			},
			"items": dsschema.ListNestedAttribute{
				Computed: true,
				NestedObject: dsschema.NestedAttributeObject{
					Attributes: map[string]dsschema.Attribute{
						"lookup_id": dsschema.StringAttribute{
							Computed: true,
						},
						"tags": dsschema.SetAttribute{
							Computed:    true,
							ElementType: types.StringType,
						},
					},
				},
			},
		},
	}

	if got := ResourceToDataSourceSchema(resource, "lookup_id"); !reflect.DeepEqual(got, want) {
		t.Errorf("ResourceToDataSourceSchema() = %+v, want %+v", got, want)
	}
}
