package cloud_placement_group

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// replacesGroup reports whether the plan replaces the group. ModifyPlan does
// not receive the replacement paths from the attribute plan modifiers, so
// this repeats the attributes that carry RequiresReplace in schema.go
func replacesGroup(plan, state *CloudPlacementGroupModel) bool {
	if plan == nil || state == nil {
		return false
	}

	// project_id and region_id use RequiresReplaceIfConfigured
	return !plan.Name.Equal(state.Name) ||
		!plan.Policy.Equal(state.Policy) ||
		!plan.GroupID.Equal(state.GroupID) ||
		(!plan.ProjectID.IsNull() && !plan.ProjectID.Equal(state.ProjectID)) ||
		(!plan.RegionID.IsNull() && !plan.RegionID.Equal(state.RegionID))
}

// nonEmptyDeleteWarning warns about destroying or replacing a group that still
// has members. The API deletes such a group and leaves the instances running,
// and their servergroup_id keeps the deleted ID because the instance API never
// returns it
func nonEmptyDeleteWarning(ctx context.Context, state *CloudPlacementGroupModel, replacing bool) (diag.Diagnostic, bool) {
	if state == nil || state.Instances.IsNull() || state.Instances.IsUnknown() {
		return nil, false
	}

	members, diags := state.Instances.AsStructSliceT(ctx)
	if diags.HasError() || len(members) == 0 {
		return nil, false
	}

	ids := make([]string, 0, len(members))
	for _, member := range members {
		ids = append(ids, member.InstanceID.ValueString())
	}
	slices.Sort(ids)

	summary := "Destroying a placement group that still has instances"
	advice := "If an instance is not destroyed in the same apply, its servergroup_id keeps the deleted " +
		"group's ID and no plan reports the difference. Remove servergroup_id from those instances " +
		"first, or destroy them together with the group."
	if replacing {
		summary = "Replacing a placement group that still has instances"
		advice = "Instances that set servergroup_id from this group's id move to the new group in the " +
			"same apply. Instances that set the ID as a literal keep the deleted group's ID, and no plan " +
			"reports the difference."
	}

	return diag.NewWarningDiagnostic(
		summary,
		fmt.Sprintf(
			"Placement group %s still contains %d instance(s): %s.\n\n"+
				"The API deletes the group and keeps the instances running. %s",
			state.ServergroupID.ValueString(), len(ids), strings.Join(ids, ", "), advice,
		),
	), true
}
