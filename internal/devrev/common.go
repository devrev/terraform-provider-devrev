/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package devrev

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"

	"github.com/devrev/terraform-provider-devrev/internal/common"
)

type tagWithValueModel struct {
	TagID *string `tfsdk:"tag_id" json:"tag_id,omitzero"`
	Value *string `tfsdk:"value" json:"value,omitzero"`
}

var tagWithValueSchema = schema.Schema{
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
