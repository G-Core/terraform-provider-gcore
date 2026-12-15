package cloud_gpu_virtual_cluster

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func fileShareAttr(t *testing.T, name string) schema.StringAttribute {
	t.Helper()
	ss := ResourceSchema(context.Background()).Attributes["servers_settings"].(schema.SingleNestedAttribute)
	fs := ss.Attributes["file_shares"].(schema.ListNestedAttribute)
	return fs.NestedObject.Attributes[name].(schema.StringAttribute)
}

func validateString(attr schema.StringAttribute, v types.String) bool {
	req := validator.StringRequest{Path: path.Root("x"), ConfigValue: v}
	for _, val := range attr.Validators {
		resp := &validator.StringResponse{}
		val.ValidateString(context.Background(), req, resp)
		if resp.Diagnostics.HasError() {
			return false
		}
	}
	return true
}

func TestFileSharesValidators(t *testing.T) {
	t.Parallel()
	cases := []struct {
		attr  string
		value types.String
		ok    bool
	}{
		{"id", types.StringValue("b5152a78-df7a-497c-a816-094e6a45993a"), true},
		{"id", types.StringValue("not-a-uuid"), false},
		{"id", types.StringValue("B5152A78-DF7A-497C-A816-094E6A45993A"), false},
		{"id", types.StringValue(""), false},
		{"id", types.StringUnknown(), true},
		{"mount_path", types.StringValue("/mnt/vast"), true},
		{"mount_path", types.StringValue("/data"), true},
		{"mount_path", types.StringValue("/mnt/vast/"), true},
		{"mount_path", types.StringValue("mnt/vast"), false},
		{"mount_path", types.StringValue(""), false},
		{"mount_path", types.StringValue("/"), true},
		{"mount_path", types.StringUnknown(), true},
	}
	for _, c := range cases {
		if got := validateString(fileShareAttr(t, c.attr), c.value); got != c.ok {
			t.Errorf("%s = %s: valid = %v, want %v", c.attr, c.value, got, c.ok)
		}
	}
}
