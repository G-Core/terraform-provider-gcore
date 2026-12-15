package planmodifiers_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/G-Core/terraform-provider-gcore/internal/planmodifiers"
)

func TestUseEmptyStateWhenConfigNull(t *testing.T) {
	t.Parallel()

	testSchema := schema.Schema{
		Attributes: map[string]schema.Attribute{
			"cache": schema.SingleNestedAttribute{
				Optional: true,
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"value": schema.StringAttribute{Optional: true, Computed: true},
				},
			},
		},
	}
	cacheType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"value": tftypes.String}}
	rootType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"cache": cacheType}}

	// configWith builds a config whose cache object holds the given value.
	configWith := func(value any) tfsdk.Config {
		return tfsdk.Config{Schema: testSchema, Raw: tftypes.NewValue(rootType, map[string]tftypes.Value{
			"cache": tftypes.NewValue(cacheType, map[string]tftypes.Value{"value": tftypes.NewValue(tftypes.String, value)}),
		})}
	}
	configWithoutParent := tfsdk.Config{Schema: testSchema, Raw: tftypes.NewValue(rootType, map[string]tftypes.Value{
		"cache": tftypes.NewValue(cacheType, nil),
	})}

	cases := map[string]struct {
		config      tfsdk.Config
		configValue types.String
		state       types.String
		plan        types.String
		want        types.String
	}{
		"left out, state empty": {
			config: configWith(nil), configValue: types.StringNull(),
			state: types.StringValue(""), plan: types.StringUnknown(), want: types.StringValue(""),
		},
		"left out, state empty, plan null": {
			config: configWith(nil), configValue: types.StringNull(),
			state: types.StringValue(""), plan: types.StringNull(), want: types.StringValue(""),
		},
		"left out, state has a value": {
			config: configWith(nil), configValue: types.StringNull(),
			state: types.StringValue("1d"), plan: types.StringValue("1d"), want: types.StringNull(),
		},
		"left out, state null": {
			config: configWith(nil), configValue: types.StringNull(),
			state: types.StringNull(), plan: types.StringUnknown(), want: types.StringNull(),
		},
		"set in config": {
			config: configWith("1d"), configValue: types.StringValue("1d"),
			state: types.StringValue(""), plan: types.StringValue("1d"), want: types.StringValue("1d"),
		},
		"set to empty in config": {
			config: configWith(""), configValue: types.StringValue(""),
			state: types.StringNull(), plan: types.StringValue(""), want: types.StringValue(""),
		},
		"unknown in config": {
			config: configWith(tftypes.UnknownValue), configValue: types.StringUnknown(),
			state: types.StringValue(""), plan: types.StringUnknown(), want: types.StringUnknown(),
		},
		"parent left out, plan keeps state": {
			config: configWithoutParent, configValue: types.StringNull(),
			state: types.StringValue("1d"), plan: types.StringValue("1d"), want: types.StringValue("1d"),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			resp := &planmodifier.StringResponse{PlanValue: tc.plan}
			planmodifiers.UseEmptyStateWhenConfigNull().PlanModifyString(context.Background(), planmodifier.StringRequest{
				Path:        path.Root("cache").AtName("value"),
				Config:      tc.config,
				ConfigValue: tc.configValue,
				StateValue:  tc.state,
				PlanValue:   tc.plan,
			}, resp)

			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected error: %s", resp.Diagnostics.Errors())
			}
			if !resp.PlanValue.Equal(tc.want) {
				t.Fatalf("got %s, want %s", resp.PlanValue, tc.want)
			}
		})
	}
}
