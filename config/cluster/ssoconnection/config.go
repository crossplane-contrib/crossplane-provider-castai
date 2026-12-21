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
		// schema.json flattens this computed list to list(object), which drops
		// per-field sensitivity. Restore what upstream marks sensitive.
		if s, ok := r.TerraformResource.Schema["email_domain_validation"]; ok {
			if res, ok := s.Elem.(*schema.Resource); ok {
				for _, f := range []string{"txt_record_name", "txt_record_value"} {
					if fs, ok := res.Schema[f]; ok {
						fs.Sensitive = true
					}
				}
			}
		}
	})
}
