package cloud_file_share

import (
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// keepStateWhenNothingChanges plans no change when the plan differs from the
// state only by computed attributes that the framework marked unknown.
//
// Terraform proposes null for a nested attribute that the configuration
// omits, even when the attribute is computed. For share_settings.quota the
// attribute plan modifier puts the state value back, but the framework has
// already seen a difference and marked every computed attribute unknown, so
// the plan shows an update that changes nothing.
//
// The plan keeps its unknowns when any attribute the configuration sets is
// unknown, because that value is not known until apply and can still differ.
func keepStateWhenNothingChanges(req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || resp.Plan.Raw.IsNull() {
		return
	}

	var plan, state, config map[string]tftypes.Value
	if resp.Plan.Raw.As(&plan) != nil || req.State.Raw.As(&state) != nil || req.Config.Raw.As(&config) != nil {
		return
	}

	for name, planned := range plan {
		if !planned.IsFullyKnown() {
			configured, ok := config[name]
			if !ok || !configured.IsNull() {
				return
			}
			continue
		}
		if !planned.Equal(state[name]) {
			return
		}
	}

	resp.Plan.Raw = req.State.Raw.Copy()
}
