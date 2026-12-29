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

func TestWorkflowModelRoundTrip(t *testing.T) {
	modelType := workflowSchema.Type().(types.ObjectType).AttributeTypes()
	tests := []struct {
		name  string
		model workflowModel
	}{
		{
			name: "populated",
			model: workflowModel{
				Description:      new("Routes incoming requests"),
				ID:               new("don:integration:dvrv-us-1:devo/test:workflow/1"),
				Labels:           []string{"routing", "support"},
				ServiceAccountID: new("don:identity:dvrv-us-1:devo/test:sysu/1"),
				SpaceID:          new("don:core:dvrv-us-1:devo/test:space/1"),
				Tags: []tagWithValueModel{
					{
						TagID: new("don:core:dvrv-us-1:devo/test:tag/1"),
						Value: new("support"),
					},
					{
						TagID: new("don:core:dvrv-us-1:devo/test:tag/2"),
					},
				},
				Tier:              new(int32(2)),
				Title:             new("Request Router"),
				WorkflowVersionID: new("don:integration:dvrv-us-1:devo/test:workflow/1:workflow_version/1.1"),
			},
		},
		{
			name: "required fields only",
			model: workflowModel{
				Title: new("Request Router"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			object, diags := common.FromModel(t.Context(), modelType, tt.model)
			if diags.HasError() {
				t.Fatalf("FromModel returned errors: %v", diags)
			}

			var got workflowModel
			if diags := common.ToModel(t.Context(), object, &got); diags.HasError() {
				t.Fatalf("ToModel returned errors: %v", diags)
			}

			if !reflect.DeepEqual(got, tt.model) {
				t.Errorf("Round-trip model = %+v, want %+v", got, tt.model)
			}
		})
	}
}
