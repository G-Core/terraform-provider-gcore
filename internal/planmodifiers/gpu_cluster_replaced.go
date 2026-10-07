package planmodifiers

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// GPUClusterReplaced reports whether a GPU cluster plan replaces the cluster
// because an attribute with a RequiresReplace-family modifier changed: flavor
// (RequiresReplace), project_id and region_id (RequiresReplaceIfConfigured),
// and servers_settings (RequiresReplaceOnConfigChange with settingsIgnore).
// A resource's ModifyPlan is handed an empty RequiresReplace, so the rules
// the attribute modifiers applied are re-derived here.
func GPUClusterReplaced(ctx context.Context, plan tfsdk.Plan, state tfsdk.State, config tfsdk.Config, settingsIgnore ...string) bool {
	// Without a config there is nothing to compare for the config-driven rules,
	// and the test harness builds requests without one.
	haveConfig := config.Schema != nil && !config.Raw.IsNull()

	// flavor: RequiresReplace - the modifier's rule is !plan.Equal(state), and
	// an unknown planned value counts as a change, the same way core treats an
	// unknown on a replace path.
	var planFlavor, stateFlavor types.String
	if !plan.GetAttribute(ctx, path.Root("flavor"), &planFlavor).HasError() &&
		!state.GetAttribute(ctx, path.Root("flavor"), &stateFlavor).HasError() &&
		!planFlavor.Equal(stateFlavor) {
		return true
	}

	// project_id, region_id: RequiresReplaceIfConfigured - a change while the
	// attribute is set in the configuration.
	if haveConfig {
		for _, name := range []string{"project_id", "region_id"} {
			var configVal, planVal, stateVal types.Int64
			if config.GetAttribute(ctx, path.Root(name), &configVal).HasError() ||
				plan.GetAttribute(ctx, path.Root(name), &planVal).HasError() ||
				state.GetAttribute(ctx, path.Root(name), &stateVal).HasError() {
				continue
			}
			if !configVal.IsNull() && !planVal.Equal(stateVal) {
				return true
			}
		}

		// servers_settings: RequiresReplaceOnConfigChange(settingsIgnore...).
		var configSettings, stateSettings types.Object
		if !config.GetAttribute(ctx, path.Root("servers_settings"), &configSettings).HasError() &&
			!state.GetAttribute(ctx, path.Root("servers_settings"), &stateSettings).HasError() &&
			ConfigChangedFromState(configSettings, stateSettings, settingsIgnore...) {
			return true
		}
	}

	return false
}
