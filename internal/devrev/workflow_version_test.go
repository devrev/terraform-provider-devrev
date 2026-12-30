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

func TestWorkflowVersionModelRoundTrip(t *testing.T) {
	modelType := workflowVersionSchema.Type().(types.ObjectType).AttributeTypes()
	tests := []struct {
		name  string
		model workflowVersionModel
	}{
		{
			name: "populated",
			model: workflowVersionModel{
				ID:         new("don:integration:dvrv-us-1:devo/test:workflow/1:workflow_version/1.1"),
				WorkflowID: new("don:integration:dvrv-us-1:devo/test:workflow/1"),
				Steps: []workflowStepModel{
					{
						Name:         new("Route request"),
						Description:  new("Routes the request to the support queue"),
						ReferenceKey: new("route_request"),
						Operation: &workflowStepOperationInfoModel{
							Namespace: new("support"),
							Slug:      new("route"),
						},
						InputValues: []workflowStepInputValueModel{
							{
								PortName: new("input"),
								Fields: []workflowStepInputValueSpecModel{
									{
										Name: new("queue"),
										Value: &workflowStepInputValueDefinitionModel{
											Type:  new("literal"),
											Value: new(`"support"`),
										},
									},
								},
							},
						},
						OutputPorts: []operationPortIOSchemaModel{
							{
								Name: new("success"),
								Type: new("default"),
								ScopeVariables: []scopeVariableDefinitionModel{
									{
										FieldDescriptor: &schemaFieldDescriptorModel{
											Bool: &schemaBoolFieldDescriptorModel{
												schemaFieldDescriptorCommonModel: schemaFieldDescriptorCommonModel{
													Name: new("delivered"),
												},
												DefaultValue: new(false),
											},
										},
									},
									{},
								},
								Schema: &operationIOPortFieldsSchemaModel{
									Type: new("field_descriptor"),
									FieldDescriptors: []schemaFieldDescriptorModel{
										{
											Array: &schemaFieldDescriptorArrayTypeModel{
												MinItems: new(int64(1)),
												Bool: &schemaBoolListFieldDescriptorModel{
													schemaFieldDescriptorCommonModel: schemaFieldDescriptorCommonModel{
														Name: new("delivery_results"),
													},
													DefaultValue: []bool{false},
												},
											},
										},
									},
								},
							},
						},
						NextSteps: []workflowNextStepInfoModel{
							{
								NextPortName:         new("input"),
								NextStepReferenceKey: new("notify_support"),
								PortName:             new("success"),
							},
						},
						SystemOptions: &workflowStepSystemOptionsModel{
							ExecutionTimeout: new(int32(30)),
						},
						UIMetadata: &workflowStepUIMetadataModel{
							Position: &workflowStepUIMetadataPositionModel{
								X: new(100.5),
								Y: new(-25.25),
							},
						},
					},
					{
						Name:         new("Notify support"),
						Description:  new("Notifies the support team"),
						ReferenceKey: new("notify_support"),
						Operation: &workflowStepOperationInfoModel{
							Namespace: new("support"),
							Slug:      new("notify"),
						},
						InputPorts: []operationPortIOSchemaModel{
							{
								Name: new("input"),
								Type: new("default"),
								Schema: &operationIOPortFieldsSchemaModel{
									Type: new("field_descriptor"),
									FieldDescriptors: []schemaFieldDescriptorModel{
										{
											Text: &schemaTextFieldDescriptorModel{
												schemaFieldDescriptorCommonModel: schemaFieldDescriptorCommonModel{
													Name:       new("message"),
													IsRequired: new(true),
												},
												DefaultValue: new("Request routed to support"),
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "required fields only",
			model: workflowVersionModel{
				WorkflowID: new("don:integration:dvrv-us-1:devo/test:workflow/1"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			object, diags := common.FromModel(t.Context(), modelType, tt.model)
			if diags.HasError() {
				t.Fatalf("FromModel returned errors: %v", diags)
			}

			var got workflowVersionModel
			if diags := common.ToModel(t.Context(), object, &got); diags.HasError() {
				t.Fatalf("ToModel returned errors: %v", diags)
			}

			if !reflect.DeepEqual(got, tt.model) {
				t.Errorf("Round-trip model = %+v, want %+v", got, tt.model)
			}
		})
	}
}
