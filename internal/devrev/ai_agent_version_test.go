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

func TestAIAgentVersionModelRoundTrip(t *testing.T) {
	modelType := aiAgentVersionSchema.Type().(types.ObjectType).AttributeTypes()
	tests := []struct {
		name  string
		model aiAgentVersionModel
	}{
		{
			name: "populated",
			model: aiAgentVersionModel{
				AiAgentID: new("don:core:dvrv-us-1:devo/test:ai_agent/1"),
				ID:        new("don:core:dvrv-us-1:devo/test:ai_agent/1:ai_agent_version/1.1"),
			},
		},
		{
			name: "empty",
			model: aiAgentVersionModel{
				AiAgentID: new("don:core:dvrv-us-1:devo/test:ai_agent/1"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			object, diags := common.FromModel(t.Context(), modelType, tt.model)
			if diags.HasError() {
				t.Fatalf("FromModel returned errors: %v", diags)
			}

			var got aiAgentVersionModel
			if diags := common.ToModel(t.Context(), object, &got); diags.HasError() {
				t.Fatalf("ToModel returned errors: %v", diags)
			}

			if !reflect.DeepEqual(got, tt.model) {
				t.Errorf("Round-trip model = %+v, want %+v", got, tt.model)
			}
		})
	}
}
