/*
Copyright 2026 The Crossplane Authors.
*/

package config

import (
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// TestV930CompatibilityOverrides pins the overrides that keep resources
// created before the v9.30.0 Terraform provider bump reconciling unchanged,
// in both scopes and for both the generator and the runtime configuration.
func TestV930CompatibilityOverrides(t *testing.T) {
	cases := map[string]func() *ujconfig.Provider{
		"ClusterRuntime":       func() *ujconfig.Provider { return GetProvider(false) },
		"ClusterGeneration":    func() *ujconfig.Provider { return GetProvider(true) },
		"NamespacedRuntime":    func() *ujconfig.Provider { return GetProviderNamespaced(false) },
		"NamespacedGeneration": func() *ujconfig.Provider { return GetProviderNamespaced(true) },
	}
	for name, get := range cases {
		t.Run(name, func(t *testing.T) {
			p := get()

			// See config/{cluster,namespaced}/ssoconnection.
			sso := p.Resources["castai_sso_connection"].TerraformResource.Schema
			if s := sso["organization_id"]; s == nil {
				t.Error("castai_sso_connection: no organization_id")
			} else if s.Required || !s.Optional || s.ForceNew {
				t.Errorf("castai_sso_connection: organization_id required=%t optional=%t forceNew=%t, want false, true, false",
					s.Required, s.Optional, s.ForceNew)
			}
			edv, ok := sso["email_domain_validation"].Elem.(*schema.Resource)
			if !ok {
				t.Fatal("castai_sso_connection: email_domain_validation has no nested schema")
			}
			for _, f := range []string{"txt_record_name", "txt_record_value"} {
				if s := edv.Schema[f]; s == nil || s.Sensitive {
					t.Errorf("castai_sso_connection: email_domain_validation.%s is sensitive, want it kept in status", f)
				}
			}

			// See config/omniconv.
			omni := p.Resources["castai_omni_cluster"]
			translated := false
			for _, c := range omni.TerraformConversions {
				in := map[string]any{"status": map[string]any{"provisioning_mode": "OMNI_AGENT"}}
				out, err := c.Convert(in, omni, ujconfig.ToTerraform)
				if err != nil {
					continue
				}
				if st, ok := out["status"].(map[string]any); ok && st["provisioning_mode"] == "VIRTUALNODE" {
					translated = true
				}
			}
			if !translated {
				t.Error("castai_omni_cluster: legacy provisioning_mode values are not translated")
			}
		})
	}
}
