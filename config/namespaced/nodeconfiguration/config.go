package nodeconfiguration

import (
	"github.com/crossplane/upjet/v2/pkg/config"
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
	})
}
