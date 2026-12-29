/*
Copyright 2026 The Crossplane Authors.
*/

package config

import (
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

const (
	testCluster       = "Cluster"
	testNamespaced    = "Namespaced"
	testSyncAuthToken = "sync_auth_token"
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

// TestHooksAreWired checks that the hand-written hooks reach the resource
// configurations of both scopes. The hooks have tests of their own, but those
// call them directly and would still pass with a hook left unregistered.
func TestHooksAreWired(t *testing.T) {
	cases := map[string]struct {
		get                      func() *ujconfig.Provider
		serviceAccountKeySecrets bool
	}{
		"ClusterRuntime":       {get: func() *ujconfig.Provider { return GetProvider(false) }},
		"ClusterGeneration":    {get: func() *ujconfig.Provider { return GetProvider(true) }},
		"NamespacedRuntime":    {get: func() *ujconfig.Provider { return GetProviderNamespaced(false) }, serviceAccountKeySecrets: true},
		"NamespacedGeneration": {get: func() *ujconfig.Provider { return GetProviderNamespaced(true) }, serviceAccountKeySecrets: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			p := tc.get()
			if p.Resources["castai_edge_location"].TerraformConfigurationInjector == nil {
				t.Error("castai_edge_location: the write-only credentials check is not registered")
			}
			if p.Resources["castai_rebalancing_schedule"].TerraformCustomDiff == nil {
				t.Error("castai_rebalancing_schedule: the executionConditions diff filter is not registered")
			}
			// The policy reference resolver and persistExternalName.
			if got := len(p.Resources["castai_workload_scaling_policy_order"].InitializerFns); got != 2 {
				t.Errorf("castai_workload_scaling_policy_order: want 2 initializers, got %d", got)
			}
			for name, r := range p.Resources {
				if len(r.InitializerFns) == 0 {
					t.Errorf("%s: the external name initializer is not registered", name)
				}
			}
			// The cluster-scoped kind keeps the token in its status, see
			// config/namespaced/serviceaccountkey.
			if got := p.Resources["castai_service_account_key"].TerraformResource.Schema["token"].Sensitive; got != tc.serviceAccountKeySecrets {
				t.Errorf("castai_service_account_key: token sensitive=%t, want %t", got, tc.serviceAccountKeySecrets)
			}
		})
	}
}

// TestRuntimeResourcesCanBeCalled checks that the runtime configuration holds
// the compiled-in resources with their CRUD functions, not the schema-only
// resources the generator builds from config/schema.json.
func TestRuntimeResourcesCanBeCalled(t *testing.T) {
	for name, p := range map[string]*ujconfig.Provider{testCluster: GetProvider(false), testNamespaced: GetProviderNamespaced(false)} {
		t.Run(name, func(t *testing.T) {
			for name, r := range p.Resources {
				if IsFrameworkResource(name) {
					continue
				}
				tr := r.TerraformResource
				if tr.CreateContext == nil && tr.CreateWithoutTimeout == nil && tr.Create == nil { //nolint:staticcheck // any of them will do
					t.Errorf("%s: the runtime resource has no create function", name)
				}
			}
		})
	}
}
