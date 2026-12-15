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
// servers_settings modifiers on password credentials. The configured
// password_wo (write-only, always null in state) alone must not ask for a
// replacement; a changed username or password_wo_version still must.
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

	u := types.StringValue("ubuntu")
	pw := types.StringValue("secret-password")
	v1 := types.Int64Value(1)
	created := settings(map[string]attr.Value{"username": u, "password_wo_version": v1})
	imported := settings(map[string]attr.Value{"username": u})
	for name, tc := range map[string]struct {
		state, config  types.Object
		expectsReplace bool
	}{
		// Terraform-created cluster: the password is write-only, so it is
		// configured but null in state; that alone must not replace.
		"created, unchanged":        {created, settings(map[string]attr.Value{"username": u, "password_wo": pw, "password_wo_version": v1}), false},
		"created, version bumped":   {created, settings(map[string]attr.Value{"username": u, "password_wo": pw, "password_wo_version": types.Int64Value(2)}), true},
		"created, username changed": {created, settings(map[string]attr.Value{"username": types.StringValue("admin"), "password_wo": pw, "password_wo_version": v1}), true},
		// Imported cluster under ignore_changes = [servers_settings.credentials]:
		// core hands the provider the prior credentials as config.
		"imported, ignore_changes": {imported, imported, false},
		// Imported cluster without ignore_changes: the configured version is
		// not in state, so the cluster is replaced (the documented warning).
		"imported, no ignore_changes": {imported, settings(map[string]attr.Value{"username": u, "password_wo": pw, "password_wo_version": v1}), true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			req := planmodifier.ObjectRequest{Path: path.Root("servers_settings"), StateValue: tc.state, ConfigValue: tc.config, PlanValue: tc.config}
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
