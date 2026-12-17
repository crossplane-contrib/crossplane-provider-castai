package config

import (
	"encoding/json"
	"testing"
)

// TestEveryTerraformResourceIsConfigured compares the resources in
// config/schema.json with ExternalNameConfigs. Upjet only generates the
// resources listed there and says nothing about the others, so a resource
// added by a new version of the CAST AI Terraform provider would be left out
// unnoticed.
func TestEveryTerraformResourceIsConfigured(t *testing.T) {
	var s struct {
		Providers map[string]struct {
			Resources map[string]json.RawMessage `json:"resource_schemas"`
		} `json:"provider_schemas"`
	}
	if err := json.Unmarshal([]byte(providerSchema), &s); err != nil {
		t.Fatalf("cannot parse config/schema.json: %v", err)
	}

	upstream := map[string]struct{}{}
	for _, p := range s.Providers {
		for name := range p.Resources {
			upstream[name] = struct{}{}
		}
	}
	if len(upstream) == 0 {
		t.Fatal("config/schema.json has no resources")
	}

	for name := range upstream {
		if _, ok := ExternalNameConfigs[name]; !ok {
			t.Errorf("%s is in the Terraform provider but not in ExternalNameConfigs, so it is not generated", name)
		}
	}
	for name := range ExternalNameConfigs {
		if _, ok := upstream[name]; !ok {
			t.Errorf("%s is in ExternalNameConfigs but no longer in the Terraform provider", name)
		}
	}
}
