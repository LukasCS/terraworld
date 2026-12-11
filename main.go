// Command terraform-provider-terraworld is a Terraform provider that builds a voxel world.
package main

import (
	"context"
	"flag"
	"log"

	"github.com/LukasCS/terraworld/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

var version = "dev"

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "run the provider with support for debuggers")
	flag.Parse()
	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/lukascs/terraworld",
		Debug:   debug,
	})
	if err != nil {
		log.Fatal(err)
	}
}
