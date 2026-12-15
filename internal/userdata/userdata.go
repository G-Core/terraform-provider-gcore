// Package userdata holds the servers_settings.user_data handling shared by the
// GPU cluster resources. user_data is plain text in configuration and in
// newly written state; state written by older versions keeps its base64 form
// until the value changes. The API takes base64 on input and returns plain
// text with password values masked.
package userdata

import (
	"context"
	"encoding/base64"
	"regexp"
	"unicode/utf8"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// decodeLegacy reports whether s is a value written for the old base64
// attribute: padded standard base64 that decodes to valid UTF-8. Like the
// API's b64decode it accepts nonzero padding bits; unlike it, it also skips
// CR and LF, so wrapped base64 is decoded too (ForAPI re-encodes it).
//
// This is a heuristic. Plain cloud-init never matches, since it starts with
// '#' or "Content-Type:" and neither '#' nor ':' is base64; but plain text
// that happens to be valid base64 of UTF-8 (say "YWJj") is read as base64,
// and its decoded text ("abc") is what gets sent.
func decodeLegacy(s string) (string, bool) {
	if s == "" {
		return "", false
	}
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil || !utf8.Valid(b) {
		return "", false
	}
	return string(b), true
}

// Normalize returns the plain text of a legacy base64 value, and s otherwise.
func Normalize(s string) string {
	if d, ok := decodeLegacy(s); ok {
		return d
	}
	return s
}

// ForAPI returns the value to send: the text, base64-encoded once. A legacy
// base64 value is decoded first, so it is never encoded twice. Null and
// unknown pass through.
func ForAPI(v types.String) types.String {
	if v.IsNull() || v.IsUnknown() {
		return v
	}
	return types.StringValue(base64.StdEncoding.EncodeToString([]byte(Normalize(v.ValueString()))))
}

// ws is Python's \s on str (Unicode whitespace); Go's \s is ASCII only.
const ws = `[\t\n\v\f\r \x{1c}-\x{1f}\x{85}\x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}]`

// The API's GET masks, ported from its re.sub(..., flags=re.MULTILINE) calls,
// and a line they produced.
var (
	masks = []*regexp.Regexp{
		regexp.MustCompile(`(?m)(^` + ws + `*passwd:` + ws + `+).*`),
		regexp.MustCompile(`(?m)(^` + ws + `*password:` + ws + `+).*`),
	}
	maskedLine = regexp.MustCompile(`(?m)^` + ws + `*(?:passwd|password):` + ws + `+\*{6}` + ws + `*$`)
)

// Mask applies the API's masking to plain text.
func Mask(s string) string {
	for _, re := range masks {
		s = re.ReplaceAllString(s, "${1}******")
	}
	return s
}

// KeepPriorIfEquivalent keeps the prior value when the planned one is the same
// text in the other form (base64 vs plain), so switching forms plans nothing.
// It also keeps a prior value that the API masked (imported state) when the
// planned value differs from it only in the masked lines: Terraform cannot
// tell whether those changed, and the alternative is replacing or re-imaging
// the cluster on every plan. PlanDiagnostics warns about it.
func KeepPriorIfEquivalent() planmodifier.String { return keepPrior{} }

type keepPrior struct{}

func (keepPrior) Description(context.Context) string {
	return "Keeps the prior value when the planned value is the same text, base64-encoded or plain, or differs only in lines the API masks."
}

func (m keepPrior) MarkdownDescription(ctx context.Context) string { return m.Description(ctx) }

func (keepPrior) PlanModifyString(_ context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if !known(req.StateValue) || !known(req.PlanValue) || req.PlanValue.Equal(req.StateValue) {
		return
	}
	if planned, prior := Normalize(req.PlanValue.ValueString()), Normalize(req.StateValue.ValueString()); planned == prior || Mask(planned) == prior {
		resp.PlanValue = req.StateValue
	}
}

func known(v types.String) bool { return !v.IsNull() && !v.IsUnknown() }

// keptMasked reports whether planned is the prior value, kept by
// KeepPriorIfEquivalent because the configured value differs from it only in
// lines the API masks.
func keptMasked(config, planned, prior types.String) bool {
	if !known(config) || !known(prior) || !planned.Equal(prior) {
		return false
	}
	c, p := Normalize(config.ValueString()), Normalize(prior.ValueString())
	return c != p && Mask(c) == p
}

// SuppressFormOnlyChange turns a plan whose only change is the form of
// user_data into a no-op. The configured value differing from state makes the
// framework mark every Computed attribute without a state-copying modifier
// unknown before KeepPriorIfEquivalent runs; this restores those from state
// when nothing else differs. Only unknowns whose config is null are restored,
// so an unknown configured value still counts as a change.
func SuppressFormOnlyChange(config, plan, prior types.String, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if config.IsNull() || config.IsUnknown() || plan.IsUnknown() || !plan.Equal(prior) || config.Equal(prior) {
		return
	}
	restored, err := tftypes.Transform(req.Plan.Raw, func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if v.IsKnown() {
			return v, nil
		}
		if c, _, err := tftypes.WalkAttributePath(req.Config.Raw, p); err != nil || !c.(tftypes.Value).IsNull() {
			return v, nil
		}
		s, _, err := tftypes.WalkAttributePath(req.State.Raw, p)
		if err != nil {
			return v, nil
		}
		return s.(tftypes.Value), nil
	})
	if err == nil && restored.Equal(req.State.Raw) {
		resp.Plan = tfsdk.Plan{Schema: req.Plan.Schema, Raw: req.State.Raw.Copy()}
	}
}

// Diagnostics. All are resource-level: an attribute-attributed diagnostic
// makes Terraform print the configuration line, which would show a password.
const (
	keptMaskedSummary = "servers_settings.user_data: changes to lines the API hides are not detected"
	keptMaskedDetail  = "The API returns passwd: and password: values in user_data as ******, and the " +
		"configured user_data differs from the imported value only in those lines. Terraform keeps " +
		"the imported value and plans no change for them: it cannot detect changes to those lines " +
		"on this imported cluster.\n\n" +
		"Use hashed_passwd or SSH keys instead of plain passwords. To rebuild with the configured " +
		"user_data on purpose, change another part of it: that replaces a virtual GPU cluster and " +
		"re-images every server of a bare metal GPU cluster."

	maskedSendSummary = "servers_settings.user_data holds values the API hid"
	maskedSendDetail  = "user_data contains a passwd: or password: line whose value is ******, as the API " +
		"returns it, and this plan sends user_data to the API (create or re-image), which " +
		"would set that literal value. Put the real user_data in the configuration, without " +
		"ignore_changes on servers_settings.user_data for this apply. If it is there already, " +
		"Terraform keeps the imported value because the two differ only in those lines: change " +
		"another part of user_data in the same apply so the configured value is sent. Removing " +
		"those lines instead means the re-created or re-imaged servers get no password from them."

	maskedReimageSummary = "servers_settings.user_data holds values the API hid: this apply re-images with them"
	maskedReimageDetail  = "user_data contains a passwd: or password: line whose value is ******, as the API " +
		"returns it, and this plan re-images the servers in place, which would send that literal value. " +
		"The apply stops before any request unless the cluster is replaced instead (terraform plan " +
		"-replace or replace_triggered_by), which creates it from the configured user_data. To re-image, " +
		"put the real user_data in the configuration and change another part of it in the same apply."

	legacySummary = "servers_settings.user_data is base64-encoded"
	legacyDetail  = "user_data is now plain text: if the configuration uses base64encode(), remove it. " +
		"The value is decoded and sent as before, and switching only the form plans no update. Under " +
		"ignore_changes on user_data this warning repeats until the cluster is imported again."

	passwordSummary = "servers_settings.user_data has a password the API masks"
	passwordDetail  = "user_data contains a passwd: or password: line. The API returns its value as " +
		"******, so after an import Terraform cannot detect changes to that line. Prefer SSH keys " +
		"with lock_passwd: true, or hashed_passwd (not masked), or servers_settings.credentials." +
		"password_wo in place of user_data."
)

// PlanDiagnostics returns the user_data diagnostics for a plan: an error when
// the value the plan sends holds masked lines, a warning when the prior value
// was kept because the configuration differs only in masked lines, and
// warnings for a base64 configured value and for passwords the API masks.
// planned is the value after plan modifiers; prior is null on create. sent is
// the value the apply sends to the API, or null when it sends none: the
// planned value on create. It is unknown on a replace: core then plans Create
// again from the original configuration (without ignore_changes) and no prior
// state, and that create plan checks the value it sends. This plan's
// configuration may hold the prior value instead, under ignore_changes. For a
// plan that re-images in place use ReimageDiagnostics.
func PlanDiagnostics(config, planned, prior, sent types.String) diag.Diagnostics {
	diags := legacyDiagnostics(config)
	switch {
	case sendsMasked(sent):
		diags.Append(SentDiagnostics(sent)...)
	case sent.IsNull() && keptMasked(config, planned, prior):
		diags.AddWarning(keptMaskedSummary, keptMaskedDetail)
	case known(planned) && Mask(Normalize(planned.ValueString())) != Normalize(planned.ValueString()):
		diags.AddWarning(passwordSummary, passwordDetail)
	}
	return diags
}

// ReimageDiagnostics is PlanDiagnostics for a plan that re-images the servers
// in place with the planned value. A masked value only warns here: a
// provider's plan cannot see a replacement core forces (terraform plan
// -replace, replace_triggered_by), which runs Create from the configuration
// instead of the re-image, and an error would block it. Update calls
// SentDiagnostics before any request, so an in-place re-image still stops.
func ReimageDiagnostics(config, planned, prior types.String) diag.Diagnostics {
	if !sendsMasked(planned) {
		return PlanDiagnostics(config, planned, prior, planned)
	}
	diags := legacyDiagnostics(config)
	diags.AddWarning(maskedReimageSummary, maskedReimageDetail)
	return diags
}

// SentDiagnostics returns an error when sent, the value about to reach the
// API, holds lines the API masked.
func SentDiagnostics(sent types.String) diag.Diagnostics {
	var diags diag.Diagnostics
	if sendsMasked(sent) {
		diags.AddError(maskedSendSummary, maskedSendDetail)
	}
	return diags
}

func sendsMasked(sent types.String) bool {
	return known(sent) && maskedLine.MatchString(Normalize(sent.ValueString()))
}

func legacyDiagnostics(config types.String) diag.Diagnostics {
	var diags diag.Diagnostics
	if known(config) {
		if _, ok := decodeLegacy(config.ValueString()); ok {
			diags.AddWarning(legacySummary, legacyDetail)
		}
	}
	return diags
}
