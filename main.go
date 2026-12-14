// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package main

import (
	"context"
	"flag"
	"log"
	"os"

	"github.com/G-Core/terraform-provider-gcore/internal"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

var (
	version string = "dev"
)

func main() {
	// The provider does not use these variables. Clear them so that the API client does not either.
	os.Unsetenv("GCORE_CLOUD_PROJECT_ID")
	os.Unsetenv("GCORE_CLOUD_REGION_ID")

	var debug bool

	flag.BoolVar(&debug, "debug", false, "set to true to run the provider with support for debuggers like delve")
	flag.Parse()

	opts := providerserver.ServeOpts{
		Address: "registry.terraform.io/G-Core/gcore",
		Debug:   debug,
	}

	err := providerserver.Serve(context.Background(), internal.NewProvider(version), opts)

	if err != nil {
		log.Fatal(err.Error())
	}
}
