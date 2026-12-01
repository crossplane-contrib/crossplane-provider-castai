package rebalancingschedule

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestDropDefaultExecutionConditionsDiff(t *testing.T) {
	const (
		count    = executionConditions + ".#"
		enabled  = executionConditions + ".0.enabled"
		savings  = executionConditions + ".0.achieved_savings_percentage"
		nodes    = "launch_configuration.0.num_targeted_nodes"
		valTrue  = "true"
		valFalse = "false"
	)
	removeBlock := func() *terraform.ResourceAttrDiff { return &terraform.ResourceAttrDiff{Old: "1", New: "0"} }

	cases := map[string]struct {
		diff  *terraform.InstanceDiff
		state *terraform.InstanceState
		want  []string
	}{
		"NilDiff": {
			state: &terraform.InstanceState{},
		},
		"OmittedBlockAgainstDefaults": {
			diff:  &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{count: removeBlock()}},
			state: &terraform.InstanceState{Attributes: map[string]string{count: "1", enabled: valFalse, savings: "0"}},
			want:  []string{},
		},
		"OmittedBlockAgainstDefaultsKeepsOtherChanges": {
			diff: &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
				count: removeBlock(),
				nodes: {Old: "3", New: "5"},
			}},
			state: &terraform.InstanceState{Attributes: map[string]string{count: "1", enabled: valFalse, savings: "0"}},
			want:  []string{nodes},
		},
		"OmittedBlockAgainstEnabledConditions": {
			diff:  &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{count: removeBlock()}},
			state: &terraform.InstanceState{Attributes: map[string]string{count: "1", enabled: valTrue, savings: "10"}},
			want:  []string{count},
		},
		"OmittedBlockAgainstSavingsThreshold": {
			diff:  &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{count: removeBlock()}},
			state: &terraform.InstanceState{Attributes: map[string]string{count: "1", enabled: valFalse, savings: "10"}},
			want:  []string{count},
		},
		"BlockChanged": {
			diff: &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
				enabled: {Old: valFalse, New: valTrue},
			}},
			state: &terraform.InstanceState{Attributes: map[string]string{count: "1", enabled: valFalse, savings: "0"}},
			want:  []string{enabled},
		},
		"Destroy": {
			diff:  &terraform.InstanceDiff{Destroy: true, Attributes: map[string]*terraform.ResourceAttrDiff{count: removeBlock()}},
			state: &terraform.InstanceState{Attributes: map[string]string{count: "1", enabled: valFalse, savings: "0"}},
			want:  []string{count},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := dropDefaultExecutionConditionsDiff(tc.diff, tc.state, nil)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.diff == nil {
				if got != nil {
					t.Fatalf("want a nil diff, got %v", got)
				}
				return
			}
			if len(got.Attributes) != len(tc.want) {
				t.Fatalf("want attribute diffs %v, got %v", tc.want, got.Attributes)
			}
			for _, key := range tc.want {
				if _, ok := got.Attributes[key]; !ok {
					t.Errorf("want the diff on %s to be kept", key)
				}
			}
		})
	}
}
