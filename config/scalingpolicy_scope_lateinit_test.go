package config

import (
	"testing"

	clusterv1alpha1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/cluster/castai/v1alpha1"
	namespacedv1alpha1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced/castai/v1alpha1"
)

// Once scope is set on a policy, the API keeps returning it. If it were
// late-initialized, removing scope from the spec would just copy it back.
// These tests fail if "scope" is dropped from IgnoredFields in
// config/*/workloadscalingpolicy.
const scalingPolicyScopeState = `{"name":"policy","scope":[{"preset":"SCOPE_PRESET_INSTANCE_TYPE"}]}`

func TestScalingPolicyScopeIsNotLateInitialized(t *testing.T) {
	t.Run("Cluster", func(t *testing.T) {
		sp := &clusterv1alpha1.ScalingPolicy{}
		if _, err := sp.LateInitialize([]byte(scalingPolicyScopeState)); err != nil {
			t.Fatal(err)
		}
		p := sp.Spec.ForProvider
		if p.Name == nil || *p.Name != "policy" {
			t.Errorf("name: want it late-initialized to %q, got %v", "policy", p.Name)
		}
		if len(p.Scope) != 0 {
			t.Errorf("scope: want it left out of the spec, got %+v", p.Scope)
		}
	})
	t.Run("Namespaced", func(t *testing.T) {
		sp := &namespacedv1alpha1.ScalingPolicy{}
		if _, err := sp.LateInitialize([]byte(scalingPolicyScopeState)); err != nil {
			t.Fatal(err)
		}
		p := sp.Spec.ForProvider
		if p.Name == nil || *p.Name != "policy" {
			t.Errorf("name: want it late-initialized to %q, got %v", "policy", p.Name)
		}
		if len(p.Scope) != 0 {
			t.Errorf("scope: want it left out of the spec, got %+v", p.Scope)
		}
	})
}

func TestScalingPolicyScopeSetByUserIsKept(t *testing.T) {
	preset := "SCOPE_PRESET_INSTANCE_TYPE"
	t.Run("Cluster", func(t *testing.T) {
		sp := &clusterv1alpha1.ScalingPolicy{}
		sp.Spec.ForProvider.Scope = []clusterv1alpha1.ScalingPolicyScopeParameters{{Preset: &preset}}
		if _, err := sp.LateInitialize([]byte(scalingPolicyScopeState)); err != nil {
			t.Fatal(err)
		}
		if got := sp.Spec.ForProvider.Scope; len(got) != 1 || got[0].Preset == nil || *got[0].Preset != preset {
			t.Errorf("scope: want the user's value kept, got %+v", got)
		}
	})
	t.Run("Namespaced", func(t *testing.T) {
		sp := &namespacedv1alpha1.ScalingPolicy{}
		sp.Spec.ForProvider.Scope = []namespacedv1alpha1.ScalingPolicyScopeParameters{{Preset: &preset}}
		if _, err := sp.LateInitialize([]byte(scalingPolicyScopeState)); err != nil {
			t.Fatal(err)
		}
		if got := sp.Spec.ForProvider.Scope; len(got) != 1 || got[0].Preset == nil || *got[0].Preset != preset {
			t.Errorf("scope: want the user's value kept, got %+v", got)
		}
	})
}
