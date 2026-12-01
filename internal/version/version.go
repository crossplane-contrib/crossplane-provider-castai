/*
Copyright 2026 The Crossplane Authors.
*/

// Package version contains the versions this provider is built from.
package version

var (
	// Version is the version of this provider. It is set at build time with
	// the -X linker flag.
	Version = "0.0.0"

	// TerraformProviderVersion is the release of the CAST AI Terraform
	// provider that is compiled into this binary. It is set at build time with
	// the -X linker flag and is reported to the CAST AI API in the user agent,
	// the same way the Terraform provider binary reports its own version.
	TerraformProviderVersion = "dev"
)
