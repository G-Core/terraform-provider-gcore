package cloud_file_share

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestGracePeriodValidator(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		value   types.String
		wantErr bool
	}{
		"null":                      {value: types.StringNull()},
		"unknown":                   {value: types.StringUnknown()},
		"seven days":                {value: types.StringValue("7 00:00:00")},
		"zero days":                 {value: types.StringValue("0 12:30:59")},
		"maximum":                   {value: types.StringValue("365 00:00:00")},
		"leading zero in day count": {value: types.StringValue("07 00:00:00"), wantErr: true},
		"one hour digit":            {value: types.StringValue("7 0:00:00"), wantErr: true},
		"hour out of range":         {value: types.StringValue("7 24:00:00"), wantErr: true},
		"no day count":              {value: types.StringValue("12:00:00"), wantErr: true},
		"over maximum by an hour":   {value: types.StringValue("365 01:00:00"), wantErr: true},
		"over maximum in days":      {value: types.StringValue("366 00:00:00"), wantErr: true},
		"huge day count":            {value: types.StringValue("99999999999999999999 00:00:00"), wantErr: true},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			req := validator.StringRequest{Path: path.Root("grace_period"), ConfigValue: tt.value}
			resp := &validator.StringResponse{}
			gracePeriodValidator{}.ValidateString(context.Background(), req, resp)

			if got := resp.Diagnostics.HasError(); got != tt.wantErr {
				t.Errorf("got error %v, want %v: %v", got, tt.wantErr, resp.Diagnostics)
			}
		})
	}
}

// testObject returns a value of type typ with the given attributes and every
// other attribute null.
func testObject(typ tftypes.Type, attrs map[string]tftypes.Value) tftypes.Value {
	obj := typ.(tftypes.Object)
	vals := make(map[string]tftypes.Value, len(obj.AttributeTypes))
	for name, attrType := range obj.AttributeTypes {
		if v, ok := attrs[name]; ok {
			vals[name] = v
		} else {
			vals[name] = tftypes.NewValue(attrType, nil)
		}
	}
	return tftypes.NewValue(typ, vals)
}

// testQuotaChild returns a default quota object: null for nil, unknown for
// tftypes.UnknownValue, or an object with the given attributes.
func testQuotaChild(typ tftypes.Type, v any) tftypes.Value {
	switch v := v.(type) {
	case nil:
		return tftypes.NewValue(typ, nil)
	case map[string]tftypes.Value:
		return testObject(typ, v)
	default:
		return tftypes.NewValue(typ, v)
	}
}

// testQuotaConfig returns a file share config with the given default user and
// group quotas, as accepted by testQuotaChild. typeName nil leaves type_name
// unset.
func testQuotaConfig(t *testing.T, typeName any, size int64, userQuota, groupQuota any) tfsdk.Config {
	t.Helper()
	ctx := context.Background()
	s := ResourceSchema(ctx)
	rootType := s.Type().TerraformType(ctx).(tftypes.Object)
	settingsType := rootType.AttributeTypes["share_settings"].(tftypes.Object)
	quotaType := settingsType.AttributeTypes["quota"].(tftypes.Object)

	quota := testObject(quotaType, map[string]tftypes.Value{
		"default_user_quota":  testQuotaChild(quotaType.AttributeTypes["default_user_quota"], userQuota),
		"default_group_quota": testQuotaChild(quotaType.AttributeTypes["default_group_quota"], groupQuota),
	})
	settings := testObject(settingsType, map[string]tftypes.Value{"quota": quota})
	root := testObject(rootType, map[string]tftypes.Value{
		"name":           tftypes.NewValue(tftypes.String, "share"),
		"protocol":       tftypes.NewValue(tftypes.String, "NFS"),
		"size":           tftypes.NewValue(tftypes.Number, size),
		"type_name":      tftypes.NewValue(tftypes.String, typeName),
		"share_settings": settings,
	})
	return tfsdk.Config{Schema: s, Raw: root}
}

func TestQuotaValidator(t *testing.T) {
	t.Parallel()

	num := func(v any) tftypes.Value { return tftypes.NewValue(tftypes.Number, v) }
	str := func(v any) tftypes.Value { return tftypes.NewValue(tftypes.String, v) }

	tests := map[string]struct {
		typeName   any
		size       int64
		userQuota  any
		groupQuota any
		wantPath   path.Path
	}{
		"valid limits": {
			typeName:  "vast",
			size:      1,
			userQuota: map[string]tftypes.Value{"hard_limit": num(bytesPerGiB), "soft_limit": num(1024), "grace_period": str("7 00:00:00")},
		},
		"unknown limits are skipped": {
			typeName:  "vast",
			size:      1,
			userQuota: map[string]tftypes.Value{"hard_limit": num(tftypes.UnknownValue), "soft_limit": num(tftypes.UnknownValue)},
		},
		"type_name omitted": {
			size:      1,
			userQuota: map[string]tftypes.Value{"hard_limit": num(1024)},
			wantPath:  path.Root("share_settings").AtName("quota"),
		},
		"hard_limit more than size": {
			typeName:  "vast",
			size:      1,
			userQuota: map[string]tftypes.Value{"hard_limit": num(bytesPerGiB + 1)},
			wantPath:  path.Root("share_settings").AtName("quota").AtName("default_user_quota").AtName("hard_limit"),
		},
		"soft_limit more than hard_limit": {
			typeName:  "vast",
			size:      1,
			userQuota: map[string]tftypes.Value{"hard_limit": num(1024), "soft_limit": num(2048)},
			wantPath:  path.Root("share_settings").AtName("quota").AtName("default_user_quota").AtName("soft_limit"),
		},
		"grace_period without soft_limit": {
			typeName:  "vast",
			size:      1,
			userQuota: map[string]tftypes.Value{"hard_limit": num(1024), "grace_period": str("7 00:00:00")},
			wantPath:  path.Root("share_settings").AtName("quota").AtName("default_user_quota").AtName("grace_period"),
		},
		"unknown grace_period without soft_limit is skipped": {
			typeName:  "vast",
			size:      1,
			userQuota: map[string]tftypes.Value{"hard_limit": num(1024), "grace_period": str(tftypes.UnknownValue)},
		},
		"unknown quota objects are skipped": {
			typeName:   "vast",
			size:       1,
			userQuota:  tftypes.UnknownValue,
			groupQuota: tftypes.UnknownValue,
		},
		"a known quota is checked next to an unknown one": {
			typeName:   "vast",
			size:       1,
			userQuota:  tftypes.UnknownValue,
			groupQuota: map[string]tftypes.Value{"hard_limit": num(1024), "soft_limit": num(2048)},
			wantPath:   path.Root("share_settings").AtName("quota").AtName("default_group_quota").AtName("soft_limit"),
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			req := resource.ValidateConfigRequest{Config: testQuotaConfig(t, tt.typeName, tt.size, tt.userQuota, tt.groupQuota)}
			resp := &resource.ValidateConfigResponse{}
			(&quotaValidator{}).ValidateResource(context.Background(), req, resp)

			if len(tt.wantPath.Steps()) == 0 {
				if resp.Diagnostics.HasError() {
					t.Fatalf("unexpected error: %v", resp.Diagnostics)
				}
				return
			}
			if resp.Diagnostics.ErrorsCount() != 1 {
				t.Fatalf("got %d errors, want 1: %v", resp.Diagnostics.ErrorsCount(), resp.Diagnostics)
			}
			d, ok := resp.Diagnostics.Errors()[0].(interface{ Path() path.Path })
			if !ok || !d.Path().Equal(tt.wantPath) {
				t.Errorf("got error %v, want it at %s", resp.Diagnostics.Errors()[0], tt.wantPath)
			}
		})
	}
}

// TestQuotaValidatorReportsBothDefaults checks that an error in the user quota
// does not hide an error in the group quota.
func TestQuotaValidatorReportsBothDefaults(t *testing.T) {
	t.Parallel()

	num := func(v any) tftypes.Value { return tftypes.NewValue(tftypes.Number, v) }
	invalid := map[string]tftypes.Value{"hard_limit": num(1024), "soft_limit": num(2048)}

	req := resource.ValidateConfigRequest{Config: testQuotaConfig(t, "vast", 1, invalid, invalid)}
	resp := &resource.ValidateConfigResponse{}
	(&quotaValidator{}).ValidateResource(context.Background(), req, resp)

	quotaPath := path.Root("share_settings").AtName("quota")
	want := []path.Path{
		quotaPath.AtName("default_user_quota").AtName("soft_limit"),
		quotaPath.AtName("default_group_quota").AtName("soft_limit"),
	}
	errs := resp.Diagnostics.Errors()
	if len(errs) != len(want) {
		t.Fatalf("got %d errors, want %d: %v", len(errs), len(want), resp.Diagnostics)
	}
	for i, p := range want {
		d, ok := errs[i].(interface{ Path() path.Path })
		if !ok || !d.Path().Equal(p) {
			t.Errorf("error %d: got %v, want it at %s", i, errs[i], p)
		}
	}
}

var (
	testQuotaLimitType = tftypes.Object{AttributeTypes: map[string]tftypes.Type{"hard_limit": tftypes.Number}}
	testQuotaType      = tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"default_user_quota":  testQuotaLimitType,
		"default_group_quota": testQuotaLimitType,
	}}
	testShareSettingsType = tftypes.Object{AttributeTypes: map[string]tftypes.Type{"quota": testQuotaType}}
	testQuotaResourceType = tftypes.Object{AttributeTypes: map[string]tftypes.Type{"share_settings": testShareSettingsType}}
)

// testQuotaResource builds a resource value with the given quota. Each default
// is nil for null, tftypes.UnknownValue or a hard limit.
func testQuotaResource(quota tftypes.Value) tftypes.Value {
	return tftypes.NewValue(testQuotaResourceType, map[string]tftypes.Value{
		"share_settings": tftypes.NewValue(testShareSettingsType, map[string]tftypes.Value{"quota": quota}),
	})
}

func testQuota(user, group any) tftypes.Value {
	limit := func(v any) tftypes.Value {
		if v == nil || v == tftypes.UnknownValue {
			return tftypes.NewValue(testQuotaLimitType, v)
		}
		return tftypes.NewValue(testQuotaLimitType, map[string]tftypes.Value{"hard_limit": tftypes.NewValue(tftypes.Number, v)})
	}
	return tftypes.NewValue(testQuotaType, map[string]tftypes.Value{
		"default_user_quota":  limit(user),
		"default_group_quota": limit(group),
	})
}

func TestRejectEmptyQuotaOnCreate(t *testing.T) {
	t.Parallel()

	noState := tftypes.NewValue(testQuotaResourceType, nil)
	empty := testQuotaResource(testQuota(nil, nil))

	tests := map[string]struct {
		state   tftypes.Value
		config  tftypes.Value
		wantErr bool
	}{
		"create with empty quota":       {state: noState, config: empty, wantErr: true},
		"update with empty quota":       {state: empty, config: empty},
		"create with user default":      {state: noState, config: testQuotaResource(testQuota(1024, nil))},
		"create with group default":     {state: noState, config: testQuotaResource(testQuota(nil, 1024))},
		"create with unknown default":   {state: noState, config: testQuotaResource(testQuota(tftypes.UnknownValue, nil))},
		"create without quota":          {state: noState, config: testQuotaResource(tftypes.NewValue(testQuotaType, nil))},
		"create with unknown quota":     {state: noState, config: testQuotaResource(tftypes.NewValue(testQuotaType, tftypes.UnknownValue))},
		"create without share_settings": {state: noState, config: tftypes.NewValue(testQuotaResourceType, map[string]tftypes.Value{"share_settings": tftypes.NewValue(testShareSettingsType, nil)})},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			req := resource.ModifyPlanRequest{
				State:  tfsdk.State{Raw: tt.state},
				Config: tfsdk.Config{Raw: tt.config},
				Plan:   tfsdk.Plan{Raw: tt.config},
			}
			resp := &resource.ModifyPlanResponse{Plan: tfsdk.Plan{Raw: tt.config}}

			rejectEmptyQuotaOnCreate(req, resp)

			if got := resp.Diagnostics.HasError(); got != tt.wantErr {
				t.Errorf("got error %v, want %v: %v", got, tt.wantErr, resp.Diagnostics)
			}
		})
	}
}
