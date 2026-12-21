/*
Copyright 2026 The Crossplane Authors.
*/

package config

import (
	"context"
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

// TestEmptyExternalNameUsesNonExistentUUID pins the GetIDFn workaround for
// Plugin Framework resources whose API answers 400 for an empty id. Before the
// first create, Upjet reads the resource using the external name as its id,
// and only a 404 lets Terraform go on to create it.
func TestEmptyExternalNameUsesNonExistentUUID(t *testing.T) {
	const nonExistent = "00000000-0000-0000-0000-000000000000"
	const existing = "a45ad8b0-dc1b-4f55-a3b2-e2396047b41e"
	cases := map[string]func() *ujconfig.Provider{
		"ClusterRuntime":       func() *ujconfig.Provider { return GetProvider(false) },
		"ClusterGeneration":    func() *ujconfig.Provider { return GetProvider(true) },
		"NamespacedRuntime":    func() *ujconfig.Provider { return GetProviderNamespaced(false) },
		"NamespacedGeneration": func() *ujconfig.Provider { return GetProviderNamespaced(true) },
	}
	resources := []string{
		"castai_commitment",
		"castai_edge_configuration",
		"castai_edge_location",
		"castai_omni_cluster",
	}
	for name, get := range cases {
		t.Run(name, func(t *testing.T) {
			p := get()
			for _, res := range resources {
				r, ok := p.Resources[res]
				if !ok {
					t.Errorf("%s: not configured", res)
					continue
				}
				fn := r.ExternalName.GetIDFn
				if fn == nil {
					t.Errorf("%s: no GetIDFn", res)
					continue
				}
				for in, want := range map[string]string{"": nonExistent, existing: existing} {
					got, err := fn(context.Background(), in, nil, nil)
					if err != nil {
						t.Errorf("%s: GetIDFn(%q): %v", res, in, err)
						continue
					}
					if got != want {
						t.Errorf("%s: GetIDFn(%q) = %q, want %q", res, in, got, want)
					}
				}
			}
		})
	}
}
