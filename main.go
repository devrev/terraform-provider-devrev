/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/devrev/terraform-provider-devrev/internal/provider"
)

var (
	// Set by goreleaser.
	version string = "dev"
)

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "Whether to enable debug mode.")
	flag.Parse()

	if err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/devrev/devrev",
		Debug:   debug,
	}); err != nil {
		log.Fatalf("Provider failed: %v", err)
	}
}
