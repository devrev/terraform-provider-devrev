//go:build generate

/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package tools

import _ "github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs"

// Generate documentation.
//go:generate go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs generate --provider-dir .. -provider-name devrev
