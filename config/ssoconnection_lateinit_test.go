package config

import (
	"testing"

	clusterv1alpha1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/cluster/castai/v1alpha1"
	namespacedv1alpha1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced/castai/v1alpha1"
)

// The API reports block_invitations and default_role_id even when the user
// never set them. If they were late-initialized, deleting an SSOConnection
// would reset block_invitations for the whole organization, and console
// changes to the default role would be reverted. These tests fail if either
// entry is dropped from IgnoredFields in config/*/ssoconnection.
const ssoConnectionState = `{"name":"sso","organization_id":"org-1","block_invitations":true,"default_role_id":"role-1"}`

func TestSSOConnectionOrgSettingsAreNotLateInitialized(t *testing.T) {
	t.Run("Cluster", func(t *testing.T) {
		sc := &clusterv1alpha1.SSOConnection{}
		if _, err := sc.LateInitialize([]byte(ssoConnectionState)); err != nil {
			t.Fatal(err)
		}
		p := sc.Spec.ForProvider
		if p.Name == nil || *p.Name != "sso" {
			t.Errorf("name: want it late-initialized to %q, got %v", "sso", p.Name)
		}
		if p.BlockInvitations != nil {
			t.Errorf("blockInvitations: want it left out of the spec, got %v", *p.BlockInvitations)
		}
		if p.DefaultRoleID != nil {
			t.Errorf("defaultRoleId: want it left out of the spec, got %q", *p.DefaultRoleID)
		}
	})
	t.Run("Namespaced", func(t *testing.T) {
		sc := &namespacedv1alpha1.SSOConnection{}
		if _, err := sc.LateInitialize([]byte(ssoConnectionState)); err != nil {
			t.Fatal(err)
		}
		p := sc.Spec.ForProvider
		if p.Name == nil || *p.Name != "sso" {
			t.Errorf("name: want it late-initialized to %q, got %v", "sso", p.Name)
		}
		if p.BlockInvitations != nil {
			t.Errorf("blockInvitations: want it left out of the spec, got %v", *p.BlockInvitations)
		}
		if p.DefaultRoleID != nil {
			t.Errorf("defaultRoleId: want it left out of the spec, got %q", *p.DefaultRoleID)
		}
	})
}

func TestSSOConnectionOrgSettingsSetByUserAreKept(t *testing.T) {
	block := false
	role := "role-2"
	t.Run("Cluster", func(t *testing.T) {
		sc := &clusterv1alpha1.SSOConnection{}
		sc.Spec.ForProvider.BlockInvitations = &block
		sc.Spec.ForProvider.DefaultRoleID = &role
		if _, err := sc.LateInitialize([]byte(ssoConnectionState)); err != nil {
			t.Fatal(err)
		}
		p := sc.Spec.ForProvider
		if p.BlockInvitations == nil || *p.BlockInvitations {
			t.Errorf("blockInvitations: want false kept, got %v", p.BlockInvitations)
		}
		if p.DefaultRoleID == nil || *p.DefaultRoleID != role {
			t.Errorf("defaultRoleId: want %q kept, got %v", role, p.DefaultRoleID)
		}
	})
	t.Run("Namespaced", func(t *testing.T) {
		sc := &namespacedv1alpha1.SSOConnection{}
		sc.Spec.ForProvider.BlockInvitations = &block
		sc.Spec.ForProvider.DefaultRoleID = &role
		if _, err := sc.LateInitialize([]byte(ssoConnectionState)); err != nil {
			t.Fatal(err)
		}
		p := sc.Spec.ForProvider
		if p.BlockInvitations == nil || *p.BlockInvitations {
			t.Errorf("blockInvitations: want false kept, got %v", p.BlockInvitations)
		}
		if p.DefaultRoleID == nil || *p.DefaultRoleID != role {
			t.Errorf("defaultRoleId: want %q kept, got %v", role, p.DefaultRoleID)
		}
	})
}
