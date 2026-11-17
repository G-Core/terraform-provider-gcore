package cloud_gpu_virtual_cluster

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

// TestReplacementRulesMatchSchema pins the replace-forcing modifiers ModifyPlan
// re-derives (planmodifiers.GPUClusterReplaced, plus its own user_data check),
// so a modifier added, dropped or changed by codegen fails here.
func TestReplacementRulesMatchSchema(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	found := map[string][]string{}
	var walk func(prefix string, attrs map[string]schema.Attribute)
	walk = func(prefix string, attrs map[string]schema.Attribute) {
		for name, a := range attrs {
			p := prefix + name
			for _, d := range modifierDescriptions(ctx, a) {
				l := strings.ToLower(d)
				if strings.Contains(l, "destroy and recreate") || strings.HasPrefix(l, "requires replacement") {
					found[p] = append(found[p], d)
				}
			}
			switch n := a.(type) {
			case schema.SingleNestedAttribute:
				walk(p+".", n.Attributes)
			case schema.ListNestedAttribute:
				walk(p+"[].", n.NestedObject.Attributes)
			case schema.SetNestedAttribute:
				walk(p+"[].", n.NestedObject.Attributes)
			}
		}
	}
	walk("", ResourceSchema(ctx).Attributes)

	expected := map[string]string{
		"flavor":                     "If the value of this attribute changes, Terraform will destroy and recreate the resource.",
		"project_id":                 "If the value of this attribute is configured and changes, Terraform will destroy and recreate the resource.",
		"region_id":                  "If the value of this attribute is configured and changes, Terraform will destroy and recreate the resource.",
		"servers_settings":           "Requires replacement only when user-specified server settings change",
		"servers_settings.user_data": "If the value of this attribute changes, Terraform will destroy and recreate the resource.",
	}
	for p, got := range found {
		want, ok := expected[p]
		if !ok {
			t.Errorf("%s carries a replacement modifier ModifyPlan does not implement: %q", p, got)
			continue
		}
		if len(got) != 1 || got[0] != want {
			t.Errorf("%s: rule changed; ModifyPlan implements %q, schema has %q", p, want, got)
		}
	}
	for p := range expected {
		if _, ok := found[p]; !ok {
			t.Errorf("%s lost its replacement modifier; ModifyPlan still treats it as one", p)
		}
	}
}

// modifierDescriptions returns the descriptions of every plan modifier on a
// schema attribute, whatever its type.
func modifierDescriptions(ctx context.Context, a schema.Attribute) []string {
	mods := reflect.ValueOf(a).FieldByName("PlanModifiers")
	if !mods.IsValid() {
		return nil
	}
	var out []string
	for i := 0; i < mods.Len(); i++ {
		if m, ok := mods.Index(i).Interface().(interface{ Description(context.Context) string }); ok {
			out = append(out, m.Description(ctx))
		}
	}
	return out
}
