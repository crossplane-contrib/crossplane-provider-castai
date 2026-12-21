// Package omniconv translates castai_omni_cluster provisioning_mode values
// that the CAST AI Terraform provider renamed in v9.30.0.
package omniconv

import (
	"github.com/crossplane/upjet/v2/pkg/config"
)

const (
	// fieldStatus is the Terraform block that holds the registration status.
	fieldStatus = "status"
	// fieldProvisioningMode is the Terraform attribute that holds the registration mode.
	fieldProvisioningMode = "provisioning_mode"
)

// legacyModes maps provisioning_mode values accepted before v9.30.0 to the
// values that replaced them. Upstream only renamed them: OMNI_AGENT and
// VIRTUALNODE both require omni_agent_version and are the default, while
// OMNI_CONNECT and NATIVE both forbid it.
var legacyModes = map[string]string{
	"OMNI_AGENT":   "VIRTUALNODE",
	"OMNI_CONNECT": "NATIVE",
}

type provisioningMode struct{}

// New returns a conversion that rewrites legacy provisioning_mode values on
// their way to Terraform, so OmniCluster resources created before v9.30.0
// keep reconciling without edits.
func New() config.TerraformConversion { return provisioningMode{} }

// Convert rewrites status.provisioning_mode when converting to Terraform.
// status may arrive as an object or as a singleton list.
func (provisioningMode) Convert(params map[string]any, _ *config.Resource, mode config.Mode) (map[string]any, error) {
	if mode != config.ToTerraform {
		return params, nil
	}
	switch s := params[fieldStatus].(type) {
	case map[string]any:
		rewrite(s)
	case []any:
		for _, e := range s {
			if m, ok := e.(map[string]any); ok {
				rewrite(m)
			}
		}
	}
	return params, nil
}

func rewrite(status map[string]any) {
	if v, ok := status[fieldProvisioningMode].(string); ok {
		if nv, ok := legacyModes[v]; ok {
			status[fieldProvisioningMode] = nv
		}
	}
}
