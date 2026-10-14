package cloud_gpu_virtual_cluster

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// TestServersSettingsImportedPasswordDoesNotReplace runs the schema's own
// servers_settings modifiers on post-import values: state has the username but
// no password (write-only) and no version. The configured password_wo alone
// must not ask for a replacement; a changed username still must.
func TestServersSettingsImportedPasswordDoesNotReplace(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	a, diags := ResourceSchema(ctx).AttributeAtPath(ctx, path.Root("servers_settings"))
	if diags.HasError() {
		t.Fatalf("servers_settings attribute: %v", diags)
	}
	ss := a.(schema.SingleNestedAttribute)
	ssTypes := ss.GetType().(types.ObjectType).AttrTypes
	credTypes := ssTypes["credentials"].(types.ObjectType).AttrTypes

	null := func(typ attr.Type) attr.Value {
		v, err := typ.ValueFromTerraform(ctx, tftypes.NewValue(typ.TerraformType(ctx), nil))
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	settings := func(creds map[string]attr.Value) types.Object {
		c := map[string]attr.Value{}
		for name, typ := range credTypes {
			c[name] = null(typ)
		}
		for name, v := range creds {
			c[name] = v
		}
		s := map[string]attr.Value{}
		for name, typ := range ssTypes {
			s[name] = null(typ)
		}
		s["credentials"] = types.ObjectValueMust(credTypes, c)
		return types.ObjectValueMust(ssTypes, s)
	}

	state := settings(map[string]attr.Value{"username": types.StringValue("ubuntu")})
	for name, tc := range map[string]struct {
		config         types.Object
		expectsReplace bool
	}{
		"imported config, no version": {settings(map[string]attr.Value{
			"username": types.StringValue("ubuntu"), "password_wo": types.StringValue("secret-password"),
		}), false},
		"username changed": {settings(map[string]attr.Value{
			"username": types.StringValue("admin"), "password_wo": types.StringValue("secret-password"),
		}), true},
		"version added": {settings(map[string]attr.Value{
			"username": types.StringValue("ubuntu"), "password_wo": types.StringValue("secret-password"),
			"password_wo_version": types.Int64Value(1),
		}), true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			req := planmodifier.ObjectRequest{Path: path.Root("servers_settings"), StateValue: state, ConfigValue: tc.config, PlanValue: tc.config}
			resp := &planmodifier.ObjectResponse{PlanValue: tc.config}
			for _, m := range ss.ObjectPlanModifiers() {
				m.PlanModifyObject(ctx, req, resp)
			}
			if resp.RequiresReplace != tc.expectsReplace {
				t.Errorf("RequiresReplace = %v, want %v", resp.RequiresReplace, tc.expectsReplace)
			}
		})
	}
}
