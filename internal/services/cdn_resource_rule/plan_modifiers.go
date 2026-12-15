package cdn_resource_rule

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// modifyPlan plans the read-only origin_protocol as unknown on every update
// that changes the rule.
//
// The API derives the value from override_origin_protocol, from the origin
// group and its sources, and from the parent CDN resource when the rule has no
// override. The parent and the origin group can change in the same apply, and
// the rule's plan cannot see that. Reusing the state value across an update
// then fails with "Provider produced inconsistent result". The schema keeps
// the state value, so a plan that changes nothing else stays empty.
func modifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || req.State.Raw.IsNull() || req.Plan.Raw.Equal(req.State.Raw) {
		return
	}
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("origin_protocol"), types.StringUnknown())...)
}
