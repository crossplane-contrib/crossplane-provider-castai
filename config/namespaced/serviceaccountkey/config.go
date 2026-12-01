package serviceaccountkey

import (
	"github.com/crossplane/upjet/v2/pkg/config"
)

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("castai_service_account_key", func(r *config.Resource) {
		r.ShortGroup = ""
		r.Kind = "ServiceAccountKey"
		// The token is a live CAST AI API key, but the upstream provider does
		// not mark it sensitive, so Upjet would put it in status.atProvider
		// where anyone who may read the resource sees it. Here it goes to the
		// connection secret instead, as attribute.token. The cluster-scoped
		// kind keeps it in the status as in v0.44.0: the API returns the token
		// only when the key is created, so moving it would lose the token of
		// every existing key.
		if s, ok := r.TerraformResource.Schema["token"]; ok {
			s.Sensitive = true
		}
	})
}
