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
		// Connections created before it have none, and Upjet rejects any
		// change to a ForceNew field, so they could never add it. Keep it
		// optional and not ForceNew; ssoConnectionCustomDiff only allows
		// setting it while it is empty.
		if s, ok := r.TerraformResource.Schema["organization_id"]; ok {
			s.Required = false
			s.Optional = true
			s.ForceNew = false
		}
		r.TerraformCustomDiff = ssoConnectionCustomDiff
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

// ssoConnectionCustomDiff adds the checks that upstream gets from
// organization_id being Required and ForceNew.
func ssoConnectionCustomDiff(diff *terraform.InstanceDiff, state *terraform.InstanceState, cfg *terraform.ResourceConfig) (*terraform.InstanceDiff, error) {
	if state != nil && state.ID != "" {
		lockOrganizationID(diff)
		return diff, nil
	}
	return diff, rejectBlockInvitationsWithoutOrganizationID(cfg)
}

// lockOrganizationID marks a change to an organization_id that is already set
// as ForceNew, so Upjet rejects the update. A connection can't move to another
// org, and its settings would go to the new one. Upjet only checks this on
// update, so deleting is never blocked.
func lockOrganizationID(diff *terraform.InstanceDiff) {
	if diff == nil {
		return
	}
	if ad, ok := diff.Attributes["organization_id"]; ok && ad != nil && ad.Old != "" && ad.New != ad.Old {
		ad.RequiresNew = true
	}
}

// rejectBlockInvitationsWithoutOrganizationID rejects creating a connection
// with block_invitations but no organization_id. Upstream Create then only
// warns and never sends the setting, so the resource would go Ready showing a
// value that was never applied. It only runs on create, so deleting is never
// blocked, and upstream Update already returns an error.
func rejectBlockInvitationsWithoutOrganizationID(cfg *terraform.ResourceConfig) error {
	if cfg == nil {
		return nil
	}
	if _, ok := cfg.Get("block_invitations"); !ok {
		return nil
	}
	if v, ok := cfg.Get("organization_id"); ok {
		if s, _ := v.(string); s != "" {
			return nil
		}
	}
	return errors.New("blockInvitations requires organizationId: without it the setting is never sent to Cast AI. Set organizationId or remove blockInvitations")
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
