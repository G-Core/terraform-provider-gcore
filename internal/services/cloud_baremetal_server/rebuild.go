package cloud_baremetal_server

import (
	"context"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// rebuildReasons returns the attributes whose change needs a rebuild of the server. Update rebuilds when
// the list is not empty, and ModifyPlan warns with the same list, so the plan and the apply agree.
// An unknown planned value counts as a change.
func rebuildReasons(plan, state CloudBaremetalServerModel) []string {
	var reasons []string
	if !plan.ImageID.Equal(state.ImageID) {
		reasons = append(reasons, "image_id")
	}
	if !plan.SSHKeyID.Equal(state.SSHKeyID) {
		reasons = append(reasons, "ssh_key_id")
	}
	if !plan.UserData.Equal(state.UserData) {
		reasons = append(reasons, "user_data")
	}
	if !plan.PasswordWoVersion.Equal(state.PasswordWoVersion) {
		reasons = append(reasons, "password_wo_version")
	}
	return reasons
}

// rebuildParams builds the rebuild request from the planned values. The API keeps the current key and user
// data when the request omits them, so the request sends every configured value.
func rebuildParams(plan CloudBaremetalServerModel, password types.String, projectID param.Opt[int64]) cloud.BaremetalServerRebuildParams {
	params := cloud.BaremetalServerRebuildParams{
		ProjectID: projectID,
		ImageID:   plan.ImageID.ValueString(),
	}
	if !plan.SSHKeyID.IsNull() {
		params.SSHKeyID = param.NewOpt(plan.SSHKeyID.ValueString())
	}
	if !plan.UserData.IsNull() {
		params.UserData = param.NewOpt(plan.UserData.ValueString())
	}
	if !password.IsNull() {
		params.Password = param.NewOpt(password.ValueString())
	}
	return params
}

// replaceWhenRemoved replaces the server when the configuration removes a value. A rebuild cannot remove
// the key or the user data, because the API keeps the current value when the request omits it.
func replaceWhenRemoved() planmodifier.String {
	const description = "Replaces the server when the value is removed."
	return stringplanmodifier.RequiresReplaceIf(
		func(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
			resp.RequiresReplace = req.PlanValue.IsNull() && !req.StateValue.IsNull()
		},
		description,
		description,
	)
}
