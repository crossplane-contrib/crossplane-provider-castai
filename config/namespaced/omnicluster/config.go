package omnicluster

import (
	"github.com/crossplane/upjet/v2/pkg/config"

	"github.com/crossplane-contrib/crossplane-provider-castai/config/omniconv"
)

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("castai_omni_cluster", func(r *config.Resource) {
		r.ShortGroup = ""
		r.Kind = "OmniCluster"
		// castai_omni_cluster uses the Terraform Plugin Framework with
		// nesting_mode=single blocks that must be serialized as objects.
		r.AddSingletonListConversion("status", "status")
		// v9.30.0 renamed provisioning_mode values; keep the old ones working.
		r.TerraformConversions = append(r.TerraformConversions, omniconv.New())
	})
}
