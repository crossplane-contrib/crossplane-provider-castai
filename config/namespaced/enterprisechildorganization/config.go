package enterprisechildorganization

import (
	"github.com/crossplane/upjet/v2/pkg/config"
)

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("castai_enterprise_child_organization", func(r *config.Resource) {
		r.ShortGroup = ""
		r.Kind = "EnterpriseChildOrganization"
	})
}
