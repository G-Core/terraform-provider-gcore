// Package planmodifiers provides custom Terraform plan modifiers.
package planmodifiers

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// UseNullForRemoval returns a plan modifier that:
//   - Keeps the plan value unknown when the config value is unknown (it
//     references an attribute of another resource that is not known yet)
//   - Uses null when the config value is explicitly null (removal behavior)
//   - Uses the config value when explicitly set
//
// This solves the "computed_optional removal" problem where Terraform doesn't
// distinguish between "not set" and "explicitly removed".
func UseNullForRemoval() planmodifier.String {
	return useNullForRemovalModifier{}
}

type useNullForRemovalModifier struct{}

func (m useNullForRemovalModifier) Description(_ context.Context) string {
	return "Uses null when the config value is explicitly removed and stays unknown while the config value is unknown."
}

func (m useNullForRemovalModifier) MarkdownDescription(_ context.Context) string {
	return "Uses null when the config value is explicitly removed and stays unknown while the config value is unknown."
}

func (m useNullForRemovalModifier) PlanModifyString(_ context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	// An unknown config value references an attribute that another resource
	// will only settle during apply, for example the port of an instance that
	// is being replaced. Planning the state value here would promise the old
	// value, and Terraform rejects the apply with "Provider produced
	// inconsistent final plan" once the reference resolves to a new one. A
	// null plan is rejected too, so the plan stays unknown.
	if req.ConfigValue.IsUnknown() {
		resp.PlanValue = types.StringUnknown()
		return
	}

	// If the config value is null (explicitly removed or never set),
	// explicitly set the plan value to null - this will trigger an update to remove the value
	if req.ConfigValue.IsNull() {
		resp.PlanValue = types.StringNull()
		return
	}

	// Otherwise, use the config value
	resp.PlanValue = req.ConfigValue
}
