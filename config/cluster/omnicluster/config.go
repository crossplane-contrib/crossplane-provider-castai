package omnicluster

import (
	"context"
	"strings"

	"github.com/crossplane/upjet/v2/pkg/config"

	"github.com/crossplane-contrib/crossplane-provider-castai/config/omniconv"
)

// nonExistentUUID is a valid UUID that never matches a real cluster. Before
// the first create the external name is empty, and the omni API answers 400
// for an empty id, which Terraform reports as an error. For a well-formed id
// that does not exist it answers 404, which lets Terraform create the
// resource. Same workaround as config/cluster/commitment.
const nonExistentUUID = "00000000-0000-0000-0000-000000000000"

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("castai_omni_cluster", func(r *config.Resource) {
		r.ShortGroup = ""
		r.Kind = "OmniCluster"
		r.ExternalName.GetIDFn = func(_ context.Context, externalName string, _ map[string]any, _ map[string]any) (string, error) {
			if strings.TrimSpace(externalName) == "" {
				return nonExistentUUID, nil
			}
			return externalName, nil
		}
		// castai_omni_cluster uses the Terraform Plugin Framework with
		// nesting_mode=single blocks that must be serialized as objects.
		r.AddSingletonListConversion("status", "status")
		// v9.30.0 renamed provisioning_mode values; keep the old ones working.
		r.TerraformConversions = append(r.TerraformConversions, omniconv.New())
	})
}
