package cloud_instance

import (
	"context"
	"reflect"
	"testing"

	"github.com/G-Core/terraform-provider-gcore/internal/importadoption/adoptiontest"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// servergroup_id is the only Terraform input for placement-group membership.
// gcore_cloud_placement_group.instances is read-only, so this attribute must
// stay configurable and keep its API name.
func TestServergroupIDIsTheMembershipInput(t *testing.T) {
	t.Parallel()

	attrs := ResourceSchema(context.Background()).Attributes

	attr, ok := attrs["servergroup_id"].(rschema.StringAttribute)
	if !ok {
		t.Fatalf("servergroup_id is %T, want a string attribute", attrs["servergroup_id"])
	}
	if !attr.Optional || attr.Computed || attr.Required {
		t.Errorf("servergroup_id: optional=%t computed=%t required=%t, want optional only",
			attr.Optional, attr.Computed, attr.Required)
	}

	if _, ok := attrs["placement_group_id"]; ok {
		t.Error("placement_group_id must not exist; servergroup_id keeps its API name")
	}

	field, ok := reflect.TypeOf(CloudInstanceModel{}).FieldByName("ServergroupID")
	if !ok {
		t.Fatal("CloudInstanceModel has no ServergroupID field")
	}
	if got := field.Tag.Get("tfsdk"); got != "servergroup_id" {
		t.Errorf("tfsdk tag = %q, want servergroup_id", got)
	}
	if got := field.Tag.Get("json"); got != "servergroup_id,optional,no_refresh" {
		t.Errorf("json tag = %q, want servergroup_id,optional,no_refresh", got)
	}
}

var servergroupProbeType = tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}

func servergroupStringValue(v *string) types.String {
	if v == nil {
		return types.StringNull()
	}
	return types.StringValue(*v)
}

// planServergroupID runs the real servergroup_id plan modifiers from the
// schema against one transition and reports whether they plan a replacement.
func planServergroupID(t *testing.T, prior, planned *string, marker []byte) bool {
	t.Helper()

	ctx := context.Background()
	attr := ResourceSchema(ctx).Attributes["servergroup_id"].(rschema.StringAttribute)
	live := tftypes.NewValue(servergroupProbeType, map[string]tftypes.Value{})

	req := planmodifier.StringRequest{
		State:      tfsdk.State{Raw: live},
		Plan:       tfsdk.Plan{Raw: live},
		StateValue: servergroupStringValue(prior),
		PlanValue:  servergroupStringValue(planned),
	}
	if marker != nil {
		private := adoptiontest.NewPrivate(t, &req)
		if diags := private.SetKey(ctx, importAdoptionPrivateKey, marker); diags.HasError() {
			t.Fatalf("SetKey: %v", diags)
		}
	}

	resp := &planmodifier.StringResponse{PlanValue: req.PlanValue}
	for _, modifier := range attr.PlanModifiers {
		modifier.PlanModifyString(ctx, req, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("PlanModifyString: %v", resp.Diagnostics)
		}
	}

	return resp.RequiresReplace
}

// servergroup_id changes in place: Update removes the instance from the old
// group and adds it to the new one. A reseal that restores the generated
// RequiresReplace would make every membership change recreate the instance,
// including the move away from the placement group's old instances attribute.
func TestServergroupIDChangesInPlace(t *testing.T) {
	t.Parallel()

	one, two := "sg-1", "sg-2"

	tests := []struct {
		name           string
		prior, planned *string
	}{
		{name: "unchanged membership", prior: &one, planned: &one},
		{name: "unset on both sides"},
		{name: "moving to another group", prior: &one, planned: &two},
		{name: "leaving the group", prior: &one, planned: nil},
		{name: "joining a group after creation", prior: nil, planned: &one},
	}

	markers := map[string][]byte{
		"no import":            nil,
		"adoption pending":     importAdoptionValuePending,
		"adoption window used": importAdoptionValueSpent,
	}

	for _, tt := range tests {
		for markerName, marker := range markers {
			t.Run(tt.name+"/"+markerName, func(t *testing.T) {
				t.Parallel()

				if planServergroupID(t, tt.prior, tt.planned, marker) {
					t.Error("servergroup_id planned a replacement, want an in-place update")
				}
			})
		}
	}
}

// servergroup_id is applied by Update, not adopted, so the import adoption
// warning must not list it
func TestServergroupIDIsNotAdopted(t *testing.T) {
	t.Parallel()

	plan := CloudInstanceModel{ServergroupID: types.StringValue("sg-1")}
	if adopted := adoptedCreateOnlyAttributes(plan, CloudInstanceModel{}); len(adopted) != 0 {
		t.Errorf("adopted = %v, want none", adopted)
	}
}
