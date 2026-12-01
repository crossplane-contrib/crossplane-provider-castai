package rebalancingschedule

import (
	"strings"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// executionConditions is the Terraform state path of the execution conditions
// block of a rebalancing schedule.
const executionConditions = "launch_configuration.0.execution_conditions"

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("castai_rebalancing_schedule", func(r *config.Resource) {
		r.ShortGroup = ""
		r.Kind = "RebalancingSchedule"
		r.TerraformCustomDiff = dropDefaultExecutionConditionsDiff
	})
}

// dropDefaultExecutionConditionsDiff removes the diff that asks to delete the
// execution conditions block when the block only holds the CAST AI defaults.
//
// The API returns the block for every schedule, disabled and with no savings
// threshold when it was never set. A schedule whose spec omits the block then
// shows a 1 -> 0 diff on every observation. The update that follows does not
// send the block, the API answers with its defaults again, and the resource
// is updated in an endless loop. An omitted block and a default block mean
// the same thing, so that diff is dropped. It is kept when the API holds
// anything other than the defaults.
func dropDefaultExecutionConditionsDiff(diff *terraform.InstanceDiff, state *terraform.InstanceState, _ *terraform.ResourceConfig) (*terraform.InstanceDiff, error) {
	if diff == nil || diff.Destroy || !removesDefaultExecutionConditions(diff, state) {
		return diff, nil
	}
	for key := range diff.Attributes {
		if strings.HasPrefix(key, executionConditions+".") {
			delete(diff.Attributes, key)
		}
	}
	return diff, nil
}

// removesDefaultExecutionConditions reports whether the diff deletes an
// execution conditions block that only holds the CAST AI defaults.
func removesDefaultExecutionConditions(diff *terraform.InstanceDiff, state *terraform.InstanceState) bool {
	if state == nil {
		return false
	}
	count, ok := diff.Attributes[executionConditions+".#"]
	if !ok || count.Old != "1" || count.New != "0" {
		return false
	}
	return state.Attributes[executionConditions+".0.enabled"] == "false" &&
		state.Attributes[executionConditions+".0.achieved_savings_percentage"] == "0"
}
