package autoscalerpolicies

import (
	"github.com/crossplane/upjet/v2/pkg/config"
)

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("castai_autoscaler_policies", func(r *config.Resource) {
		r.ShortGroup = ""
		r.Kind = "AutoScalerPolicies"
		r.References = config.References{
			"cluster_id": {
				Type: "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced/castai/v1alpha1.EksClusterId",
			},
		}
	})
}
