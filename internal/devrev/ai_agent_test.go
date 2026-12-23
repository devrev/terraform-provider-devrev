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

func TestAIAgentModelRoundTrip(t *testing.T) {
	modelType := aiAgentSchema.Type().(types.ObjectType).AttributeTypes()
	tests := []struct {
		name  string
		model aiAgentModel
	}{
		{
			name: "populated",
			model: aiAgentModel{
				AccessLevel: new("internal"),
				AgentType:   new("default"),
				DeploymentDetails: &aiAgentDeploymentDetailsModel{
					WorkflowID: new("don:integration:dvrv-us-1:devo/test:workflow/1"),
				},
				EvalConfig: &aiAgentEvalConfigModel{
					Enabled: new(true),
					Scorers: []aiAgentEvalScorerConfigModel{
						{
							ScorerID: new("scorer-1"),
						},
					},
					UseTraces: new(false),
				},
				Goal: new("Answer support questions"),
				Guardrails: []aiAgentGuardrailModel{
					{
						AppliesTo: []string{
							"input",
							"output",
						},
						DefaultMessage: new("I can help with product support questions."),
						Enabled:        new(true),
						TopicBoundary: &aiAgentTopicBoundaryGuardrailModel{
							Description: new("Stay within product support topics"),
							TopicName:   new("Product support"),
						},
						Type: new("topic_boundary"),
					},
				},
				Guidance: new("Use support articles and cite the sources you use."),
				ID:       new("don:core:dvrv-us-1:devo/test:ai_agent/1"),
				Knowledge: &aiAgentKnowledgeModel{
					IncludeAllObjects: new(false),
					Objects: []aiAgentKnowledgeObjectDescriptorModel{
						{
							Enabled:    new(true),
							ObjectType: new("article"),
						},
					},
				},
				MemoryConfig: &aiAgentMemoryConfigModel{
					MemoryStoreEnabled: new(true),
					RecallChatsEnabled: new(false),
				},
				Name: new("Support Assistant"),
				ResponseOptions: &aiAgentResponseOptionsModel{
					Citations: new("inline"),
					Streaming: new("final_response"),
				},
				SharedWith: []sharedWithMembershipModel{
					{
						MemberID: new("user-1"),
						RoleID:   new("role-1"),
					},
				},
				Slug: new("support-assistant"),
				Visibility: &schemaEnumValueModel{
					ID:      new(int64(1)),
					Label:   new("Internal"),
					Ordinal: new(int64(0)),
					Value:   new("internal"),
				},
			},
		},
		{
			name: "required fields only",
			model: aiAgentModel{
				Goal: new("Answer support questions"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			object, diags := common.FromModel(t.Context(), modelType, tt.model)
			if diags.HasError() {
				t.Fatalf("FromModel returned errors: %v", diags)
			}

			var got aiAgentModel
			if diags := common.ToModel(t.Context(), object, &got); diags.HasError() {
				t.Fatalf("ToModel returned errors: %v", diags)
			}

			if !reflect.DeepEqual(got, tt.model) {
				t.Errorf("Round-trip model = %+v, want %+v", got, tt.model)
			}
		})
	}
}
