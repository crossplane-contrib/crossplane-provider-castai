package config

import (
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func ssoCustomDiffs(t *testing.T) map[string]ujconfig.CustomDiff {
	t.Helper()
	out := map[string]ujconfig.CustomDiff{}
	for name, p := range map[string]*ujconfig.Provider{
		"Cluster":    GetProvider(false),
		"Namespaced": GetProviderNamespaced(false),
	} {
		fn := p.Resources["castai_sso_connection"].TerraformCustomDiff
		if fn == nil {
			t.Fatalf("%s: castai_sso_connection has no TerraformCustomDiff", name)
		}
		out[name] = fn
	}
	return out
}

// Upstream Create only warns when block_invitations is set without
// organization_id, so the resource went Ready while the setting was never
// sent. Creating it is rejected instead. Existing resources are never
// blocked, so they can still be deleted; upstream Update already errors.
func TestSSOConnectionBlockInvitationsNeedsOrganizationID(t *testing.T) {
	on, off := true, false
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
	for pname, fn := range ssoCustomDiffs(t) {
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

// Upjet doesn't recreate on ForceNew, it rejects the update. Changing or
// removing an organization_id that is already set is marked ForceNew so it
// gets rejected: the connection can't move to another org, and its settings
// would go to the new one. Setting it when empty stays allowed so older
// connections can add it.
func TestSSOConnectionOrganizationIDCanOnlyBeSetOnce(t *testing.T) {
	cases := map[string]struct {
		old, new     string
		wantForceNew bool
	}{
		"SetWhenEmpty": {old: "", new: "org-a"},
		"Changed":      {old: "org-a", new: "org-b", wantForceNew: true},
		"Removed":      {old: "org-a", new: "", wantForceNew: true},
	}
	for pname, fn := range ssoCustomDiffs(t) {
		for name, tc := range cases {
			t.Run(pname+"/"+name, func(t *testing.T) {
				diff := &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
					"organization_id": {Old: tc.old, New: tc.new},
				}}
				out, err := fn(diff, &terraform.InstanceState{ID: "abc"}, terraform.NewResourceConfigRaw(map[string]any{"name": "my-sso"}))
				if err != nil {
					t.Fatal(err)
				}
				if got := out.Attributes["organization_id"].RequiresNew; got != tc.wantForceNew {
					t.Errorf("RequiresNew: got %t, want %t", got, tc.wantForceNew)
				}
			})
		}
	}
}
