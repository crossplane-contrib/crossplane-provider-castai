package config

import (
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// gkeFieldDiff makes the same diff call as Upjet's getResourceDataDiff and
// returns the diff for one field in the gke block, or nil if there is none.
func gkeFieldDiff(t *testing.T, r *ujconfig.Resource, field string, spec *bool, live string) *terraform.ResourceAttrDiff {
	t.Helper()
	gke := map[string]any{"disk_type": "pd-ssd"}
	if spec != nil {
		gke[field] = *spec
	}
	params := map[string]any{"name": "my-config", "cluster_id": "cluster-1", "gke": []any{gke}}
	raw, err := schema.JSONMapToStateValue(params, r.TerraformResource.CoreConfigSchema())
	if err != nil {
		t.Fatal(err)
	}
	state := &terraform.InstanceState{
		ID:        "abc",
		RawConfig: raw,
		Attributes: map[string]string{
			"id":              "abc",
			"name":            "my-config",
			"cluster_id":      "cluster-1",
			"gke.#":           "1",
			"gke.0.disk_type": "pd-ssd",
			"gke.0." + field:  live,
		},
	}
	cfg := terraform.NewResourceConfigRaw(params)
	diff, err := schema.InternalMap(r.TerraformResource.Schema).Diff(t.Context(), state, cfg, r.TerraformResource.CustomizeDiff, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if r.TerraformCustomDiff != nil {
		if diff, err = r.TerraformCustomDiff(diff, state, cfg); err != nil {
			t.Fatal(err)
		}
	}
	if diff == nil {
		return nil
	}
	return diff.Attributes["gke.0."+field]
}

// Upstream doesn't send these fields when they're missing from the spec, so a
// diff for a missing field would trigger an update that can't resolve it.
func TestNodeConfigurationOmittedGKEFieldsHaveNoDiff(t *testing.T) {
	on, off := true, false
	cases := map[string]struct {
		spec     *bool
		live     string
		wantDiff bool
	}{
		"OmittedLiveTrue":  {live: "true"},
		"OmittedLiveFalse": {live: "false"},
		"TrueLiveTrue":     {spec: &on, live: "true"},
		"TrueLiveFalse":    {spec: &on, live: "false", wantDiff: true},
		"FalseLiveTrue":    {spec: &off, live: "true", wantDiff: true},
	}
	for pname, p := range map[string]*ujconfig.Provider{
		testCluster:    GetProvider(false),
		testNamespaced: GetProviderNamespaced(false),
	} {
		r := p.Resources["castai_node_configuration"]
		for _, field := range []string{"secure_boot", "enable_private_nodes"} {
			for name, tc := range cases {
				t.Run(pname+"/"+field+"/"+name, func(t *testing.T) {
					got := gkeFieldDiff(t, r, field, tc.spec, tc.live)
					if (got != nil) != tc.wantDiff {
						t.Errorf("got diff %+v, want diff=%t", got, tc.wantDiff)
					}
				})
			}
		}
	}
}
