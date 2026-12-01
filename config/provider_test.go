/*
Copyright 2026 The Crossplane Authors.
*/

package config

import (
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

// TestGetProvider builds every provider configuration the generator and the
// provider binary use. NewProvider panics when a resource is routed to the
// wrong Terraform plugin flavor, for example when the upstream provider moves
// a resource from the Plugin SDK v2 to the Plugin Framework and
// frameworkResources is not updated. Building the runtime configuration here
// catches that before the provider is deployed.
func TestGetProvider(t *testing.T) {
	cases := map[string]func() *ujconfig.Provider{
		"ClusterRuntime":       func() *ujconfig.Provider { return GetProvider(false) },
		"ClusterGeneration":    func() *ujconfig.Provider { return GetProvider(true) },
		"NamespacedRuntime":    func() *ujconfig.Provider { return GetProviderNamespaced(false) },
		"NamespacedGeneration": func() *ujconfig.Provider { return GetProviderNamespaced(true) },
	}
	for name, get := range cases {
		t.Run(name, func(t *testing.T) {
			p := get()
			if got, want := len(p.Resources), len(ExternalNameConfigs); got != want {
				t.Fatalf("configured resources: want %d, got %d", want, got)
			}
			for name, r := range p.Resources {
				fw := IsFrameworkResource(name)
				if r.ShouldUseTerraformPluginFrameworkClient() != fw || r.ShouldUseTerraformPluginSDKClient() == fw {
					t.Errorf("%s: framework=%t, but configured with framework client=%t, SDK client=%t",
						name, fw, r.ShouldUseTerraformPluginFrameworkClient(), r.ShouldUseTerraformPluginSDKClient())
				}
				if fw && r.TerraformPluginFrameworkResource == nil {
					t.Errorf("%s: no Terraform Plugin Framework resource", name)
				}
				if !fw && r.TerraformResource == nil {
					t.Errorf("%s: no Terraform Plugin SDK resource", name)
				}
			}
		})
	}
}
