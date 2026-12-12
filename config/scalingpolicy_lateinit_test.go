package config

import (
	"testing"

	clusterv1alpha1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/cluster/castai/v1alpha1"
	namespacedv1alpha1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced/castai/v1alpha1"
)

// Since Terraform provider 9.24.0 the API fills in infinite_memory_scaling for
// every scaling policy. These tests call the generated LateInitialize of both
// scopes, so they fail if the IgnoredFields entry in
// config/*/workloadscalingpolicy is removed or stops generating a filter.
const scalingPolicyState = `{"name":"policy","anomaly_detection":[{"infinite_memory_scaling":[{"enabled":true}]}]}`

func TestScalingPolicyInfiniteMemoryScalingIsNotLateInitialized(t *testing.T) {
	t.Run("Cluster", func(t *testing.T) {
		sp := &clusterv1alpha1.ScalingPolicy{}
		if _, err := sp.LateInitialize([]byte(scalingPolicyState)); err != nil {
			t.Fatal(err)
		}
		p := sp.Spec.ForProvider
		if p.Name == nil || *p.Name != "policy" {
			t.Errorf("name: want it late-initialized to %q, got %v", "policy", p.Name)
		}
		for _, ad := range p.AnomalyDetection {
			if len(ad.InfiniteMemoryScaling) != 0 {
				t.Errorf("infiniteMemoryScaling: want it left out of the spec, got %+v", ad.InfiniteMemoryScaling)
			}
		}
	})
	t.Run("Namespaced", func(t *testing.T) {
		sp := &namespacedv1alpha1.ScalingPolicy{}
		if _, err := sp.LateInitialize([]byte(scalingPolicyState)); err != nil {
			t.Fatal(err)
		}
		p := sp.Spec.ForProvider
		if p.Name == nil || *p.Name != "policy" {
			t.Errorf("name: want it late-initialized to %q, got %v", "policy", p.Name)
		}
		for _, ad := range p.AnomalyDetection {
			if len(ad.InfiniteMemoryScaling) != 0 {
				t.Errorf("infiniteMemoryScaling: want it left out of the spec, got %+v", ad.InfiniteMemoryScaling)
			}
		}
	})
}

func TestScalingPolicyInfiniteMemoryScalingSetByUserIsKept(t *testing.T) {
	t.Run("Cluster", func(t *testing.T) {
		off := false
		sp := &clusterv1alpha1.ScalingPolicy{}
		sp.Spec.ForProvider.AnomalyDetection = []clusterv1alpha1.AnomalyDetectionParameters{{
			InfiniteMemoryScaling: []clusterv1alpha1.InfiniteMemoryScalingParameters{{Enabled: &off}},
		}}
		if _, err := sp.LateInitialize([]byte(scalingPolicyState)); err != nil {
			t.Fatal(err)
		}
		got := sp.Spec.ForProvider.AnomalyDetection[0].InfiniteMemoryScaling
		if len(got) != 1 || got[0].Enabled == nil || *got[0].Enabled {
			t.Errorf("infiniteMemoryScaling: want enabled=false kept, got %+v", got)
		}
	})
	t.Run("Namespaced", func(t *testing.T) {
		off := false
		sp := &namespacedv1alpha1.ScalingPolicy{}
		sp.Spec.ForProvider.AnomalyDetection = []namespacedv1alpha1.AnomalyDetectionParameters{{
			InfiniteMemoryScaling: []namespacedv1alpha1.InfiniteMemoryScalingParameters{{Enabled: &off}},
		}}
		if _, err := sp.LateInitialize([]byte(scalingPolicyState)); err != nil {
			t.Fatal(err)
		}
		got := sp.Spec.ForProvider.AnomalyDetection[0].InfiniteMemoryScaling
		if len(got) != 1 || got[0].Enabled == nil || *got[0].Enabled {
			t.Errorf("infiniteMemoryScaling: want enabled=false kept, got %+v", got)
		}
	})
}
