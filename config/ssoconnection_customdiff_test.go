package config

import (
	"strings"
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func ssoResources(t *testing.T) map[string]*ujconfig.Resource {
	t.Helper()
	out := map[string]*ujconfig.Resource{}
	for name, p := range map[string]*ujconfig.Provider{
		testCluster:    GetProvider(false),
		testNamespaced: GetProviderNamespaced(false),
	} {
		r := p.Resources["castai_sso_connection"]
		if r.TerraformCustomDiff == nil {
			t.Fatalf("%s: castai_sso_connection has no TerraformCustomDiff", name)
		}
		out[name] = r
	}
	return out
}

// createSSO runs the diff and Create the way Upjet does for a new object. It
// returns the Create error, or reachedUpstream if our check let it through:
// upstream Create panics on the nil meta before it can call the API.
func createSSO(t *testing.T, r *ujconfig.Resource, params map[string]any) (errMsg string, reachedUpstream bool) {
	t.Helper()
	raw, err := schema.JSONMapToStateValue(params, r.TerraformResource.CoreConfigSchema())
	if err != nil {
		t.Fatal(err)
	}
	state := &terraform.InstanceState{RawConfig: raw, RawPlan: raw}
	cfg := terraform.NewResourceConfigRaw(params)
	diff, err := schema.InternalMap(r.TerraformResource.Schema).Diff(t.Context(), state, cfg, r.TerraformResource.CustomizeDiff, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	// Observe runs this too, also while deleting, so it must never error.
	if diff, err = r.TerraformCustomDiff(diff, state, cfg); err != nil {
		t.Fatalf("custom diff must not error, it would block deletion: %v", err)
	}
	diff.RawConfig = raw

	defer func() {
		if recover() != nil {
			reachedUpstream = true
		}
	}()
	_, diags := r.TerraformResource.Apply(t.Context(), state, diff, nil)
	if diags.HasError() {
		errMsg = diags[0].Summary
	}
	return errMsg, false
}

// Upstream Create only warns when block_invitations is set without
// organization_id, so the resource went Ready while the setting was never
// sent. Creating it is rejected instead. The rejected object can still be
// deleted, because the check only runs in Create.
func TestSSOConnectionBlockInvitationsNeedsOrganizationID(t *testing.T) {
	on, off := true, false
	cases := map[string]struct {
		block   *bool
		org     string
		wantErr bool
	}{
		"TrueWithoutOrg":  {block: &on, wantErr: true},
		"FalseWithoutOrg": {block: &off, wantErr: true},
		"WithOrg":         {block: &on, org: "org-1"},
		"WithoutBlock":    {},
	}
	for pname, r := range ssoResources(t) {
		for name, tc := range cases {
			t.Run(pname+"/"+name, func(t *testing.T) {
				params := map[string]any{"name": "my-sso", "email_domain": "example.com", "okta": []any{map[string]any{"client_id": "test"}}}
				if tc.block != nil {
					params["block_invitations"] = *tc.block
				}
				if tc.org != "" {
					params["organization_id"] = tc.org
				}
				errMsg, reached := createSSO(t, r, params)
				if got := strings.Contains(errMsg, "blockInvitations requires organizationId"); got != tc.wantErr {
					t.Errorf("got error %q, want rejected=%t", errMsg, tc.wantErr)
				}
				if reached == tc.wantErr {
					t.Errorf("reached upstream Create: got %t, want %t", reached, !tc.wantErr)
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
	for pname, r := range ssoResources(t) {
		for name, tc := range cases {
			t.Run(pname+"/"+name, func(t *testing.T) {
				diff := &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
					"organization_id": {Old: tc.old, New: tc.new},
				}}
				out, err := r.TerraformCustomDiff(diff, &terraform.InstanceState{ID: "abc"}, terraform.NewResourceConfigRaw(map[string]any{"name": "my-sso"}))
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
