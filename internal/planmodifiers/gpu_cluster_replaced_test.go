package planmodifiers_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/G-Core/terraform-provider-gcore/internal/planmodifiers"
)

// gpuClusterSchema has the attributes GPUClusterReplaced reads, shaped as in
// both GPU cluster schemas. Modifiers are left out: GPUClusterReplaced
// re-derives their rules and never runs them.
var gpuClusterSchema = schema.Schema{Attributes: map[string]schema.Attribute{
	"flavor":     schema.StringAttribute{Required: true},
	"project_id": schema.Int64Attribute{Optional: true, Computed: true},
	"region_id":  schema.Int64Attribute{Optional: true, Computed: true},
	"servers_settings": schema.SingleNestedAttribute{Required: true, Attributes: map[string]schema.Attribute{
		"user_data": schema.StringAttribute{Optional: true},
		"name":      schema.StringAttribute{Optional: true},
		"credentials": schema.SingleNestedAttribute{Optional: true, Attributes: map[string]schema.Attribute{
			"username":    schema.StringAttribute{Optional: true},
			"password_wo": schema.StringAttribute{Optional: true, WriteOnly: true},
		}},
	}},
}}

type gpuCluster struct {
	flavor, project, region, userData, name, username, password tftypes.Value
}

var (
	unknownStr = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	unknownNum = tftypes.NewValue(tftypes.Number, tftypes.UnknownValue)
	nullStr    = tftypes.NewValue(tftypes.String, nil)
	nullNum    = tftypes.NewValue(tftypes.Number, nil)
)

func s(v string) tftypes.Value { return tftypes.NewValue(tftypes.String, v) }
func n(v int64) tftypes.Value  { return tftypes.NewValue(tftypes.Number, v) }

func baseCluster() gpuCluster {
	return gpuCluster{flavor: s("f"), project: n(1), region: n(2), userData: s("ud"), name: s("a"), username: s("u"), password: nullStr}
}

func (c gpuCluster) raw(ctx context.Context) tftypes.Value {
	typ := gpuClusterSchema.Type().TerraformType(ctx).(tftypes.Object)
	settingsType := typ.AttributeTypes["servers_settings"].(tftypes.Object)
	credType := settingsType.AttributeTypes["credentials"].(tftypes.Object)
	return tftypes.NewValue(typ, map[string]tftypes.Value{
		"flavor": c.flavor, "project_id": c.project, "region_id": c.region,
		"servers_settings": tftypes.NewValue(settingsType, map[string]tftypes.Value{
			"user_data": c.userData, "name": c.name,
			"credentials": tftypes.NewValue(credType, map[string]tftypes.Value{"username": c.username, "password_wo": c.password}),
		}),
	})
}

func TestGPUClusterReplaced(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	with := func(f func(*gpuCluster)) gpuCluster { c := baseCluster(); f(&c); return c }
	ignore := []string{"credentials.password_wo", "user_data"}

	for name, tc := range map[string]struct {
		plan, config gpuCluster
		noConfig     bool
		want         bool
	}{
		"no change": {plan: baseCluster(), config: baseCluster()},

		// flavor: RequiresReplace on the planned value, config not needed.
		"flavor changed":                {plan: with(func(c *gpuCluster) { c.flavor = s("f2") }), config: with(func(c *gpuCluster) { c.flavor = s("f2") }), want: true},
		"flavor unknown":                {plan: with(func(c *gpuCluster) { c.flavor = unknownStr }), config: with(func(c *gpuCluster) { c.flavor = unknownStr }), want: true},
		"flavor changed, no config":     {plan: with(func(c *gpuCluster) { c.flavor = s("f2") }), noConfig: true, want: true},
		"settings changed, no config":   {plan: with(func(c *gpuCluster) { c.name = s("b") }), noConfig: true},
		"project changed, no config":    {plan: with(func(c *gpuCluster) { c.project = n(9) }), noConfig: true},
		"project changed, configured":   {plan: with(func(c *gpuCluster) { c.project = n(9) }), config: with(func(c *gpuCluster) { c.project = n(9) }), want: true},
		"project changed, unconfigured": {plan: with(func(c *gpuCluster) { c.project = n(9) }), config: with(func(c *gpuCluster) { c.project = nullNum })},
		"project unknown, configured":   {plan: with(func(c *gpuCluster) { c.project = unknownNum }), config: with(func(c *gpuCluster) { c.project = unknownNum }), want: true},
		"region changed, configured":    {plan: with(func(c *gpuCluster) { c.region = n(9) }), config: with(func(c *gpuCluster) { c.region = n(9) }), want: true},
		"region changed, unconfigured":  {plan: with(func(c *gpuCluster) { c.region = n(9) }), config: with(func(c *gpuCluster) { c.region = nullNum })},
		"settings field changed":        {plan: with(func(c *gpuCluster) { c.name = s("b") }), config: with(func(c *gpuCluster) { c.name = s("b") }), want: true},
		"nested settings field changed": {plan: with(func(c *gpuCluster) { c.username = s("u2") }), config: with(func(c *gpuCluster) { c.username = s("u2") }), want: true},
		"settings field unconfigured":   {plan: baseCluster(), config: with(func(c *gpuCluster) { c.name = nullStr })},
		"settings field unknown":        {plan: with(func(c *gpuCluster) { c.name = unknownStr }), config: with(func(c *gpuCluster) { c.name = unknownStr })},
		"ignored field changed":         {plan: with(func(c *gpuCluster) { c.userData = s("ud2") }), config: with(func(c *gpuCluster) { c.userData = s("ud2") })},
		"ignored write-only leaf set":   {plan: baseCluster(), config: with(func(c *gpuCluster) { c.password = s("p") })},
		"ignored leaf beside a change":  {plan: with(func(c *gpuCluster) { c.username = s("u2") }), config: with(func(c *gpuCluster) { c.username = s("u2"); c.password = s("p") }), want: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			plan := tfsdk.Plan{Schema: gpuClusterSchema, Raw: tc.plan.raw(ctx)}
			state := tfsdk.State{Schema: gpuClusterSchema, Raw: baseCluster().raw(ctx)}
			config := tfsdk.Config{}
			if !tc.noConfig {
				config = tfsdk.Config{Schema: gpuClusterSchema, Raw: tc.config.raw(ctx)}
			}
			if got := planmodifiers.GPUClusterReplaced(ctx, plan, state, config, ignore...); got != tc.want {
				t.Errorf("GPUClusterReplaced = %v, want %v", got, tc.want)
			}
		})
	}
}
