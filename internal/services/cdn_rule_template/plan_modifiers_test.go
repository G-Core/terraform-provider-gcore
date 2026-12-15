package cdn_rule_template_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"

	"github.com/G-Core/terraform-provider-gcore/internal/services/cdn_rule_template"
)

// TestComputedAttributesKeepState guards against a template update that changes
// nothing. Terraform plans an option as removed when the config leaves it out
// and all its fields are required. The framework then plans every computed
// attribute the config does not set as unknown, unless a plan modifier carries
// its value over from state. Attributes added to the spec later must get one
// too.
func TestComputedAttributesKeepState(t *testing.T) {
	t.Parallel()

	s := cdn_rule_template.ResourceSchema(context.Background())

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
