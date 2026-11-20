package planmodifiers

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// SetSuppressServerAdditions returns a plan modifier that suppresses drift when
// the API enriches a user-provided set with additional server-managed elements.
//
// Use this for computed_optional set attributes where the API automatically adds
// required or default elements that the user did not specify. For example, when
// an API always includes certain HTTP headers in a set regardless of user input.
//
// It treats every element that is in state but not in config as server-added.
// So it also hides the removal of an element from config. Prefer
// SetSuppressServerAdditionsIgnoreCase, which names the server-added elements.
//
// Behavior:
//   - If config is null or unknown: no action (other modifiers handle these).
//   - If state is null (new resource): no action.
//   - If every element in the config also exists in state AND state has more
//     elements: use the state value (suppress the server-added elements from
//     showing as drift).
//   - If the config contains elements not in state: normal diff (update needed).
func SetSuppressServerAdditions() SetSuppressServerAdditionsModifier {
	return SetSuppressServerAdditionsModifier{}
}

// SetSuppressServerAdditionsIgnoreCase returns a plan modifier for a set of
// strings that the API changes on write: it changes the case of the elements,
// trims the space around them, and may add the elements named in serverAdded.
// Use it for sets of HTTP header names.
//
// It keeps the state value when config and state hold the same elements
// without regard to case and surrounding space, apart from elements in
// serverAdded. Any other
// element that is only in state was removed from config, so the plan shows
// the update.
//
// The API may add the elements only for some values of a sibling attribute.
// The state value is then wrong once that attribute changes. Call
// UnlessSiblingChanges to plan the config value in that case.
func SetSuppressServerAdditionsIgnoreCase(serverAdded ...string) SetSuppressServerAdditionsModifier {
	m := SetSuppressServerAdditionsModifier{ignoreCase: true, serverAdded: map[string]struct{}{}}
	for _, e := range serverAdded {
		m.serverAdded[strings.ToLower(e)] = struct{}{}
	}
	return m
}

// SetSuppressServerAdditionsModifier is the plan modifier that
// SetSuppressServerAdditions and SetSuppressServerAdditionsIgnoreCase return.
type SetSuppressServerAdditionsModifier struct {
	ignoreCase bool
	// serverAdded limits which elements may be in state only. Nil allows any.
	serverAdded map[string]struct{}
	// sibling names a string attribute next to the set. The modifier does
	// nothing when its value differs between config and state.
	sibling string
}

// UnlessSiblingChanges makes the modifier do nothing when the string
// attribute named sibling, in the same object as the set, differs between
// config and state. The comparison ignores case.
func (m SetSuppressServerAdditionsModifier) UnlessSiblingChanges(sibling string) SetSuppressServerAdditionsModifier {
	m.sibling = sibling
	return m
}

// siblingChanged reports whether the sibling attribute differs between config
// and state. A value that cannot be read, or is unknown, counts as changed.
func (m SetSuppressServerAdditionsModifier) siblingChanged(ctx context.Context, req planmodifier.SetRequest) bool {
	p := req.Path.ParentPath().AtName(m.sibling)
	var config, state types.String
	if req.Config.GetAttribute(ctx, p, &config).HasError() || req.State.GetAttribute(ctx, p, &state).HasError() {
		return true
	}
	if config.IsUnknown() || config.IsNull() != state.IsNull() {
		return true
	}
	return !strings.EqualFold(config.ValueString(), state.ValueString())
}

func (m SetSuppressServerAdditionsModifier) key(v attr.Value) string {
	s := v.String()
	if str, ok := v.(types.String); ok {
		s = str.ValueString()
	}
	if m.ignoreCase {
		return strings.ToLower(strings.TrimSpace(s))
	}
	return s
}

func (m SetSuppressServerAdditionsModifier) Description(_ context.Context) string {
	return "Suppresses drift when the API adds server-managed elements to a user-provided set."
}

func (m SetSuppressServerAdditionsModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m SetSuppressServerAdditionsModifier) PlanModifySet(ctx context.Context, req planmodifier.SetRequest, resp *planmodifier.SetResponse) {
	// Nothing to do for null/unknown plan or null state (create)
	if req.PlanValue.IsNull() || req.PlanValue.IsUnknown() {
		return
	}
	if req.StateValue.IsNull() || req.StateValue.IsUnknown() {
		return
	}
	if m.sibling != "" && m.siblingChanged(ctx, req) {
		return
	}

	stateSet := make(map[string]struct{})
	for _, e := range req.StateValue.Elements() {
		stateSet[m.key(e)] = struct{}{}
	}
	configSet := make(map[string]struct{})
	for _, e := range req.ConfigValue.Elements() {
		k := m.key(e)
		if _, ok := stateSet[k]; !ok {
			// Config has an element not in state — user is adding something new.
			// Let the normal diff proceed.
			return
		}
		configSet[k] = struct{}{}
	}

	if m.serverAdded != nil {
		for k := range stateSet {
			_, inConfig := configSet[k]
			_, added := m.serverAdded[k]
			if !inConfig && !added {
				// The user removed this element from config.
				return
			}
		}
	}

	// State differs from config only by case and by server-added elements.
	resp.PlanValue = req.StateValue
}
