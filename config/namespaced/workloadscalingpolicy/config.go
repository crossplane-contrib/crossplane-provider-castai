package workloadscalingpolicy

import (
	"github.com/crossplane/upjet/v2/pkg/config"
)

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("castai_workload_scaling_policy", func(r *config.Resource) {
		r.ShortGroup = ""
		r.Kind = "ScalingPolicy"
		r.LateInitializer = config.LateInitializer{
			// Since Terraform provider 9.24.0 the API fills in
			// infinite_memory_scaling for every policy. Without this, a policy
			// whose spec has no anomalyDetection block gets enabled=true copied
			// into spec.forProvider and no longer follows the API default.
			IgnoredFields: []string{"anomaly_detection.infinite_memory_scaling"},
		}
		// The scraped Terraform docs have a single flat "enabled" entry for this
		// resource, and Upjet applies it to every field named enabled. Drop it
		// so that each field keeps only its own schema description.
		if r.MetaResource != nil {
			delete(r.MetaResource.ArgumentDocs, "enabled")
		}
	})
}
