package cloud_gpu_virtual_cluster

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

// proposedNew approximates core's ProposedNew: configured values win, and a
// null configured value keeps the prior one (every attribute the fixtures
// leave null in config is Computed).
func proposedNew(prior, config tftypes.Value) tftypes.Value {
	if prior.IsNull() || config.IsNull() || !config.IsKnown() || !prior.IsKnown() {
		if config.IsNull() {
			return prior
		}
		return config
	}
	if _, ok := config.Type().(tftypes.Object); !ok {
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
	if !config.IsNull() {
		proposed = proposedNew(prior, config)
	}
	resp, err := server.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
		TypeName:   "gcore_cloud_gpu_virtual_cluster",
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

func diagSummaries(t *testing.T, resp *tfprotov6.PlanResourceChangeResponse) (string, bool) {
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

func userDataOf(v tftypes.Value) tftypes.Value {
	var vals, settings map[string]tftypes.Value
	_ = v.As(&vals)
	_ = vals["servers_settings"].As(&settings)
	return settings["user_data"]
}

// configOf is the configuration for a cluster: no id or other computed values,
// and user_data null when userData is "".
func configOf(ctx context.Context, userData, flavor string) tftypes.Value {
	raw := withFlavor(clusterWithUserData(ctx, userData), flavor)
	var vals, settings map[string]tftypes.Value
	_ = raw.As(&vals)
	vals["id"] = tftypes.NewValue(tftypes.String, nil)
	if userData == "" {
		_ = vals["servers_settings"].As(&settings)
		settings["user_data"] = tftypes.NewValue(tftypes.String, nil)
		vals["servers_settings"] = tftypes.NewValue(vals["servers_settings"].Type(), settings)
	}
	return tftypes.NewValue(raw.Type(), vals)
}

const (
	keptWarning = "changes to lines the API hides are not detected"
	sendError   = "holds values the API hid"
)

// TestPlanImportedMaskedUserData covers a cluster imported with masked
// user_data, through the framework's PlanResourceChange.
func TestPlanImportedMaskedUserData(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	imported := clusterWithUserData(ctx, udMasked)
	edited := strings.Replace(udReal, "hi", "bye", 1)

	for name, tc := range map[string]struct {
		prior          tftypes.Value
		config         string // "" means user_data not configured
		flavor         string
		wantNoOp       bool
		wantReplace    bool
		wantUserData   string
		wantDiag       string
		wantErr        bool
		createUserData string // the create call core makes on a replace
		createConfig   string // its configuration, when ignore_changes changed this one
		createDiag     string
		createErr      bool
	}{
		// Plain refresh + plan, also what terraform destroy runs first.
		"masked-only difference keeps prior": {prior: imported, config: udReal, flavor: "f", wantNoOp: true, wantUserData: udMasked, wantDiag: keptWarning},
		"legacy base64 config keeps prior":   {prior: imported, config: b64(udReal), flavor: "f", wantNoOp: true, wantUserData: udMasked, wantDiag: "is base64-encoded|servers_settings.user_data: " + keptWarning},
		"old-provider base64 masked state":   {prior: clusterWithUserData(ctx, b64(udMasked)), config: udReal, flavor: "f", wantNoOp: true, wantUserData: b64(udMasked), wantDiag: keptWarning},
		"config without user_data":           {prior: imported, config: "", flavor: "f", wantNoOp: true, wantUserData: udMasked},
		"ignore_changes, nothing else":       {prior: imported, config: udMasked, flavor: "f", wantNoOp: true, wantUserData: udMasked},
		"base64 form change of plain state":  {prior: clusterWithUserData(ctx, udPlain), config: b64(udPlain), flavor: "f", wantNoOp: true, wantUserData: udPlain, wantDiag: "is base64-encoded"},
		"real edit replaces": {prior: imported, config: edited, flavor: "f", wantReplace: true, wantUserData: edited, wantDiag: "has a password the API masks",
			createUserData: edited, createDiag: "has a password the API masks"},
		// Replace for another reason: the first call keeps prior quietly, the
		// create call plans and sends the configured (real) value.
		"flavor change sends real values": {prior: imported, config: udReal, flavor: "f2", wantReplace: true, wantUserData: udMasked,
			createUserData: udReal, createDiag: "has a password the API masks"},
		// ignore_changes hands this plan the prior value as config; core plans
		// the create from the original configuration, which holds real values.
		"ignore_changes + flavor change sends real values": {prior: imported, config: udMasked, flavor: "f2", wantReplace: true, wantUserData: udMasked,
			createConfig: udReal, createUserData: udReal, createDiag: "has a password the API masks"},
		// A masked value in the configuration itself is rejected by the create.
		"masked config + flavor change errors": {prior: imported, config: udMasked, flavor: "f2", wantReplace: true, wantUserData: udMasked,
			createUserData: udMasked, createDiag: sendError, createErr: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			resp, planned := planChange(t, tc.prior, configOf(ctx, tc.config, tc.flavor))
			got, hasErr := diagSummaries(t, resp)
			if hasErr != tc.wantErr || !strings.Contains(got, tc.wantDiag) || (tc.wantDiag == "") != (got == "") {
				t.Errorf("diagnostics = %q (error %v), want %q (error %v)", got, hasErr, tc.wantDiag, tc.wantErr)
			}
			if !tc.wantErr {
				checkPlan(t, resp, planned, tc.prior, tc.wantNoOp, tc.wantReplace, tc.wantUserData)
			}
			if !tc.wantReplace {
				return
			}
			createConfig := tc.config
			if tc.createConfig != "" {
				createConfig = tc.createConfig
			}
			cresp, cplanned := planChange(t, tftypes.NewValue(tc.prior.Type(), nil), configOf(ctx, createConfig, tc.flavor))
			got, hasErr = diagSummaries(t, cresp)
			if hasErr != tc.createErr || !strings.Contains(got, tc.createDiag) {
				t.Errorf("create diagnostics = %q (error %v), want %q (error %v)", got, hasErr, tc.createDiag, tc.createErr)
			}
			if !tc.createErr && !userDataOf(cplanned).Equal(tftypes.NewValue(tftypes.String, tc.createUserData)) {
				t.Errorf("create planned user_data = %v, want %q", userDataOf(cplanned), tc.createUserData)
			}
		})
	}

	t.Run("destroy plan", func(t *testing.T) {
		t.Parallel()
		resp, planned := planChange(t, imported, tftypes.NewValue(imported.Type(), nil))
		if got, hasErr := diagSummaries(t, resp); got != "" || hasErr {
			t.Errorf("destroy diagnostics = %q", got)
		}
		if !planned.IsNull() {
			t.Errorf("destroy planned %v", planned)
		}
	})
}

func checkPlan(t *testing.T, resp *tfprotov6.PlanResourceChangeResponse, planned, prior tftypes.Value, wantNoOp, wantReplace bool, wantUserData string) {
	t.Helper()
	if planned.Equal(prior) != wantNoOp {
		t.Errorf("planned == prior: %v, want %v", !wantNoOp, wantNoOp)
	}
	if (len(resp.RequiresReplace) != 0) != wantReplace {
		t.Errorf("RequiresReplace = %v, want replace %v", resp.RequiresReplace, wantReplace)
	}
	if !userDataOf(planned).Equal(tftypes.NewValue(tftypes.String, wantUserData)) {
		t.Errorf("planned user_data = %v, want %q", userDataOf(planned), wantUserData)
	}
}
