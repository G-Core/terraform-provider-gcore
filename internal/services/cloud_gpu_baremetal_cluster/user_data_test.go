package cloud_gpu_baremetal_cluster

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/terraform-provider-gcore/internal/importadoption/adoptiontest"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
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

// udCluster is an existing cluster whose only varying field is user_data (and
// optionally the computed status, which the framework marks unknown).
func udCluster(ctx context.Context, t *testing.T, userData, status tftypes.Value) tftypes.Value {
	t.Helper()
	return rawObjectWith(ctx, t, map[string]tftypes.Value{
		"id": str("cluster-1"), "name": str("c"), "flavor": str("f"), "image_id": str("img-a"),
		"project_id": num(1), "region_id": num(2), "servers_count": num(1), "status": status,
		"servers_settings": serversSettingsWith(ctx, t, map[string]tftypes.Value{"user_data": userData},
			map[string]tftypes.Value{"ssh_key_name": str("k1")}),
	})
}

// modifyPlan runs ModifyPlan with resp.Plan pre-set to the plan, as the
// framework does.
func modifyPlan(ctx context.Context, planRaw, stateRaw, configRaw tftypes.Value) *resource.ModifyPlanResponse {
	sch := ResourceSchema(ctx)
	req := resource.ModifyPlanRequest{
		Plan:   tfsdk.Plan{Raw: planRaw, Schema: sch},
		State:  tfsdk.State{Raw: stateRaw, Schema: sch},
		Config: tfsdk.Config{Raw: configRaw, Schema: sch},
	}
	resp := &resource.ModifyPlanResponse{Plan: req.Plan}
	(&CloudGPUBaremetalClusterResource{}).ModifyPlan(ctx, req, resp)
	return resp
}

func summariesOf(t *testing.T, diags diag.Diagnostics) []string {
	t.Helper()
	var out []string
	for _, d := range diags {
		if _, ok := d.(diag.DiagnosticWithPath); ok {
			t.Errorf("%q carries an attribute path", d.Summary())
		}
		if strings.Contains(d.Detail(), "s3cret-value") {
			t.Errorf("%q echoes the password", d.Summary())
		}
		out = append(out, d.Summary())
	}
	return out
}

func TestModifyPlanUserDataGuard(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	known := str("active")

	for name, tc := range map[string]struct {
		config, planned, prior string
		create                 bool
		wantError, wantRebuild bool
		wantPasswordWarning    bool
		wantKept               bool
		wantMaskedReimage      bool
	}{
		"masked-only change kept, warns":       {config: udReal, planned: udMasked, prior: udMasked, wantKept: true},
		"old-provider import state kept":       {config: udReal, planned: b64(udMasked), prior: b64(udMasked), wantKept: true},
		"ignore_changes keeps it quiet":        {config: udMasked, planned: udMasked, prior: udMasked},
		"masked plus real edit warns":          {config: strings.Replace(udMasked, "hi", "bye", 1), planned: strings.Replace(udMasked, "hi", "bye", 1), prior: udMasked, wantRebuild: true, wantMaskedReimage: true},
		"other lines differ re-images":         {config: strings.Replace(udReal, "hi", "bye", 1), planned: strings.Replace(udReal, "hi", "bye", 1), prior: udMasked, wantRebuild: true, wantPasswordWarning: true},
		"create with password warns":           {config: udReal, planned: udReal, create: true, wantPasswordWarning: true},
		"no-op plan with password still warns": {config: udReal, planned: udReal, prior: udReal, wantPasswordWarning: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			plan := udCluster(ctx, t, str(tc.planned), known)
			cfg := udCluster(ctx, t, str(tc.config), known)
			state := tftypes.NewValue(plan.Type(), nil)
			if !tc.create {
				state = udCluster(ctx, t, str(tc.prior), known)
			}
			resp := modifyPlan(ctx, plan, state, cfg)
			got := strings.Join(summariesOf(t, resp.Diagnostics), "|")
			if resp.Diagnostics.HasError() != tc.wantError {
				t.Errorf("error = %v, want %v: %s", resp.Diagnostics.HasError(), tc.wantError, got)
			}
			if tc.wantError && !strings.Contains(got, "holds values the API hid") {
				t.Errorf("expected the masked-send error, got %s", got)
			}
			if strings.Contains(got, "changes to lines the API hides are not detected") != tc.wantKept {
				t.Errorf("kept-prior warning = %v, want %v: %s", !tc.wantKept, tc.wantKept, got)
			}
			if strings.Contains(got, rebuildWarningSummary) != tc.wantRebuild {
				t.Errorf("re-image warning = %v, want %v: %s", !tc.wantRebuild, tc.wantRebuild, got)
			}
			if strings.Contains(got, "this apply re-images with them") != tc.wantMaskedReimage {
				t.Errorf("masked re-image warning = %v, want %v: %s", !tc.wantMaskedReimage, tc.wantMaskedReimage, got)
			}
			if strings.Contains(got, "has a password the API masks") != tc.wantPasswordWarning {
				t.Errorf("password warning = %v, want %v: %s", !tc.wantPasswordWarning, tc.wantPasswordWarning, got)
			}
		})
	}
}

// TestModifyPlanReplacementSkipsUserDataGuard: on a flavor change Create sends
// the configured values, so a masked-only difference is not an error.
func TestModifyPlanReplacementSkipsUserDataGuard(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	state := udCluster(ctx, t, str(udMasked), str("active"))
	plan := rawObjectWith(ctx, t, map[string]tftypes.Value{
		"id": str("cluster-1"), "name": str("c"), "flavor": str("f2"), "image_id": str("img-a"),
		"project_id": num(1), "region_id": num(2), "servers_count": num(1),
		"servers_settings": serversSettingsWith(ctx, t, map[string]tftypes.Value{"user_data": str(udReal)},
			map[string]tftypes.Value{"ssh_key_name": str("k1")}),
	})
	resp := modifyPlan(ctx, plan, state, plan)
	if resp.Diagnostics.HasError() {
		t.Fatalf("a replacing plan must not hit the guard: %v", resp.Diagnostics)
	}
}

// TestModifyPlanUserDataResent: a re-image for another reason sends the
// planned value, and warns when it holds API-masked lines (as ignore_changes
// hands it over, or as kept from state on a masked-only difference): core may
// still replace the cluster, which this plan cannot see, and Update rejects an
// in-place re-image. A replace is checked by the create plan core makes next
// from the original configuration, so this plan does not error on it.
func TestModifyPlanUserDataResent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	cluster := func(flavor, image, userData string) tftypes.Value {
		return rawObjectWith(ctx, t, map[string]tftypes.Value{
			"id": str("cluster-1"), "name": str("c"), "flavor": str(flavor), "image_id": str(image),
			"project_id": num(1), "region_id": num(2), "servers_count": num(1), "status": str("active"),
			"servers_settings": serversSettingsWith(ctx, t, map[string]tftypes.Value{"user_data": str(userData)},
				map[string]tftypes.Value{"ssh_key_name": str("k1")}),
		})
	}
	state := cluster("f", "img-a", udMasked)
	for name, tc := range map[string]struct {
		flavor, image, config, planned string
		wantWarning                    string
	}{
		"replace, masked-only":     {"f2", "img-a", udReal, udMasked, ""},
		"replace, ignore_changes":  {"f2", "img-a", udMasked, udMasked, ""},
		"re-image, masked-only":    {"f", "img-b", udReal, udMasked, "Applying this change re-images servers"},
		"re-image, ignore_changes": {"f", "img-b", udMasked, udMasked, "Applying this change re-images servers"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			resp := modifyPlan(ctx, cluster(tc.flavor, tc.image, tc.planned), state, cluster(tc.flavor, tc.image, tc.config))
			got := strings.Join(summariesOf(t, resp.Diagnostics), "|")
			if resp.Diagnostics.HasError() || !strings.Contains(got, tc.wantWarning) {
				t.Errorf("diagnostics = %s, want warning %q and no error", got, tc.wantWarning)
			}
		})
	}
}

// TestModifyPlanFormOnlyChangeIsNoOp: dropping base64encode() (or adding it)
// makes the framework mark Computed attributes unknown before the user_data
// modifier keeps the prior value; ModifyPlan restores them so the plan is a
// no-op instead of an in-place update that would apply nothing.
func TestModifyPlanFormOnlyChangeIsNoOp(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	unknownStatus := tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	nullStatus := tftypes.NewValue(tftypes.String, nil)

	for name, tc := range map[string]struct{ config, prior string }{
		"plain config, base64 state": {udPlain, b64(udPlain)},
		"base64 config, plain state": {b64(udPlain), udPlain},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			state := udCluster(ctx, t, str(tc.prior), str("active"))
			plan := udCluster(ctx, t, str(tc.prior), unknownStatus) // after KeepPriorIfEquivalent
			cfg := udCluster(ctx, t, str(tc.config), nullStatus)
			resp := modifyPlan(ctx, plan, state, cfg)
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected error: %v", resp.Diagnostics)
			}
			if !resp.Plan.Raw.Equal(state) {
				t.Fatalf("expected a no-op plan, got %v", resp.Plan.Raw)
			}
		})
	}

	// A configured value that is unknown is a real change and must stay.
	t.Run("unknown configured name is kept", func(t *testing.T) {
		t.Parallel()
		state := udCluster(ctx, t, str(b64(udPlain)), str("active"))
		plan := udCluster(ctx, t, str(b64(udPlain)), unknownStatus)
		cfg := udCluster(ctx, t, str(udPlain), nullStatus)
		var planVals, cfgVals map[string]tftypes.Value
		_ = plan.As(&planVals)
		_ = cfg.As(&cfgVals)
		planVals["name"] = unknownStr()
		cfgVals["name"] = unknownStr()
		plan = tftypes.NewValue(plan.Type(), planVals)
		cfg = tftypes.NewValue(cfg.Type(), cfgVals)
		resp := modifyPlan(ctx, plan, state, cfg)
		if resp.Plan.Raw.Equal(state) {
			t.Fatal("an unknown configured value was replaced by state")
		}
	})
}

func TestApplyTriggerPayloadEncodesUserData(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ planned, wire string }{
		"plain is encoded":            {udPlain, b64(udPlain)},
		"legacy base64 is sent as is": {b64(udPlain), b64(udPlain)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			params := cloud.GPUBaremetalClusterUpdateParams{}
			applyTriggerPayload(&params, rebuildTriggers{imageID: types.StringNull(), sshKeyName: types.StringNull(), userData: types.StringValue(tc.planned)}, false, true)
			if got := params.ServersSettings.UserData.Value; got != tc.wire {
				t.Errorf("sent %q, want %q", got, tc.wire)
			}
		})
	}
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
			res, _, bodies := newStubbedResource(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = io.WriteString(w, `{"message": "stub"}`)
			})
			raw := rawObjectWith(ctx, t, map[string]tftypes.Value{
				"project_id": num(1), "region_id": num(1),
				"name": str("c"), "flavor": str("f"), "image_id": str("img"), "servers_count": num(1),
				"servers_settings": serversSettingsWith(ctx, t, map[string]tftypes.Value{"user_data": str(tc.config)},
					map[string]tftypes.Value{"ssh_key_name": str("k1")}),
			})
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
	res, _, _ := newStubbedResource(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, clusterResponse("c", udMasked))
	})
	sch := ResourceSchema(ctx)
	objType := sch.Type().TerraformType(ctx).(tftypes.Object)
	resp := &resource.ImportStateResponse{State: tfsdk.State{Raw: tftypes.NewValue(objType, nil), Schema: sch}}
	adoptiontest.NewPrivate(t, resp)
	res.ImportState(ctx, resource.ImportStateRequest{ID: "1/2/cluster-1"}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ImportState: %v", resp.Diagnostics)
	}
	var got types.String
	resp.Diagnostics.Append(resp.State.GetAttribute(ctx, path.Root("servers_settings").AtName("user_data"), &got)...)
	if got.ValueString() != udMasked {
		t.Errorf("state user_data = %q, want the plain GET text %q", got.ValueString(), udMasked)
	}
}

// TestUpdateReimageKeepsStoredUserData: a re-image for another trigger leaves
// user_data out of the PATCH, so the masked value from state (an import, or the
// text the API generates for a password cluster) is never sent back and the
// API keeps its stored value.
func TestUpdateReimageKeepsStoredUserData(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	sch := ResourceSchema(ctx)
	cluster := func(name, image string) tftypes.Value {
		return rawObjectWith(ctx, t, map[string]tftypes.Value{
			"id": str("cluster-1"), "name": str(name), "flavor": str("f"), "image_id": str(image),
			"project_id": num(1), "region_id": num(2), "servers_count": num(1),
			"servers_settings": serversSettingsWith(ctx, t, map[string]tftypes.Value{"user_data": str(udMasked)},
				map[string]tftypes.Value{"ssh_key_name": str("k1")}),
		})
	}
	state := cluster("c", "img-a")
	for name, plan := range map[string]tftypes.Value{
		"re-image":          cluster("c", "img-b"),
		"rename + re-image": cluster("c2", "img-b"),
	} {
		res, seen, bodies := newStubbedResource(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if strings.HasSuffix(r.URL.Path, "/apply_settings") {
				_, _ = io.WriteString(w, `{"tasks":["task-1"]}`)
				return
			}
			if strings.Contains(r.URL.Path, "tasks") {
				_, _ = io.WriteString(w, `{"id":"task-1","state":"FINISHED"}`)
				return
			}
			_, _ = io.WriteString(w, clusterResponse("c2", udMasked))
		})
		resp := &resource.UpdateResponse{State: tfsdk.State{Raw: state, Schema: sch}}
		res.Update(ctx, resource.UpdateRequest{
			Plan:  tfsdk.Plan{Raw: plan, Schema: sch},
			State: tfsdk.State{Raw: state, Schema: sch},
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Errorf("%s: Update: %v", name, summariesOf(t, resp.Diagnostics))
		}
		sentImage := false
		for i, req := range *seen {
			if !strings.HasPrefix(req, "PATCH ") {
				continue
			}
			if strings.Contains((*bodies)[i], "user_data") {
				t.Errorf("%s: PATCH sent user_data: %s", name, (*bodies)[i])
			}
			sentImage = sentImage || strings.Contains((*bodies)[i], `"image_id":"img-b"`)
		}
		if !sentImage {
			t.Errorf("%s: no PATCH carried the new image_id; requests %v, diagnostics %v", name, *seen, summariesOf(t, resp.Diagnostics))
		}
	}
}
