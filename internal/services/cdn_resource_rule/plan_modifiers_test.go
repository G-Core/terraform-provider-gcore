package cdn_resource_rule_test

import (
	"context"
	"math/big"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/G-Core/terraform-provider-gcore/internal/services/cdn_resource_rule"
)

// TestComputedAttributesKeepState guards against a rule update that changes
// nothing. Terraform plans an option as removed when the config leaves it out
// and all its fields are required. The framework then plans every computed
// attribute the config does not set as unknown, unless a plan modifier carries
// its value over from state. Attributes added to the spec later must get one
// too.
func TestComputedAttributesKeepState(t *testing.T) {
	t.Parallel()

	s := cdn_resource_rule.ResourceSchema(context.Background())

	var check func(path string, attr schema.Attribute)
	check = func(path string, attr schema.Attribute) {
		modifiers := 0
		switch a := attr.(type) {
		case schema.SingleNestedAttribute:
			modifiers = len(a.PlanModifiers)
			for name, child := range a.Attributes {
				check(path+"."+name, child)
			}
		case schema.MapAttribute:
			modifiers = len(a.PlanModifiers)
		case schema.SetAttribute:
			modifiers = len(a.PlanModifiers)
		case schema.ListAttribute:
			modifiers = len(a.PlanModifiers)
		case schema.SetNestedAttribute:
			modifiers = len(a.PlanModifiers)
			for name, child := range a.NestedObject.Attributes {
				check(path+"[*]."+name, child)
			}
		case schema.ListNestedAttribute:
			modifiers = len(a.PlanModifiers)
			for name, child := range a.NestedObject.Attributes {
				check(path+"[*]."+name, child)
			}
		case schema.MapNestedAttribute:
			modifiers = len(a.PlanModifiers)
			for name, child := range a.NestedObject.Attributes {
				check(path+"[*]."+name, child)
			}
		case schema.BoolAttribute:
			modifiers = len(a.PlanModifiers)
			if a.Default != nil {
				return
			}
		case schema.Int64Attribute:
			modifiers = len(a.PlanModifiers)
			if a.Default != nil {
				return
			}
		case schema.StringAttribute:
			modifiers = len(a.PlanModifiers)
			if a.Default != nil {
				return
			}
		default:
			t.Errorf("%s: attribute type %T is not covered by this test", path, attr)
			return
		}
		if attr.IsComputed() && modifiers == 0 {
			t.Errorf("%s: computed attribute has no plan modifier", path)
		}
	}
	for name, attr := range s.Attributes {
		check(name, attr)
	}
}

// TestOriginProtocolPlan checks the plan for the read-only origin_protocol.
// The API derives it from other settings, also from the parent CDN resource
// and the origin group, which can change in the same apply. So the state
// value is kept only when the plan changes nothing else.
func TestOriginProtocolPlan(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	s := cdn_resource_rule.ResourceSchema(ctx)
	objType := s.Type().TerraformType(ctx).(tftypes.Object)
	raw := func(name string, override any) tftypes.Value {
		vals := map[string]tftypes.Value{}
		for attr, ty := range objType.AttributeTypes {
			vals[attr] = tftypes.NewValue(ty, nil)
		}
		vals["id"] = tftypes.NewValue(tftypes.Number, big.NewFloat(1))
		vals["name"] = tftypes.NewValue(tftypes.String, name)
		vals["override_origin_protocol"] = tftypes.NewValue(tftypes.String, override)
		vals["origin_protocol"] = tftypes.NewValue(tftypes.String, "HTTPS")
		return tftypes.NewValue(objType, vals)
	}
	null := tftypes.NewValue(objType, nil)
	state := raw("rule", nil)

	for name, tc := range map[string]struct {
		state, plan tftypes.Value
		wantUnknown bool
	}{
		"nothing changed":            {state, raw("rule", nil), false},
		"rule renamed":               {state, raw("renamed", nil), true},
		"override set":               {state, raw("rule", "HTTP"), true},
		"override known after apply": {state, raw("rule", tftypes.UnknownValue), true},
		"create":                     {null, raw("rule", nil), false},
		"destroy":                    {state, null, false},
	} {
		req := resource.ModifyPlanRequest{
			State: tfsdk.State{Raw: tc.state, Schema: s},
			Plan:  tfsdk.Plan{Raw: tc.plan, Schema: s},
		}
		resp := &resource.ModifyPlanResponse{Plan: req.Plan}
		cdn_resource_rule.NewResource().(resource.ResourceWithModifyPlan).ModifyPlan(ctx, req, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("%s: unexpected error: %v", name, resp.Diagnostics)
		}
		if resp.Plan.Raw.IsNull() {
			continue
		}
		var got types.String
		if diags := resp.Plan.GetAttribute(ctx, path.Root("origin_protocol"), &got); diags.HasError() {
			t.Fatalf("%s: unexpected error: %v", name, diags)
		}
		if got.IsUnknown() != tc.wantUnknown {
			t.Errorf("%s: origin_protocol = %v, want unknown = %t", name, got, tc.wantUnknown)
		}
	}
}
