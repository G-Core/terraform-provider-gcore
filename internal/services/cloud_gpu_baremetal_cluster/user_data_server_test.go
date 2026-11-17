package cloud_gpu_baremetal_cluster

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type udTestProvider struct{}

func (udTestProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "gcore"
}
func (udTestProvider) Schema(context.Context, provider.SchemaRequest, *provider.SchemaResponse) {}
func (udTestProvider) Configure(context.Context, provider.ConfigureRequest, *provider.ConfigureResponse) {
}
func (udTestProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{NewResource}
}
func (udTestProvider) DataSources(context.Context) []func() datasource.DataSource { return nil }

// TestPlanResourceChangeUserDataForm drives the framework's own
// PlanResourceChange, which marks null Computed attributes (here
// has_pending_changes, managed_by, tags, updated_at) unknown when the proposed
// state differs from prior; the ModifyPlan unit tests hand-build that step.
func TestPlanResourceChangeUserDataForm(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	server, err := providerserver.NewProtocol6WithError(udTestProvider{})()
	if err != nil {
		t.Fatal(err)
	}
	cluster := func(userData string, existing bool) tftypes.Value {
		vals := map[string]tftypes.Value{
			"name": str("c"), "flavor": str("f"), "image_id": str("img-a"),
			"project_id": num(1), "region_id": num(2), "servers_count": num(1),
			"servers_settings": serversSettingsWith(ctx, t, map[string]tftypes.Value{"user_data": str(userData)},
				map[string]tftypes.Value{"ssh_key_name": str("k1")}),
		}
		if existing {
			vals["id"], vals["status"], vals["created_at"] = str("cluster-1"), str("active"), str("2026-01-01T00:00:00Z")
		}
		return rawObjectWith(ctx, t, vals)
	}
	dv := func(v tftypes.Value) *tfprotov6.DynamicValue {
		d, err := tfprotov6.NewDynamicValue(v.Type(), v)
		if err != nil {
			t.Fatal(err)
		}
		return &d
	}
	if _, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{}); err != nil {
		t.Fatal(err)
	}

	for name, tc := range map[string]struct {
		config, prior string
		wantNoOp      bool
	}{
		"plain config, base64 state": {udPlain, b64(udPlain), true},
		"base64 config, plain state": {b64(udPlain), udPlain, true},
		"real change":                {"#!/bin/bash\necho bye\n", udPlain, false},
	} {
		t.Run(name, func(t *testing.T) {
			prior := cluster(tc.prior, true)
			// Core's proposed new state: the prior state with the configured
			// user_data, since every other configured value equals prior.
			var vals, configured map[string]tftypes.Value
			_ = prior.Copy().As(&vals)
			_ = cluster(tc.config, true).As(&configured)
			vals["servers_settings"] = configured["servers_settings"]
			proposed := tftypes.NewValue(prior.Type(), vals)

			resp, err := server.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
				TypeName:   "gcore_cloud_gpu_baremetal_cluster",
				PriorState: dv(prior), ProposedNewState: dv(proposed), Config: dv(cluster(tc.config, false)),
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range resp.Diagnostics {
				if d.Severity == tfprotov6.DiagnosticSeverityError {
					t.Fatalf("error: %s: %s", d.Summary, d.Detail)
				}
			}
			planned, err := resp.PlannedState.Unmarshal(prior.Type())
			if err != nil {
				t.Fatal(err)
			}
			if got := planned.Equal(prior); got != tc.wantNoOp {
				t.Errorf("planned == prior: %v, want %v (planned %v)", got, tc.wantNoOp, planned)
			}
			if len(resp.RequiresReplace) != 0 {
				t.Errorf("unexpected replace: %v", resp.RequiresReplace)
			}
		})
	}
}

// proposedNew approximates core's ProposedNew: configured values win, and a
// null configured value keeps the prior one (every attribute the fixtures
// leave null in config is Computed).
func proposedNew(prior, config tftypes.Value) tftypes.Value {
	if config.IsNull() {
		return prior
	}
	if _, ok := config.Type().(tftypes.Object); !ok || prior.IsNull() || !config.IsKnown() || !prior.IsKnown() {
		return config
	}
	var p, c map[string]tftypes.Value
	_ = prior.As(&p)
	_ = config.As(&c)
	out := map[string]tftypes.Value{}
	for k, v := range c {
		out[k] = proposedNew(p[k], v)
	}
	return tftypes.NewValue(config.Type(), out)
}

// planChange drives the framework's PlanResourceChange as core does. A null
// prior is a create; a null config is a destroy.
func planChange(t *testing.T, prior, config tftypes.Value) (*tfprotov6.PlanResourceChangeResponse, tftypes.Value) {
	t.Helper()
	ctx := context.Background()
	server, err := providerserver.NewProtocol6WithError(udTestProvider{})()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{}); err != nil {
		t.Fatal(err)
	}
	dv := func(v tftypes.Value) *tfprotov6.DynamicValue {
		d, err := tfprotov6.NewDynamicValue(v.Type(), v)
		if err != nil {
			t.Fatal(err)
		}
		return &d
	}
	proposed := config
	if !config.IsNull() && !prior.IsNull() {
		proposed = proposedNew(prior, config)
	}
	resp, err := server.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
		TypeName:   "gcore_cloud_gpu_baremetal_cluster",
		PriorState: dv(prior), ProposedNewState: dv(proposed), Config: dv(config),
	})
	if err != nil {
		t.Fatal(err)
	}
	planned, err := resp.PlannedState.Unmarshal(prior.Type())
	if err != nil {
		t.Fatal(err)
	}
	return resp, planned
}

func protoSummaries(t *testing.T, resp *tfprotov6.PlanResourceChangeResponse) (string, bool) {
	t.Helper()
	var out []string
	hasErr := false
	for _, d := range resp.Diagnostics {
		if d.Attribute != nil {
			t.Errorf("%q carries an attribute path", d.Summary)
		}
		if strings.Contains(d.Detail, "s3cret-value") || strings.Contains(d.Detail, "terraform destroy") || strings.Contains(d.Detail, "-refresh=false") {
			t.Errorf("%q echoes the password or gives obsolete destroy advice", d.Summary)
		}
		hasErr = hasErr || d.Severity == tfprotov6.DiagnosticSeverityError
		out = append(out, d.Summary)
	}
	return strings.Join(out, "|"), hasErr
}

func plannedUserData(v tftypes.Value) tftypes.Value {
	var vals, settings map[string]tftypes.Value
	_ = v.As(&vals)
	_ = vals["servers_settings"].As(&settings)
	return settings["user_data"]
}

// TestPlanImportedMaskedUserData covers a cluster imported with masked
// user_data, through the framework's PlanResourceChange.
func TestPlanImportedMaskedUserData(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	// userData "" means not configured; image "" means unknown.
	type spec struct{ flavor, image, sshKey, userData string }
	cluster := func(s spec, existing bool) tftypes.Value {
		ud := tftypes.NewValue(tftypes.String, nil)
		if s.userData != "" {
			ud = str(s.userData)
		}
		image := tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
		if s.image != "" {
			image = str(s.image)
		}
		vals := map[string]tftypes.Value{
			"name": str("c"), "flavor": str(s.flavor), "image_id": image,
			"project_id": num(1), "region_id": num(2), "servers_count": num(1),
			"servers_settings": serversSettingsWith(ctx, t, map[string]tftypes.Value{"user_data": ud},
				map[string]tftypes.Value{"ssh_key_name": str(s.sshKey)}),
		}
		if existing {
			vals["id"], vals["status"], vals["created_at"] = str("cluster-1"), str("active"), str("2026-01-01T00:00:00Z")
		}
		return rawObjectWith(ctx, t, vals)
	}
	imported := cluster(spec{"f", "img-a", "k1", udMasked}, true)
	edited := strings.Replace(udReal, "hi", "bye", 1)
	const (
		kept     = "changes to lines the API hides are not detected"
		sendErr  = "holds values the API hid"
		reimage  = "holds values the API hid: this apply re-images with them|" + rebuildWarningSummary
		password = "has a password the API masks"
	)

	for name, tc := range map[string]struct {
		prior        tftypes.Value
		config       spec
		wantNoOp     bool
		wantReplace  bool
		wantUserData string
		wantDiag     string // substring of the joined summaries; "" means none
		wantErr      bool
		// The create call core makes on a replace, and its configuration when
		// ignore_changes changed this one.
		createConfig               *spec
		createUserData, createDiag string
		createErr                  bool
	}{
		// Plain refresh + plan, also what terraform destroy runs first.
		"masked-only difference keeps prior": {prior: imported, config: spec{"f", "img-a", "k1", udReal}, wantNoOp: true, wantUserData: udMasked, wantDiag: kept},
		"legacy base64 config keeps prior":   {prior: imported, config: spec{"f", "img-a", "k1", b64(udReal)}, wantNoOp: true, wantUserData: udMasked, wantDiag: "is base64-encoded|servers_settings.user_data: " + kept},
		"old-provider base64 masked state":   {prior: cluster(spec{"f", "img-a", "k1", b64(udMasked)}, true), config: spec{"f", "img-a", "k1", udReal}, wantNoOp: true, wantUserData: b64(udMasked), wantDiag: kept},
		"config without user_data":           {prior: imported, config: spec{"f", "img-a", "k1", ""}, wantNoOp: true, wantUserData: udMasked},
		"ignore_changes, nothing else":       {prior: imported, config: spec{"f", "img-a", "k1", udMasked}, wantNoOp: true, wantUserData: udMasked},
		"real edit re-images":                {prior: imported, config: spec{"f", "img-a", "k1", edited}, wantUserData: edited, wantDiag: rebuildWarningSummary},
		// A re-image for another trigger sends the planned user_data, which
		// is the masked value kept from state. The plan only warns, since core
		// may still replace the cluster (-replace, replace_triggered_by); Update
		// rejects an in-place re-image before any request.
		"image change, kept masked value warns":   {prior: imported, config: spec{"f", "img-b", "k1", udReal}, wantUserData: udMasked, wantDiag: reimage},
		"ssh key change, kept masked value warns": {prior: imported, config: spec{"f", "img-a", "k2", b64(udReal)}, wantUserData: udMasked, wantDiag: "is base64-encoded|servers_settings.user_data " + reimage},
		// A real edit elsewhere in user_data plans the configured value, so the
		// re-image sends it.
		"image change with real edit sends it": {prior: imported, config: spec{"f", "img-b", "k1", edited}, wantUserData: edited, wantDiag: password + "|" + rebuildWarningSummary},
		// An unknown image is checked again by the apply-time plan; this plan
		// keeps the masked value and only warns.
		"unknown image, kept masked value": {prior: imported, config: spec{"f", "", "k1", udReal}, wantUserData: udMasked, wantDiag: kept},
		"image change, ignore_changes":     {prior: imported, config: spec{"f", "img-b", "k1", udMasked}, wantUserData: udMasked, wantDiag: reimage},
		"image change, user_data omitted":  {prior: imported, config: spec{"f", "img-b", "k1", ""}, wantUserData: udMasked, wantDiag: reimage},
		// Replace for another reason: the first call keeps prior quietly, the
		// create call plans and sends the configured (real) value.
		"flavor change sends real values": {prior: imported, config: spec{"f2", "img-a", "k1", udReal}, wantReplace: true, wantUserData: udMasked,
			createUserData: udReal, createDiag: password},
		// ignore_changes hands this plan the prior value as config; core plans
		// the create from the original configuration, which holds real values.
		"ignore_changes + flavor change sends real values": {prior: imported, config: spec{"f2", "img-a", "k1", udMasked}, wantReplace: true, wantUserData: udMasked,
			createConfig: &spec{"f2", "img-a", "k1", udReal}, createUserData: udReal, createDiag: password},
		// A masked value in the configuration itself is rejected by the create.
		"masked config + flavor change errors": {prior: imported, config: spec{"f2", "img-a", "k1", udMasked}, wantReplace: true, wantUserData: udMasked,
			createUserData: udMasked, createDiag: sendErr, createErr: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			resp, planned := planChange(t, tc.prior, cluster(tc.config, false))
			got, hasErr := protoSummaries(t, resp)
			if hasErr != tc.wantErr || !strings.Contains(got, tc.wantDiag) || (tc.wantDiag == "") != (got == "") {
				t.Errorf("diagnostics = %q (error %v), want %q (error %v)", got, hasErr, tc.wantDiag, tc.wantErr)
			}
			if !tc.wantErr {
				if planned.Equal(tc.prior) != tc.wantNoOp {
					t.Errorf("planned == prior: %v, want %v", !tc.wantNoOp, tc.wantNoOp)
				}
				if !plannedUserData(planned).Equal(str(tc.wantUserData)) {
					t.Errorf("planned user_data = %v, want %q", plannedUserData(planned), tc.wantUserData)
				}
			}
			if tc.wantReplace {
				// The provider leaves the replace to the attribute modifiers;
				// they report it on the flavor.
				if len(resp.RequiresReplace) == 0 && !tc.wantErr {
					t.Errorf("expected a replace")
				}
				createConfig := tc.config
				if tc.createConfig != nil {
					createConfig = *tc.createConfig
				}
				cresp, cplanned := planChange(t, tftypes.NewValue(tc.prior.Type(), nil), cluster(createConfig, false))
				got, hasErr = protoSummaries(t, cresp)
				if hasErr != tc.createErr || !strings.Contains(got, tc.createDiag) {
					t.Errorf("create diagnostics = %q (error %v), want %q (error %v)", got, hasErr, tc.createDiag, tc.createErr)
				}
				if !tc.createErr && !plannedUserData(cplanned).Equal(str(tc.createUserData)) {
					t.Errorf("create planned user_data = %v, want %q", plannedUserData(cplanned), tc.createUserData)
				}
			} else if len(resp.RequiresReplace) != 0 {
				t.Errorf("unexpected replace: %v", resp.RequiresReplace)
			}
		})
	}

	t.Run("destroy plan", func(t *testing.T) {
		t.Parallel()
		resp, planned := planChange(t, imported, tftypes.NewValue(imported.Type(), nil))
		if got, hasErr := protoSummaries(t, resp); got != "" || hasErr {
			t.Errorf("destroy diagnostics = %q", got)
		}
		if !planned.IsNull() {
			t.Errorf("destroy planned %v", planned)
		}
	})
}
