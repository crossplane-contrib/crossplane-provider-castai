package config

import (
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// Upstream Create only warns when block_invitations is set without
// organization_id, so the resource went Ready while the setting was never
// sent. Creating it is rejected instead. Existing resources are never
// blocked, so they can still be deleted; upstream Update already errors.
func TestSSOConnectionBlockInvitationsNeedsOrganizationID(t *testing.T) {
	on, off := true, false
	providers := map[string]func() *ujconfig.Provider{
		"Cluster":    func() *ujconfig.Provider { return GetProvider(false) },
		"Namespaced": func() *ujconfig.Provider { return GetProviderNamespaced(false) },
	}
	cases := map[string]struct {
		block    *bool
		org      string
		existing bool
		wantErr  bool
	}{
		"CreateTrueWithoutOrg":  {block: &on, wantErr: true},
		"CreateFalseWithoutOrg": {block: &off, wantErr: true},
		"CreateWithOrg":         {block: &on, org: "org-1"},
		"CreateWithoutBlock":    {},
		"ExistingNotBlocked":    {block: &on, existing: true},
	}
	for pname, get := range providers {
		fn := get().Resources["castai_sso_connection"].TerraformCustomDiff
		if fn == nil {
			t.Fatalf("%s: castai_sso_connection has no TerraformCustomDiff", pname)
		}
		for name, tc := range cases {
			t.Run(pname+"/"+name, func(t *testing.T) {
				cfg := map[string]any{"name": "my-sso"}
				if tc.block != nil {
					cfg["block_invitations"] = *tc.block
				}
				if tc.org != "" {
					cfg["organization_id"] = tc.org
				}
				var state *terraform.InstanceState
				if tc.existing {
					state = &terraform.InstanceState{ID: "abc"}
				}
				_, err := fn(&terraform.InstanceDiff{}, state, terraform.NewResourceConfigRaw(cfg))
				if (err != nil) != tc.wantErr {
					t.Errorf("got err=%v, want error=%t", err, tc.wantErr)
				}
			})
		}
	}
}
