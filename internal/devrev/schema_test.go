/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package devrev

import (
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/devrev/terraform-provider-devrev/internal/common"
)

func TestSchemaFieldDescriptorModelRoundTrip(t *testing.T) {
	const workflowID = "don:integration:dvrv-us-1:devo/test:workflow/1"

	modelType := schemaFieldDescriptorSchema.Type().(types.ObjectType).AttributeTypes()
	tests := []struct {
		name  string
		model schemaFieldDescriptorModel
	}{
		{
			name: "text with shared metadata",
			model: schemaFieldDescriptorModel{
				DQLFilterOps:       []string{"empty"},
				SupportedFilterOps: []string{"empty", "not_empty"},
				Text: &schemaTextFieldDescriptorModel{
					schemaFieldDescriptorCommonModel: schemaFieldDescriptorCommonModel{
						DataName:    new("request_summary"),
						Description: new("Short description of the request."),
						Gateway: &schemaFieldGatewayMetadataModel{
							APIName:       new("summary"),
							APIVisibility: new("public"),
						},
						IsFilterable: new(true),
						IsRequired:   new(false),
						Name:         new("summary"),
						UI: &schemaFieldUIMetadataModel{
							ClientOverrides: []schemaClientOverrideModel{
								{
									ClientName: new("support"),
									ViewOverrides: []schemaViewOverrideModel{
										{
											ViewName: new("detail"),
											IsHidden: new(false),
											Tooltip:  new("Request summary"),
										},
									},
								},
							},
							DisplayName: new("Summary"),
							FieldWorkflowMetadata: &schemaFieldWorkflowMetadataModel{
								DefaultValuesArePopulated: new(true),
							},
						},
					},
					DefaultValue: new("Pending review"),
					MaxLen:       new(int64(120)),
					MinLen:       new(int64(1)),
				},
			},
		},
		{
			name: "ID array",
			model: schemaFieldDescriptorModel{
				Array: &schemaFieldDescriptorArrayTypeModel{
					MaxItems: new(int64(4)),
					MinItems: new(int64(1)),
					ID: &schemaIDListFieldDescriptorModel{
						schemaFieldDescriptorCommonModel: schemaFieldDescriptorCommonModel{
							Name: new("workflow_ids"),
						},
						AllowedValues: []schemaIDAllowedValueModel{
							{
								ValueID:      new(workflowID),
								IsDeprecated: new(false),
							},
						},
						DefaultValueIDs: []string{workflowID},
						IDType:          []string{"workflow"},
					},
				},
			},
		},
		{
			name: "JSON default",
			model: schemaFieldDescriptorModel{
				JSONValue: &schemaJsonValueFieldDescriptorModel{
					schemaFieldDescriptorCommonModel: schemaFieldDescriptorCommonModel{
						Name: new("settings"),
					},
					DefaultValue: new(`{"enabled":false}`),
				},
			},
		},
		{
			name: "enum with translations",
			model: schemaFieldDescriptorModel{
				Enum: &schemaEnumFieldDescriptorModel{
					schemaFieldDescriptorCommonModel: schemaFieldDescriptorCommonModel{
						Name: new("status"),
					},
					AllowedValues: []string{"pending", "approved"},
					DefaultValue:  new("pending"),
					IsOverridable: new(true),
					TranslatedValues: map[string]string{
						"pending":  "Pending review",
						"approved": "Approved",
					},
				},
			},
		},
		{
			name: "double with bounds and unit",
			model: schemaFieldDescriptorModel{
				Double: &schemaDoubleFieldDescriptorModel{
					schemaFieldDescriptorCommonModel: schemaFieldDescriptorCommonModel{
						Name: new("duration"),
						Unit: &schemaFieldUnitMetadataModel{
							Class: new("time"),
							Value: new("seconds"),
						},
					},
					DefaultValue: new(0.0),
					GTE:          new(0.0),
					LT:           new(60.5),
				},
			},
		},
		{
			name: "tokens with structured redaction",
			model: schemaFieldDescriptorModel{
				Tokens: &schemaTokensFieldDescriptorModel{
					schemaFieldDescriptorCommonModel: schemaFieldDescriptorCommonModel{
						IsPii: new(true),
						Name:  new("reference"),
					},
					Mask: &schemaFieldMaskMetadataStructuredTypeModel{
						Redaction: &schemaFieldMaskMetadataRedactionStructuredTypeModel{
							FirstNCharacters: &schemaFieldMaskCharacterRedactionMetadataModel{
								CharacterCount: new(int32(4)),
							},
						},
					},
					Prefix: new("ref-"),
				},
			},
		},
		{
			name: "omitted optional fields",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			object, diags := common.FromModel(t.Context(), modelType, tt.model)
			if diags.HasError() {
				t.Fatalf("FromModel returned errors: %v", diags)
			}

			var got schemaFieldDescriptorModel
			if diags := common.ToModel(t.Context(), object, &got); diags.HasError() {
				t.Fatalf("ToModel returned errors: %v", diags)
			}

			if !reflect.DeepEqual(got, tt.model) {
				t.Errorf("Round-trip model = %+v, want %+v", got, tt.model)
			}
		})
	}
}
