package ssoconnation

import (
	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("castai_sso_connection", func(r *config.Resource) {
		r.ShortGroup = ""
		r.Kind = "SSOConnection"
		// organization_id is new in v9.30.0 and Required+ForceNew upstream.
		// Connections created before it have none, and Crossplane applies
		// changes without a plan to review, so ForceNew would silently recreate
		// them once it is set. Keep it optional and updatable in place.
		if s, ok := r.TerraformResource.Schema["organization_id"]; ok {
			s.Required = false
			s.Optional = true
			s.ForceNew = false
		}
		r.LateInitializer = config.LateInitializer{
			IgnoredFields: []string{
				// block_invitations mirrors an org-wide setting. Upstream resets it
				// to false on delete whenever it is in the config, and Upjet builds
				// the config from the spec. If it were late-initialized, deleting
				// the SSOConnection would turn off invitation blocking for the
				// whole organization even though the user never set it.
				"block_invitations",
				// The API reports the default role even when it was set in the
				// console. Copying it into the spec would revert later console
				// changes.
				"default_role_id",
			},
		}
		// Upstream marks the TXT record sensitive, but the API returns it only
		// once and Read keeps it from the previous state. Upjet rebuilds that
		// state from status.atProvider, not from the connection secret, so in
		// the secret the record is lost on restart and the next update issues a
		// new one that no longer matches DNS. It is published in public DNS
		// anyway, so keep it in status.
		if s, ok := r.TerraformResource.Schema["email_domain_validation"]; ok {
			if res, ok := s.Elem.(*schema.Resource); ok {
				for _, f := range []string{"txt_record_name", "txt_record_value"} {
					if fs, ok := res.Schema[f]; ok {
						fs.Sensitive = false
					}
				}
			}
		}
	})
}
