package config

import (
	"testing"

	clusterv1alpha1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/cluster/castai/v1alpha1"
	namespacedv1alpha1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced/castai/v1alpha1"
)

// Upstream leaves soft_zonal_topology_spreading_enabled unmanaged when it is
// not in the config, but Read still reports the API's value. If it were
// late-initialized, Crossplane would start managing it and revert changes
// made in the console. These tests fail if the entry is dropped from
// IgnoredFields in config/*/autoscalerpolicies.
const autoScalerPoliciesState = `{"cluster_id":"c-1","soft_zonal_topology_spreading_enabled":true}`

func TestAutoScalerPoliciesSoftZonalIsNotLateInitialized(t *testing.T) {
	t.Run("Cluster", func(t *testing.T) {
		ap := &clusterv1alpha1.AutoScalerPolicies{}
		if _, err := ap.LateInitialize([]byte(autoScalerPoliciesState)); err != nil {
			t.Fatal(err)
		}
		p := ap.Spec.ForProvider
		if p.ClusterID == nil || *p.ClusterID != "c-1" {
			t.Errorf("clusterId: want it late-initialized to %q, got %v", "c-1", p.ClusterID)
		}
		if p.SoftZonalTopologySpreadingEnabled != nil {
			t.Errorf("softZonalTopologySpreadingEnabled: want it left out of the spec, got %v", *p.SoftZonalTopologySpreadingEnabled)
		}
	})
	t.Run("Namespaced", func(t *testing.T) {
		ap := &namespacedv1alpha1.AutoScalerPolicies{}
		if _, err := ap.LateInitialize([]byte(autoScalerPoliciesState)); err != nil {
			t.Fatal(err)
		}
		p := ap.Spec.ForProvider
		if p.ClusterID == nil || *p.ClusterID != "c-1" {
			t.Errorf("clusterId: want it late-initialized to %q, got %v", "c-1", p.ClusterID)
		}
		if p.SoftZonalTopologySpreadingEnabled != nil {
			t.Errorf("softZonalTopologySpreadingEnabled: want it left out of the spec, got %v", *p.SoftZonalTopologySpreadingEnabled)
		}
	})
}

func TestAutoScalerPoliciesSoftZonalSetByUserIsKept(t *testing.T) {
	off := false
	t.Run("Cluster", func(t *testing.T) {
		ap := &clusterv1alpha1.AutoScalerPolicies{}
		ap.Spec.ForProvider.SoftZonalTopologySpreadingEnabled = &off
		if _, err := ap.LateInitialize([]byte(autoScalerPoliciesState)); err != nil {
			t.Fatal(err)
		}
		if got := ap.Spec.ForProvider.SoftZonalTopologySpreadingEnabled; got == nil || *got {
			t.Errorf("softZonalTopologySpreadingEnabled: want false kept, got %v", got)
		}
	})
	t.Run("Namespaced", func(t *testing.T) {
		ap := &namespacedv1alpha1.AutoScalerPolicies{}
		ap.Spec.ForProvider.SoftZonalTopologySpreadingEnabled = &off
		if _, err := ap.LateInitialize([]byte(autoScalerPoliciesState)); err != nil {
			t.Fatal(err)
		}
		if got := ap.Spec.ForProvider.SoftZonalTopologySpreadingEnabled; got == nil || *got {
			t.Errorf("softZonalTopologySpreadingEnabled: want false kept, got %v", got)
		}
	})
}
