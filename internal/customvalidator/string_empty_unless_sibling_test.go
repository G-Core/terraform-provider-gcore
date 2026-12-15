package customvalidator_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/G-Core/terraform-provider-gcore/internal/customvalidator"
)

func TestStringEmptyUnlessSibling(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	sch := schema.Schema{Attributes: map[string]schema.Attribute{
		"sni_type":        schema.StringAttribute{Optional: true},
		"custom_hostname": schema.StringAttribute{Optional: true},
	}}
	objType := sch.Type().TerraformType(ctx)

	cases := []struct {
		name      string
		hostname  any
		sniType   any
		wantError bool
	}{
		{name: "set with the matching sibling", hostname: "origin.example.com", sniType: "custom"},
		{name: "sibling differs by case only", hostname: "origin.example.com", sniType: "Custom"},
		{name: "set with another sibling value", hostname: "origin.example.com", sniType: "dynamic", wantError: true},
		{name: "set with an unset sibling", hostname: "origin.example.com", sniType: nil, wantError: true},
		{name: "set with an unknown sibling", hostname: "origin.example.com", sniType: tftypes.UnknownValue},
		{name: "empty with another sibling value", hostname: "", sniType: "dynamic"},
		{name: "unset with another sibling value", hostname: nil, sniType: "dynamic"},
		{name: "unknown with another sibling value", hostname: tftypes.UnknownValue, sniType: "dynamic"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			config := tfsdk.Config{Schema: sch, Raw: tftypes.NewValue(objType, map[string]tftypes.Value{
				"sni_type":        tftypes.NewValue(tftypes.String, tc.sniType),
				"custom_hostname": tftypes.NewValue(tftypes.String, tc.hostname),
			})}
			var value types.String
			if diags := config.GetAttribute(ctx, path.Root("custom_hostname"), &value); diags.HasError() {
				t.Fatalf("reading the test config: %v", diags)
			}

			req := validator.StringRequest{Path: path.Root("custom_hostname"), ConfigValue: value, Config: config}
			resp := &validator.StringResponse{}
			customvalidator.StringEmptyUnlessSibling("sni_type", "custom").ValidateString(ctx, req, resp)

			if got := resp.Diagnostics.HasError(); got != tc.wantError {
				t.Fatalf("error = %v, want %v: %v", got, tc.wantError, resp.Diagnostics)
			}
		})
	}
}
