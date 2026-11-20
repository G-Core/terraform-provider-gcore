package planmodifiers_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/G-Core/terraform-provider-gcore/internal/planmodifiers"
)

func TestSetSuppressServerAdditions(t *testing.T) {
	t.Parallel()

	set := func(elems ...string) types.Set {
		values := make([]attr.Value, len(elems))
		for i, e := range elems {
			values[i] = types.StringValue(e)
		}
		return types.SetValueMust(types.StringType, values)
	}
	null := types.SetNull(types.StringType)
	unknown := types.SetUnknown(types.StringType)

	anyAddition := planmodifiers.SetSuppressServerAdditions()
	ignoreCase := planmodifiers.SetSuppressServerAdditionsIgnoreCase("date", "Server")

	cases := []struct {
		name     string
		modifier planmodifier.Set
		config   types.Set
		// plan defaults to config.
		plan      *types.Set
		state     types.Set
		wantState bool
	}{
		{name: "server added elements", modifier: anyAddition, config: set("a"), state: set("a", "date"), wantState: true},
		{name: "config equals state", modifier: anyAddition, config: set("a"), state: set("a"), wantState: true},
		{name: "config adds an element", modifier: anyAddition, config: set("a", "b"), state: set("a", "date")},
		{name: "case differs", modifier: anyAddition, config: set("A"), state: set("a", "date")},
		{name: "new resource", modifier: anyAddition, config: set("a"), state: null},
		{name: "unknown state", modifier: anyAddition, config: set("a"), state: unknown},
		{name: "null config", modifier: anyAddition, config: null, state: set("a")},
		{name: "null config, unknown plan", modifier: anyAddition, config: null, plan: &unknown, state: set("a")},
		{name: "unknown config", modifier: anyAddition, config: unknown, state: set("a")},

		{name: "ignore case: server added elements", modifier: ignoreCase, config: set("A"), state: set("a", "date", "server"), wantState: true},
		{name: "ignore case: case differs only", modifier: ignoreCase, config: set("A"), state: set("a"), wantState: true},
		{name: "ignore case: space around an element", modifier: ignoreCase, config: set(" A "), state: set("a", "date"), wantState: true},
		{name: "ignore case: config equals state", modifier: ignoreCase, config: set("a"), state: set("a"), wantState: true},
		{name: "ignore case: config names a server added element", modifier: ignoreCase, config: set("A", "Date"), state: set("a", "date", "server"), wantState: true},
		{name: "ignore case: config repeats an element", modifier: ignoreCase, config: set("A", "a"), state: set("a"), wantState: true},
		{name: "ignore case: config adds an element", modifier: ignoreCase, config: set("A", "b"), state: set("a", "date")},
		{name: "ignore case: config removes an element", modifier: ignoreCase, config: set("A"), state: set("a", "b", "date")},
		{name: "ignore case: config removes the last element", modifier: ignoreCase, config: set(), state: set("a", "date")},
		{name: "ignore case: empty config, only server added", modifier: ignoreCase, config: set(), state: set("date"), wantState: true},
		{name: "ignore case: new resource", modifier: ignoreCase, config: set("A"), state: null},
		{name: "ignore case: unknown state", modifier: ignoreCase, config: set("A"), state: unknown},
		{name: "ignore case: null config", modifier: ignoreCase, config: null, state: set("a")},
		{name: "ignore case: null config, unknown plan", modifier: ignoreCase, config: null, plan: &unknown, state: set("a")},
		{name: "ignore case: unknown config", modifier: ignoreCase, config: unknown, state: set("a")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			plan := tc.config
			if tc.plan != nil {
				plan = *tc.plan
			}
			resp := &planmodifier.SetResponse{PlanValue: plan}
			tc.modifier.PlanModifySet(context.Background(), planmodifier.SetRequest{
				ConfigValue: tc.config, PlanValue: plan, StateValue: tc.state,
			}, resp)
			want := plan
			if tc.wantState {
				want = tc.state
			}
			if !resp.PlanValue.Equal(want) {
				t.Errorf("plan = %v, want %v", resp.PlanValue, want)
			}
		})
	}
}

// TestSetSuppressServerAdditions_UnlessSiblingChanges covers a set whose
// server-added elements depend on a sibling attribute.
func TestSetSuppressServerAdditions_UnlessSiblingChanges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	sch := schema.Schema{Attributes: map[string]schema.Attribute{
		"mode":     schema.StringAttribute{Required: true},
		"excepted": schema.SetAttribute{Optional: true, Computed: true, ElementType: types.StringType},
	}}
	objType := sch.Type().TerraformType(ctx)
	setType := tftypes.Set{ElementType: tftypes.String}
	raw := func(mode any, elems ...string) tftypes.Value {
		values := make([]tftypes.Value, len(elems))
		for i, e := range elems {
			values[i] = tftypes.NewValue(tftypes.String, e)
		}
		return tftypes.NewValue(objType, map[string]tftypes.Value{
			"mode":     tftypes.NewValue(tftypes.String, mode),
			"excepted": tftypes.NewValue(setType, values),
		})
	}
	set := func(elems ...string) types.Set {
		values := make([]attr.Value, len(elems))
		for i, e := range elems {
			values[i] = types.StringValue(e)
		}
		return types.SetValueMust(types.StringType, values)
	}
	modifier := planmodifiers.SetSuppressServerAdditionsIgnoreCase("date", "server").UnlessSiblingChanges("mode")

	cases := []struct {
		name       string
		configMode any
		stateMode  any
		wantState  bool
	}{
		{name: "sibling unchanged", configMode: "hide", stateMode: "hide", wantState: true},
		{name: "sibling differs by case only", configMode: "Hide", stateMode: "hide", wantState: true},
		{name: "sibling changed", configMode: "show", stateMode: "hide"},
		{name: "sibling unknown in config", configMode: tftypes.UnknownValue, stateMode: "hide"},
		{name: "sibling null in state", configMode: "hide", stateMode: nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			config, state := set("A"), set("a", "date", "server")
			resp := &planmodifier.SetResponse{PlanValue: config}
			modifier.PlanModifySet(ctx, planmodifier.SetRequest{
				Path:        path.Root("excepted"),
				Config:      tfsdk.Config{Schema: sch, Raw: raw(tc.configMode, "A")},
				State:       tfsdk.State{Schema: sch, Raw: raw(tc.stateMode, "a", "date", "server")},
				ConfigValue: config, PlanValue: config, StateValue: state,
			}, resp)
			want := config
			if tc.wantState {
				want = state
			}
			if !resp.PlanValue.Equal(want) {
				t.Errorf("plan = %v, want %v", resp.PlanValue, want)
			}
		})
	}
}
