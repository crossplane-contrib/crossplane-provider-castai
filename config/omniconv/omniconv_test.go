package omniconv

import (
	"testing"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/google/go-cmp/cmp"
)

func TestConvert(t *testing.T) {
	status := func(mode string) map[string]any {
		return map[string]any{fieldProvisioningMode: mode}
	}
	cases := map[string]struct {
		mode config.Mode
		in   map[string]any
		want map[string]any
	}{
		"ObjectOmniAgent": {
			mode: config.ToTerraform,
			in:   map[string]any{fieldStatus: status("OMNI_AGENT")},
			want: map[string]any{fieldStatus: status("VIRTUALNODE")},
		},
		"ListOmniConnect": {
			mode: config.ToTerraform,
			in:   map[string]any{fieldStatus: []any{status("OMNI_CONNECT")}},
			want: map[string]any{fieldStatus: []any{status("NATIVE")}},
		},
		"NewValueUnchanged": {
			mode: config.ToTerraform,
			in:   map[string]any{fieldStatus: status("NATIVE")},
			want: map[string]any{fieldStatus: status("NATIVE")},
		},
		"FromTerraformUnchanged": {
			mode: config.FromTerraform,
			in:   map[string]any{fieldStatus: status("OMNI_AGENT")},
			want: map[string]any{fieldStatus: status("OMNI_AGENT")},
		},
		"NoStatus": {
			mode: config.ToTerraform,
			in:   map[string]any{"name": "x"},
			want: map[string]any{"name": "x"},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := New().Convert(tc.in, nil, tc.mode)
			if err != nil {
				t.Fatalf("Convert(...): unexpected error: %v", err)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Convert(...): -want, +got:\n%s", diff)
			}
		})
	}
}
