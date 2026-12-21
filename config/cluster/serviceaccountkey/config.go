package serviceaccountkey

import (
	"github.com/crossplane/upjet/v2/pkg/config"
)

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("castai_service_account_key", func(r *config.Resource) {
		r.ShortGroup = ""
		r.Kind = "ServiceAccountKey"
		// Upstream marks token sensitive since v9.29.0. The cluster-scoped kind
		// keeps it in status.atProvider until the planned breaking release: the
		// API returns the token only when the key is created, so moving it now
		// would lose the token of every existing key.
		if s, ok := r.TerraformResource.Schema["token"]; ok {
			s.Sensitive = false
		}
	})
}
