package ssoconnation

import (
	"errors"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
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
		r.TerraformCustomDiff = rejectBlockInvitationsWithoutOrganizationID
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
		keepTXTRecordInStatus(r)
	})
}

// rejectBlockInvitationsWithoutOrganizationID rejects creating a connection
// with block_invitations but no organization_id. Making organization_id
// optional allows that, and upstream Create then only warns and never sends
// the setting, so the resource would go Ready showing a value that was never
// applied. Existing resources are not blocked, so they can always be deleted,
// and upstream Update already returns an error.
func rejectBlockInvitationsWithoutOrganizationID(diff *terraform.InstanceDiff, state *terraform.InstanceState, cfg *terraform.ResourceConfig) (*terraform.InstanceDiff, error) {
	if (state != nil && state.ID != "") || cfg == nil {
		return diff, nil
	}
	if _, ok := cfg.Get("block_invitations"); !ok {
		return diff, nil
	}
	if v, ok := cfg.Get("organization_id"); ok {
		if s, _ := v.(string); s != "" {
			return diff, nil
		}
	}
	return nil, errors.New("blockInvitations requires organizationId: without it the setting is never sent to Cast AI. Set organizationId or remove blockInvitations")
}

// keepTXTRecordInStatus undoes upstream's sensitive flag on the TXT record.
// The API returns it only once and Read keeps it from the previous state.
// Upjet rebuilds that state from status.atProvider, not from the connection
// secret, so in the secret the record is lost on restart and the next update
// issues a new one that no longer matches DNS. It is published in public DNS
// anyway, so keep it in status.
func keepTXTRecordInStatus(r *config.Resource) {
	s, ok := r.TerraformResource.Schema["email_domain_validation"]
	if !ok {
		return
	}
	res, ok := s.Elem.(*schema.Resource)
	if !ok {
		return
	}
	for _, f := range []string{"txt_record_name", "txt_record_value"} {
		if fs, ok := res.Schema[f]; ok {
			fs.Sensitive = false
		}
	}
}
