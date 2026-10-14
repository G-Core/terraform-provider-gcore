package cloud_gpu_virtual_cluster

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/option"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	udReal   = "#cloud-config\nruncmd: [echo hi]\npasswd: s3cret-value\n"
	udMasked = "#cloud-config\nruncmd: [echo hi]\npasswd: ******\n"
	udPlain  = "#!/bin/bash\necho hi\n"
)

func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// clusterWithUserData is clusterWithCredentials plus user_data and an id.
func clusterWithUserData(ctx context.Context, userData string) tftypes.Value {
	base := clusterWithCredentials(ctx, map[string]tftypes.Value{"ssh_key_name": tftypes.NewValue(tftypes.String, "k1")})
	var vals, settings map[string]tftypes.Value
	_ = base.As(&vals)
	_ = vals["servers_settings"].As(&settings)
	settings["user_data"] = tftypes.NewValue(tftypes.String, userData)
	vals["servers_settings"] = tftypes.NewValue(vals["servers_settings"].Type(), settings)
	vals["id"] = tftypes.NewValue(tftypes.String, "c1")
	return tftypes.NewValue(base.Type(), vals)
}

// TestUserDataReplaceRules runs the schema's own user_data and servers_settings
// modifiers, in order, as the framework does.
func TestUserDataReplaceRules(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	sch := ResourceSchema(ctx)
	a, diags := sch.AttributeAtPath(ctx, path.Root("servers_settings").AtName("user_data"))
	if diags.HasError() {
		t.Fatal(diags)
	}
	userDataAttr := a.(schema.StringAttribute)
	ss := sch.Attributes["servers_settings"].(schema.SingleNestedAttribute)
	ssType := ss.GetType()

	settingsOf := func(raw tftypes.Value) types.Object {
		var vals map[string]tftypes.Value
		_ = raw.As(&vals)
		v, err := ssType.ValueFromTerraform(ctx, vals["servers_settings"])
		if err != nil {
			t.Fatal(err)
		}
		return v.(types.Object)
	}

	for name, tc := range map[string]struct {
		config, state string
		wantPlan      string
		wantReplace   bool
	}{
		"plain config, base64 state":     {udPlain, b64(udPlain), b64(udPlain), false},
		"base64 config, plain state":     {b64(udPlain), udPlain, udPlain, false},
		"unchanged":                      {udPlain, udPlain, udPlain, false},
		"real change replaces":           {"#!/bin/bash\necho bye\n", udPlain, "#!/bin/bash\necho bye\n", true},
		"real change, base64 state":      {"#!/bin/bash\necho bye\n", b64(udPlain), "#!/bin/bash\necho bye\n", true},
		"masked-only change keeps prior": {udReal, udMasked, udMasked, false},
		"masked prior, real edit":        {strings.Replace(udReal, "hi", "bye", 1), udMasked, strings.Replace(udReal, "hi", "bye", 1), true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			stateRaw := clusterWithUserData(ctx, tc.state)
			configRaw := clusterWithUserData(ctx, tc.config)
			state := tfsdk.State{Raw: stateRaw, Schema: sch}
			plan := tfsdk.Plan{Raw: configRaw, Schema: sch}

			req := planmodifier.StringRequest{
				Path: path.Root("servers_settings").AtName("user_data"), State: state, Plan: plan,
				ConfigValue: types.StringValue(tc.config), PlanValue: types.StringValue(tc.config), StateValue: types.StringValue(tc.state),
			}
			resp := &planmodifier.StringResponse{PlanValue: req.PlanValue}
			for _, m := range userDataAttr.PlanModifiers {
				req.PlanValue = resp.PlanValue
				m.PlanModifyString(ctx, req, resp)
			}
			if resp.PlanValue.ValueString() != tc.wantPlan {
				t.Errorf("planned user_data = %q, want %q", resp.PlanValue.ValueString(), tc.wantPlan)
			}

			oreq := planmodifier.ObjectRequest{Path: path.Root("servers_settings"), State: state, Plan: plan,
				ConfigValue: settingsOf(configRaw), PlanValue: settingsOf(configRaw), StateValue: settingsOf(stateRaw)}
			oresp := &planmodifier.ObjectResponse{PlanValue: oreq.PlanValue}
			for _, m := range ss.PlanModifiers {
				m.PlanModifyObject(ctx, oreq, oresp)
			}
			if got := resp.RequiresReplace || oresp.RequiresReplace; got != tc.wantReplace {
				t.Errorf("replace = %v, want %v", got, tc.wantReplace)
			}
		})
	}
}

func TestModifyPlanUserDataGuard(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	sch := ResourceSchema(ctx)

	for name, tc := range map[string]struct {
		config, planned, prior string
		create                 bool
		want                   string
		wantError              bool
	}{
		"masked-only change kept, warns": {config: udReal, planned: udMasked, prior: udMasked, want: "changes to lines the API hides are not detected"},
		"ignore_changes keeps it quiet":  {config: udMasked, planned: udMasked, prior: udMasked},
		// A user_data change replaces the cluster: the create plan core makes
		// next, from the same configuration, rejects the masked value.
		"masked plus real edit defers":  {config: strings.Replace(udMasked, "hi", "bye", 1), planned: strings.Replace(udMasked, "hi", "bye", 1), prior: udMasked},
		"masked value on create errors": {config: udMasked, planned: udMasked, create: true, wantError: true, want: "holds values the API hid"},
		"other lines differ":            {config: strings.Replace(udReal, "hi", "bye", 1), planned: strings.Replace(udReal, "hi", "bye", 1), prior: udMasked, want: "has a password the API masks"},
		"create warns":                  {config: udReal, planned: udReal, create: true, want: "has a password the API masks"},
		"base64 config warns":           {config: b64(udPlain), planned: b64(udPlain), prior: b64(udPlain), want: "is base64-encoded"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			planRaw := clusterWithUserData(ctx, tc.planned)
			stateRaw := tftypes.NewValue(planRaw.Type(), nil)
			if !tc.create {
				stateRaw = clusterWithUserData(ctx, tc.prior)
			}
			req := resource.ModifyPlanRequest{
				Plan:   tfsdk.Plan{Raw: planRaw, Schema: sch},
				State:  tfsdk.State{Raw: stateRaw, Schema: sch},
				Config: tfsdk.Config{Raw: clusterWithUserData(ctx, tc.config), Schema: sch},
			}
			resp := &resource.ModifyPlanResponse{Plan: req.Plan}
			(&CloudGPUVirtualClusterResource{}).ModifyPlan(ctx, req, resp)

			var got []string
			for _, d := range resp.Diagnostics {
				if _, ok := d.(diag.DiagnosticWithPath); ok {
					t.Errorf("%q carries an attribute path", d.Summary())
				}
				if strings.Contains(d.Detail(), "s3cret-value") {
					t.Errorf("%q echoes the password", d.Summary())
				}
				got = append(got, d.Summary())
			}
			if resp.Diagnostics.HasError() != tc.wantError {
				t.Errorf("error = %v, want %v: %q", resp.Diagnostics.HasError(), tc.wantError, got)
			}
			joined := strings.Join(got, "|")
			if (tc.want == "") != (joined == "") || !strings.Contains(joined, tc.want) {
				t.Errorf("diagnostics = %q, want one containing %q", got, tc.want)
			}
		})
	}
}

// virtualStub serves body for every request and records request bodies.
func virtualStub(t *testing.T, status int, body string) (*CloudGPUVirtualClusterResource, *[]string) {
	t.Helper()
	var bodies []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(b))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	client := gcore.NewClient(option.WithBaseURL(server.URL), option.WithAPIKey("test"))
	return &CloudGPUVirtualClusterResource{client: &client}, &bodies
}

func TestCreateSendsUserDataBase64(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for name, tc := range map[string]struct{ config, wire string }{
		"plain":         {udPlain, b64(udPlain)},
		"legacy base64": {b64(udPlain), b64(udPlain)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			res, bodies := virtualStub(t, http.StatusBadRequest, `{"message": "stub"}`)
			raw := clusterWithUserData(ctx, tc.config)
			sch := ResourceSchema(ctx)
			resp := &resource.CreateResponse{State: tfsdk.State{Schema: sch}}
			res.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Raw: raw, Schema: sch}, Config: tfsdk.Config{Raw: raw, Schema: sch}}, resp)
			if len(*bodies) == 0 {
				t.Fatalf("Create did not reach the API: %v", resp.Diagnostics)
			}
			var body struct {
				ServersSettings struct {
					UserData string `json:"user_data"`
				} `json:"servers_settings"`
			}
			if err := json.Unmarshal([]byte((*bodies)[0]), &body); err != nil {
				t.Fatal(err)
			}
			if body.ServersSettings.UserData != tc.wire {
				t.Errorf("sent user_data %q, want %q", body.ServersSettings.UserData, tc.wire)
			}
		})
	}
}

func TestImportStateStoresPlainUserData(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	raw, _ := json.Marshal(udMasked)
	res, _ := virtualStub(t, http.StatusOK, `{"id": "c1", "name": "c", "flavor": "f", "servers_count": 1,
		"servers_settings": {"user_data": `+string(raw)+`, "interfaces": [], "volumes": []}}`)
	sch := ResourceSchema(ctx)
	objType := sch.Type().TerraformType(ctx).(tftypes.Object)
	resp := &resource.ImportStateResponse{State: tfsdk.State{Raw: tftypes.NewValue(objType, nil), Schema: sch}}
	res.ImportState(ctx, resource.ImportStateRequest{ID: "1/2/c1"}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ImportState: %v", resp.Diagnostics)
	}
	var got types.String
	resp.Diagnostics.Append(resp.State.GetAttribute(ctx, path.Root("servers_settings").AtName("user_data"), &got)...)
	if got.ValueString() != udMasked {
		t.Errorf("state user_data = %q, want the plain GET text %q", got.ValueString(), udMasked)
	}
}

// withFlavor returns raw with flavor set.
func withFlavor(raw tftypes.Value, flavor string) tftypes.Value {
	var vals map[string]tftypes.Value
	_ = raw.As(&vals)
	vals["flavor"] = tftypes.NewValue(tftypes.String, flavor)
	return tftypes.NewValue(raw.Type(), vals)
}

// TestModifyPlanUserDataOnReplacement: when another attribute replaces the
// cluster, core plans Create again from the original configuration, and that
// create plan checks the value sent. This plan reports no masked-value error,
// even when its configuration holds the prior value (as ignore_changes hands
// it over).
func TestModifyPlanUserDataOnReplacement(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	sch := ResourceSchema(ctx)
	for name, tc := range map[string]struct{ config, planned, want string }{
		"masked-only difference passes": {udReal, udMasked, ""},
		// Under ignore_changes this plan sees the prior (masked) value; core's
		// create plan sees the original configuration and checks that instead.
		"ignore_changes defers to create": {udMasked, udMasked, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			req := resource.ModifyPlanRequest{
				Plan:   tfsdk.Plan{Raw: withFlavor(clusterWithUserData(ctx, tc.planned), "f2"), Schema: sch},
				State:  tfsdk.State{Raw: clusterWithUserData(ctx, udMasked), Schema: sch},
				Config: tfsdk.Config{Raw: withFlavor(clusterWithUserData(ctx, tc.config), "f2"), Schema: sch},
			}
			resp := &resource.ModifyPlanResponse{Plan: req.Plan}
			(&CloudGPUVirtualClusterResource{}).ModifyPlan(ctx, req, resp)
			if tc.want == "" && len(resp.Diagnostics) != 0 {
				t.Errorf("diagnostics = %v, want none", resp.Diagnostics)
			}
			if tc.want != "" && (len(resp.Diagnostics) != 1 || !strings.Contains(resp.Diagnostics[0].Summary(), tc.want)) {
				t.Errorf("diagnostics = %v, want one %q", resp.Diagnostics, tc.want)
			}
		})
	}
}
