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
				Steps: []workflowVersionStepModel{
					{
						AssertionConfig: &workflowVersionStepAssertionConfigModel{
							ActionHandler: &workflowVersionStepActionHandlerModel{
								Type: new("workflow"),
							},
							Assertions: []workflowVersionStepAssertionModel{
								{
									Condition: new("The request has an assignee."),
									Name:      new("Has assignee"),
									Severity:  new("warn"),
									Type:      new("natural_language"),
								},
							},
						},
						BlockStepReferenceKey: new("routing"),
						Description:           new("Assigns the request to the support team"),
						InputPorts: []workflowVersionStepPortModel{
							{
								DisplayName: new("Request"),
								Name:        new("request"),
								Type:        new("default"),
							},
						},
						InputValues: []workflowVersionStepInputValueModel{
							{
								Fields: []workflowVersionStepInputValueFieldModel{
									{
										Name: new("team"),
										Value: &workflowVersionStepInputValueDefinitionModel{
											Type:  new("literal"),
											Value: new("support"),
										},
									},
								},
								PortName: new("request"),
							},
						},
						Keyrings: []workflowVersionStepKeyringModel{
							{
								Name:      new("routing_connection"),
								Reference: new("connection-1"),
							},
						},
						Name: new("Assign Request"),
						NextSteps: []workflowVersionStepNextStepModel{
							{
								NextPortName:         new("request"),
								NextStepReferenceKey: new("notify"),
								PortName:             new("assigned"),
							},
						},
						Operation: &workflowVersionStepOperationModel{
							Namespace: new("routing"),
							Slug:      new("assign-request"),
						},
						OutputPorts: []workflowVersionStepPortModel{
							{
								DisplayName: new("Assigned Request"),
								Name:        new("assigned"),
								Type:        new("default"),
							},
						},
						ReferenceKey: new("assign"),
						SystemOptions: &workflowVersionStepSystemOptionsModel{
							ExecuteAsUser: &workflowVersionStepInputValueDefinitionModel{
								Type:  new("literal"),
								Value: new("user-1"),
							},
							ExecutionTimeout: new(int32(30)),
						},
						UIMetadata: &workflowVersionStepUIMetadataModel{
							Position: &workflowVersionStepPositionModel{
								X: new(120.5),
								Y: new(-45.25),
							},
						},
					},
					{
						Name:         new("Notify Assignee"),
						ReferenceKey: new("notify"),
					},
				},
			},
		},
		{
			name: "empty",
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
