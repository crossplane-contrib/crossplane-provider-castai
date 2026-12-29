package config

import (
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	tjresource "github.com/crossplane/upjet/v2/pkg/resource"

	clusterv1alpha1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/cluster/castai/v1alpha1"
	namespacedv1alpha1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced/castai/v1alpha1"
)

// Cast AI returns the sync auth token only once. After a provider restart the
// token in the state is empty. Publishing that empty value would overwrite the
// token in the connection secret.
func TestSSOConnectionEmptySyncAuthTokenIsNotPublished(t *testing.T) {
	const key = "attribute.sync_auth_token"
	scopes := map[string]struct {
		mr tjresource.Terraformed
		p  *ujconfig.Provider
	}{
		testCluster:    {mr: &clusterv1alpha1.SSOConnection{}, p: GetProvider(false)},
		testNamespaced: {mr: &namespacedv1alpha1.SSOConnection{}, p: GetProviderNamespaced(false)},
	}
	for name, s := range scopes {
		for _, token := range []string{"", "token-1"} {
			t.Run(name+"/token="+token, func(t *testing.T) {
				conn, err := tjresource.GetConnectionDetails(map[string]any{testSyncAuthToken: token}, s.mr, s.p.Resources["castai_sso_connection"])
				if err != nil {
					t.Fatal(err)
				}
				got, ok := conn[key]
				if ok != (token != "") || string(got) != token {
					t.Errorf("%s: published=%t value=%q, want published=%t value=%q", key, ok, got, token != "", token)
				}
			})
		}
	}
}

// The generated connection details mapping must not carry the sync auth
// token, so Upjet cannot publish an empty token over the one stored in the
// connection secret. The attribute is dropped from the code-generation schema
// in provider.go; this fails if a regeneration brings the mapping entry back,
// for example because that drop was removed. The hand-applied mapping in
// zz_ssoconnection_terraformed.go matches what the fixed generator produces.
func TestSSOConnectionSyncAuthTokenIsNotInConnectionDetailsMapping(t *testing.T) {
	for name, mr := range map[string]tjresource.Terraformed{
		testCluster:    &clusterv1alpha1.SSOConnection{},
		testNamespaced: &namespacedv1alpha1.SSOConnection{},
	} {
		if _, ok := mr.GetConnectionDetailsMapping()[testSyncAuthToken]; ok {
			t.Errorf("%s: sync_auth_token is in the connection details mapping, want it left out", name)
		}
	}
}

// The code-generation schema must not see the sync auth token (that is what
// keeps it out of the generated mapping), while the reconciliation schema,
// which is the provider's own Go schema, must keep it so upstream Create and
// Read are unaffected.
func TestSSOConnectionSyncAuthTokenOnlyExistsAtRuntime(t *testing.T) {
	for name, p := range map[string]*ujconfig.Provider{
		"Generation": GetProvider(true),
		"Runtime":    GetProvider(false),
	} {
		s, ok := p.Resources["castai_sso_connection"].TerraformResource.Schema[testSyncAuthToken]
		switch name {
		case "Generation":
			if ok {
				t.Errorf("Generation: sync_auth_token is in the code-generation schema, want it dropped")
			}
		case "Runtime":
			if !ok {
				t.Fatal("Runtime: sync_auth_token is missing from the reconciliation schema")
			}
			if !s.Computed || !s.Sensitive {
				t.Errorf("Runtime: sync_auth_token computed=%t sensitive=%t, want both true", s.Computed, s.Sensitive)
			}
		}
	}
}
