package nodeconfiguration

import (
	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("castai_node_configuration", func(r *config.Resource) {
		r.ShortGroup = ""
		r.Kind = "NodeConfiguration"
		r.References = config.References{
			"cluster_id": {
				Type: "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced/castai/v1alpha1.EksClusterId",
			},
		}
		r.LateInitializer = config.LateInitializer{
			IgnoredFields: []string{"eks"},
		}
		r.TerraformCustomDiff = ignoreOmittedGKEFields
	})
}

// ignoreOmittedGKEFields drops the diff for GKE fields that aren't in the spec.
// The SDK reads a missing bool as false, so a true value in Cast AI shows up as
// a change. Upstream doesn't send missing fields, so that update can't resolve
// the diff and would repeat on every reconcile.
func ignoreOmittedGKEFields(diff *terraform.InstanceDiff, _ *terraform.InstanceState, cfg *terraform.ResourceConfig) (*terraform.InstanceDiff, error) {
	if diff == nil {
		return nil, nil
	}
	for _, key := range []string{"gke.0.secure_boot", "gke.0.enable_private_nodes"} {
		if v, ok := cfg.Get(key); !ok || v == nil {
			delete(diff.Attributes, key)
		}
	}
	return diff, nil
}
