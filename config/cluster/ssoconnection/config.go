package ssoconnation

import (
	"context"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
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
		// optional and not ForceNew; lockOrganizationID only allows setting
		// it while it is empty.
		if s, ok := r.TerraformResource.Schema["organization_id"]; ok {
			s.Required = false
			s.Optional = true
			s.ForceNew = false
		}
		r.TerraformCustomDiff = lockOrganizationID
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
		rejectBlockInvitationsWithoutOrganizationID(r)
		keepTXTRecordInStatus(r)
		r.Sensitive.AdditionalConnectionDetailsFn = publishSyncAuthToken
	})
}

// lockOrganizationID marks a change to an organization_id that is already set
// as ForceNew, so Upjet rejects the update. A connection can't move to another
// org, and its settings would go to the new one. Upjet only checks this on
// update, so deleting is never blocked.
func lockOrganizationID(diff *terraform.InstanceDiff, _ *terraform.InstanceState, _ *terraform.ResourceConfig) (*terraform.InstanceDiff, error) {
	if diff == nil {
		return nil, nil
	}
	if ad, ok := diff.Attributes["organization_id"]; ok && ad != nil && ad.Old != "" && ad.New != ad.Old {
		ad.RequiresNew = true
	}
	return diff, nil
}

// rejectBlockInvitationsWithoutOrganizationID rejects creating a connection
// with block_invitations but no organization_id. Upstream Create then only
// warns and never sends the setting, so the resource would go Ready showing a
// value that was never applied. The check wraps Create instead of using the
// custom diff because Upjet also runs the diff while deleting: an error there
// would keep the finalizer on a connection that was never created. Upstream
// Update already returns an error.
func rejectBlockInvitationsWithoutOrganizationID(r *config.Resource) {
	create := r.TerraformResource.CreateContext
	if create == nil {
		return
	}
	r.TerraformResource.CreateContext = func(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
		org, _ := d.Get("organization_id").(string)
		raw := d.GetRawConfig()
		if org == "" && !raw.IsNull() && !raw.GetAttr("block_invitations").IsNull() {
			return diag.Errorf("blockInvitations requires organizationId: without it the setting is never sent to Cast AI. Set organizationId or remove blockInvitations")
		}
		return create(ctx, d, meta)
	}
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

// publishSyncAuthToken adds the sync auth token to the connection details only
// while the Terraform state still holds one. Cast AI issues the token once,
// when synchronization is turned on, and never returns it again, so after a
// provider restart the state (which Upjet rebuilds from status.atProvider) has
// an empty token. Publishing that empty value would overwrite the token in
// the connection secret: the publisher applies connection details as a JSON
// merge patch, so an absent key keeps the stored value. The token is therefore
// not part of the generated connection details mapping (its attribute is
// dropped from the code-generation schema in config/provider.go) and is
// published from here only when it is present.
func publishSyncAuthToken(attr map[string]any) (map[string][]byte, error) {
	token, ok := attr["sync_auth_token"].(string)
	if !ok || token == "" {
		return nil, nil
	}
	return map[string][]byte{"attribute.sync_auth_token": []byte(token)}, nil
}
