package planmodifiers

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// UseEmptyStateWhenConfigNull returns a plan modifier for an optional string
// that the API stores as "" when a client sends it empty. It treats "" in state
// as equal to an attribute the config leaves out:
//   - Config leaves the attribute out and state holds "": the plan keeps "".
//   - Config leaves the attribute out and state holds anything else: the plan
//     is null, so removing the attribute still clears it.
//   - Config sets the attribute: the plan uses the config value.
//
// It does nothing when the parent object is not in the config, so a parent
// modifier that keeps the whole object from state is not undone.
//
// The attribute must be Optional and Computed. Terraform rejects a planned
// value that differs from the config on an attribute that is not computed.
func UseEmptyStateWhenConfigNull() planmodifier.String {
	return useEmptyStateWhenConfigNullModifier{}
}

type useEmptyStateWhenConfigNullModifier struct{}

func (m useEmptyStateWhenConfigNullModifier) Description(_ context.Context) string {
	return "Keeps an empty string from state when the config leaves the attribute out."
}

func (m useEmptyStateWhenConfigNullModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m useEmptyStateWhenConfigNullModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if !req.ConfigValue.IsNull() {
		return
	}

	if parentPath := req.Path.ParentPath(); len(parentPath.Steps()) > 0 {
		var parent attr.Value
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, parentPath, &parent)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if parent == nil || parent.IsNull() || parent.IsUnknown() {
			return
		}
	}

	if !req.StateValue.IsNull() && !req.StateValue.IsUnknown() && req.StateValue.ValueString() == "" {
		resp.PlanValue = types.StringValue("")
		return
	}
	resp.PlanValue = types.StringNull()
}
