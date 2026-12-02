package edgelocation

import (
	"context"
	"strings"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/pkg/errors"
)

// nonExistentUUID is a valid UUID format that will never match a real resource.
// The CAST AI provider returns 400 for empty IDs but 404 for valid UUIDs that
// don't exist. Terraform treats 404 as "not found" and proceeds to create the
// resource, whereas 400 is treated as a hard error.
const nonExistentUUID = "00000000-0000-0000-0000-000000000000"

// Cloud blocks of castai_edge_location that take credentials.
const (
	blockAWS = "aws"
	blockGCP = "gcp"
	blockOCI = "oci"
)

// writeOnlyCredentials lists the write-only credential attributes of
// castai_edge_location by the cloud block they belong to.
var writeOnlyCredentials = map[string][]string{
	blockAWS: {"access_key_id_wo", "secret_access_key_wo"},
	blockGCP: {"client_service_account_json_base64_wo"},
	blockOCI: {"user_id_wo", "fingerprint_wo", "private_key_base64_wo"},
}

// rejectWriteOnlyCredentials fails for an edge location configured with
// write-only credentials, before anything is sent to the CAST AI API.
//
// The CAST AI provider keeps a hash of these credentials in Terraform private
// state to tell when they change, and fails to plan when the hash is missing.
// Upjet does not carry private state from one provider call to the next, so
// with these set the provider would create the edge location and then fail
// every later observation, leaving a resource that can neither be updated nor
// deleted. The oci block is rejected as a whole because the upstream provider
// treats its credentials as always set.
func rejectWriteOnlyCredentials(_ map[string]any, params map[string]any) error {
	if _, ok := params[blockOCI].(map[string]any); ok {
		return errors.New("spec.forProvider.oci is not supported: OCI edge locations need write-only credentials, which this provider cannot track")
	}
	for block, attrs := range writeOnlyCredentials {
		b, ok := params[block].(map[string]any)
		if !ok {
			continue
		}
		for _, attr := range attrs {
			// An empty value counts as set. Upjet resolves a secret reference
			// whose secret or key does not exist yet to an empty string, and
			// the upstream provider treats that as configured credentials.
			if v, ok := b[attr]; ok && v != nil {
				return errors.Errorf("write-only credentials are not supported, but %s.%s is set: use role or service account impersonation instead", block, attr)
			}
		}
	}
	return nil
}

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("castai_edge_location", func(r *config.Resource) {
		r.ShortGroup = ""
		r.Kind = "EdgeLocation"
		r.References = config.References{
			"cluster_id": {
				Type: "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced/castai/v1alpha1.OmniCluster",
			},
		}
		// The CAST AI provider returns HTTP 400 when the resource ID is empty,
		// instead of returning an empty state (not found). Upjet reconstructs
		// the TF state with "id":"" for new resources, causing the provider to
		// fail with 400 on the first refresh. We override GetIDFn to return a
		// placeholder UUID when the external name is empty, so the provider
		// returns 404 (not found) instead of 400 (bad request), allowing
		// Terraform to proceed with resource creation.
		r.ExternalName.GetIDFn = func(_ context.Context, externalName string, _ map[string]any, _ map[string]any) (string, error) {
			if strings.TrimSpace(externalName) == "" {
				return nonExistentUUID, nil
			}
			return externalName, nil
		}
		r.TerraformConfigurationInjector = rejectWriteOnlyCredentials
		// castai_edge_location uses the Terraform Plugin Framework with
		// nesting_mode=single blocks. Upjet would generate these as lists in
		// the CRD, but the provider expects plain objects.
		// AddSingletonListConversion makes Upjet generate them as embedded
		// objects instead.
		for _, field := range []string{
			blockAWS,
			"control_plane",
			"custom",
			blockGCP,
			"liqo",
			"liqo.gateway_server",
			"nebius",
			"networking",
			"networking.cni",
			blockOCI,
		} {
			r.AddSingletonListConversion(
				field,
				field,
			)
		}
	})
}
