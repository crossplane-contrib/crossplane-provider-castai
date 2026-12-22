package serviceaccountkey

import (
	"github.com/crossplane/upjet/v2/pkg/config"
)

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("castai_service_account_key", func(r *config.Resource) {
		r.ShortGroup = ""
		r.Kind = "ServiceAccountKey"
		// The token is a live CAST AI API key, so it goes to the connection
		// secret as attribute.token. Upstream marks it sensitive since v9.29.0;
		// this stays explicit so the namespaced kind never exposes it in status,
		// whatever the cluster-scoped kind does.
		if s, ok := r.TerraformResource.Schema["token"]; ok {
			s.Sensitive = true
		}
	})
}
