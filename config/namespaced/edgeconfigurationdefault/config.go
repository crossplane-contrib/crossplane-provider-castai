package edgeconfigurationdefault

import (
	"github.com/crossplane/upjet/v2/pkg/config"
)

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("castai_edge_configuration_default", func(r *config.Resource) {
		r.ShortGroup = ""
		r.Kind = "EdgeConfigurationDefault"
		r.References = config.References{
			"cluster_id": {
				Type: "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced/castai/v1alpha1.OmniCluster",
			},
			"edge_location_id": {
				Type: "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced/castai/v1alpha1.EdgeLocation",
			},
			"configuration_id": {
				Type: "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced/castai/v1alpha1.EdgeConfiguration",
			},
		}
	})
}
