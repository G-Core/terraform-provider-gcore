// Package planmodifiers provides custom Terraform plan modifiers.
package planmodifiers

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ObjectUseNullForRemoval plans null for omitted optional and computed objects
// when omission should clear the remote value
func ObjectUseNullForRemoval() planmodifier.Object {
	return objectUseNullForRemovalModifier{}
}

type objectUseNullForRemovalModifier struct{}

func (m objectUseNullForRemovalModifier) Description(_ context.Context) string {
	return "Plans null when the object configuration is omitted or null."
}

func (m objectUseNullForRemovalModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m objectUseNullForRemovalModifier) PlanModifyObject(ctx context.Context, req planmodifier.ObjectRequest, resp *planmodifier.ObjectResponse) {
	// leave known and unknown config alone so defaults and references still resolve
	if req.ConfigValue.IsNull() {
		resp.PlanValue = types.ObjectNull(req.PlanValue.AttributeTypes(ctx))
	}
}
