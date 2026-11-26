package customvalidator

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ validator.String = stringEmptyUnlessSibling{}

type stringEmptyUnlessSibling struct {
	sibling string
	value   string
}

// StringEmptyUnlessSibling returns a validator for a string attribute that
// the API only keeps for one value of a sibling string attribute. For any
// other value the API accepts the string, drops it and reports no error, so
// the plan would show the same change on every run.
//
// It fails when the string is set and not empty, and the attribute named
// sibling, in the same object, is not value. The comparison ignores case. An
// unset sibling counts as a different value.
func StringEmptyUnlessSibling(sibling, value string) validator.String {
	return stringEmptyUnlessSibling{sibling: sibling, value: value}
}

func (v stringEmptyUnlessSibling) Description(_ context.Context) string {
	return fmt.Sprintf("must be empty unless %s is %q", v.sibling, v.value)
}

func (v stringEmptyUnlessSibling) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v stringEmptyUnlessSibling) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() || req.ConfigValue.ValueString() == "" {
		return
	}

	var sibling types.String
	diags := req.Config.GetAttribute(ctx, req.Path.ParentPath().AtName(v.sibling), &sibling)
	resp.Diagnostics.Append(diags...)
	if diags.HasError() || sibling.IsUnknown() {
		return
	}
	if !sibling.IsNull() && strings.EqualFold(sibling.ValueString(), v.value) {
		return
	}

	resp.Diagnostics.AddAttributeError(
		req.Path,
		"Invalid Attribute Combination",
		fmt.Sprintf("Attribute %q can only be set when %q is %q. Remove it, or set %q to %q.",
			req.Path, req.Path.ParentPath().AtName(v.sibling), v.value, v.sibling, v.value),
	)
}
