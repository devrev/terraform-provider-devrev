/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package devrev

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

func exactlyOneOfSiblings(siblings []string, self string) validator.Object {
	paths := make([]path.Expression, 0, len(siblings)-1)
	for _, sibling := range siblings {
		if sibling == self {
			continue
		}
		paths = append(paths, path.MatchRelative().AtParent().AtName(sibling))
	}
	return objectvalidator.ExactlyOneOf(paths...)
}
