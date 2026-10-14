package cloud_gpu_baremetal_cluster

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TestCredentialsWithoutVersionIsValid pins that username + password_wo with no
// password_wo_version passes every credentials validator in the schema. An
// imported cluster has no version in state, so requiring one would break the
// first plan after import.
func TestCredentialsWithoutVersionIsValid(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	p := path.Root("servers_settings").AtName("credentials")

	a, diags := ResourceSchema(ctx).AttributeAtPath(ctx, p)
	if diags.HasError() {
		t.Fatalf("credentials attribute: %v", diags)
	}
	creds := a.(schema.SingleNestedAttribute)
	if creds.Attributes["password_wo_version"].IsRequired() {
		t.Fatal("password_wo_version must stay optional")
	}

	attrTypes := creds.GetType().(types.ObjectType).AttrTypes
	vals := map[string]attr.Value{}
	for name, typ := range attrTypes {
		switch typ {
		case types.StringType:
			vals[name] = types.StringNull()
		case types.Int64Type:
			vals[name] = types.Int64Null()
		default:
			t.Fatalf("unexpected credentials attribute type %s: %s", name, typ)
		}
	}
	vals["username"] = types.StringValue("ubuntu")
	vals["password_wo"] = types.StringValue("secret-password")
	obj, d := types.ObjectValue(attrTypes, vals)
	if d.HasError() {
		t.Fatalf("building credentials: %v", d)
	}

	for _, v := range creds.ObjectValidators() {
		resp := &validator.ObjectResponse{}
		v.ValidateObject(ctx, validator.ObjectRequest{Path: p, ConfigValue: obj}, resp)
		if resp.Diagnostics.HasError() {
			t.Errorf("%T rejects credentials without password_wo_version: %v", v, resp.Diagnostics)
		}
	}
}
