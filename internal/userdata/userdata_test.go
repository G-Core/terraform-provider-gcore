package userdata

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

const cloudConfig = "#cloud-config\nusers:\n  - name: ops\n    lock_passwd: true\n"

func TestLegacyDetection(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		in, normalized string
		legacy         bool
	}{
		"plain cloud-config":  {cloudConfig, cloudConfig, false},
		"plain shell script":  {"#!/bin/bash\necho hi\n", "#!/bin/bash\necho hi\n", false},
		"mime multipart":      {"Content-Type: multipart/mixed\n", "Content-Type: multipart/mixed\n", false},
		"base64 cloud-config": {b64(cloudConfig), cloudConfig, true},
		"empty":               {"", "", false},
		"unpadded base64":     {"YWJjZA", "YWJjZA", false},
		// Go's decoder skips \r and \n, so wrapped base64 counts as legacy;
		// ForAPI re-encodes it canonically.
		"base64 with newlines": {b64(cloudConfig)[:8] + "\n" + b64(cloudConfig)[8:], cloudConfig, true},
		// The API's b64decode accepts nonzero padding bits; so must this, or
		// such a legacy value would be encoded twice.
		"nonzero padding bits": {"IyEvYmluL2Jhc2gKZWNobyBoaQp=", "#!/bin/bash\necho hi\n", true},
		"space is not base64":  {"YWJj ZA==", "YWJj ZA==", false},
		// A plain value that happens to be valid base64 decoding to UTF-8 is
		// treated as legacy everywhere: decoded, and the decoded text is sent.
		// Real cloud-init cannot look like this: it needs a '#' or
		// "Content-Type:" header, and neither '#' nor ':' is base64.
		"plain word that is valid base64": {"YWJj", "abc", true},
		// Valid base64 that does not decode to UTF-8 (base64gzip output) is
		// plain text: it is encoded once more on the way out. The API rejected
		// it before (it decodes user_data as UTF-8), so nothing worked with it.
		"base64 of non-UTF-8 bytes": {base64.StdEncoding.EncodeToString([]byte{0x1f, 0x8b, 0x08, 0x00, 0xff}), base64.StdEncoding.EncodeToString([]byte{0x1f, 0x8b, 0x08, 0x00, 0xff}), false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, legacy := decodeLegacy(tc.in)
			if legacy != tc.legacy {
				t.Errorf("decodeLegacy legacy = %v, want %v", legacy, tc.legacy)
			}
			if got := Normalize(tc.in); got != tc.normalized {
				t.Errorf("Normalize = %q, want %q", got, tc.normalized)
			}
		})
	}
}

func TestForAPINeverDoubleEncodes(t *testing.T) {
	t.Parallel()
	if got := ForAPI(types.StringValue(cloudConfig)).ValueString(); got != b64(cloudConfig) {
		t.Errorf("plain: got %q, want base64 of it", got)
	}
	if got := ForAPI(types.StringValue(b64(cloudConfig))).ValueString(); got != b64(cloudConfig) {
		t.Errorf("canonical legacy base64 must be sent unchanged, got %q", got)
	}
	if got := ForAPI(types.StringValue("IyEvYmluL2Jhc2gKZWNobyBoaQp=")).ValueString(); got != b64("#!/bin/bash\necho hi\n") {
		t.Errorf("non-canonical legacy base64 must be sent canonical, got %q", got)
	}
	if !ForAPI(types.StringNull()).IsNull() || !ForAPI(types.StringUnknown()).IsUnknown() {
		t.Error("null and unknown must pass through")
	}
	// Whatever form the value is in, the API decodes it back to the text.
	for _, v := range []string{cloudConfig, b64(cloudConfig), b64(cloudConfig)[:8] + "\r\n" + b64(cloudConfig)[8:]} {
		dec, err := base64.StdEncoding.DecodeString(ForAPI(types.StringValue(v)).ValueString())
		if err != nil || string(dec) != cloudConfig {
			t.Errorf("ForAPI(%q) does not decode to the text: %q, %v", v, dec, err)
		}
	}
}

// TestMaskMatchesAPI pins the port of the API's two re.sub(..., MULTILINE)
// calls; expected values are what Python produces for the same input.
func TestMaskMatchesAPI(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ in, want string }{
		"passwd":              {"passwd: s3cret\n", "passwd: ******\n"},
		"password indented":   {"users:\n  - name: u\n    password: s3cret\n", "users:\n  - name: u\n    password: ******\n"},
		"tab separator":       {"passwd:\tx y z\n", "passwd:\t******\n"},
		"already masked":      {"passwd: ******\n", "passwd: ******\n"},
		"value on next line":  {"passwd:\n  s3cret\n", "passwd:\n  ******\n"},
		"no space after key":  {"passwd:s3cret\n", "passwd:s3cret\n"},
		"hashed_passwd":       {"hashed_passwd: $6$abc\n", "hashed_passwd: $6$abc\n"},
		"plain_text_passwd":   {"plain_text_passwd: x\n", "plain_text_passwd: x\n"},
		"chpasswd":            {"chpasswd:\n  expire: false\n", "chpasswd:\n  expire: false\n"},
		"list item key":       {"- password: x\n", "- password: x\n"},
		"two lines, last eol": {"passwd: a\npassword: b", "passwd: ******\npassword: ******"},
		// Python's \s is Unicode-aware on str; Go's is ASCII only.
		"nbsp separator":       {"passwd:\u00a0x\n", "passwd:\u00a0******\n"},
		"vertical tab":         {"\vpasswd:\vx\n", "\vpasswd:\v******\n"},
		"ideographic space":    {"\u3000password:\u3000x\n", "\u3000password:\u3000******\n"},
		"line separator value": {"passwd: a\u2028b\n", "passwd: ******\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := Mask(tc.in); got != tc.want {
				t.Errorf("Mask(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestKeepPriorIfEquivalent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	plain, legacy := types.StringValue(cloudConfig), types.StringValue(b64(cloudConfig))
	other := types.StringValue("#cloud-config\n{}\n")
	for name, tc := range map[string]struct{ plan, state, want types.String }{
		"plain config, base64 state":               {plain, legacy, legacy},
		"base64 config, plain state":               {legacy, plain, plain},
		"real change":                              {other, legacy, other},
		"equal":                                    {plain, plain, plain},
		"create":                                   {plain, types.StringNull(), plain},
		"unknown plan":                             {types.StringUnknown(), plain, types.StringUnknown()},
		"null plan":                                {types.StringNull(), plain, types.StringNull()},
		"masked-only difference keeps prior":       {types.StringValue("passwd: x\n"), types.StringValue("passwd: ******\n"), types.StringValue("passwd: ******\n")},
		"legacy masked prior keeps prior":          {types.StringValue("passwd: x\n"), types.StringValue(b64("passwd: ******\n")), types.StringValue(b64("passwd: ******\n"))},
		"base64 config, masked prior keeps prior":  {types.StringValue(b64("passwd: x\n")), types.StringValue("passwd: ******\n"), types.StringValue("passwd: ******\n")},
		"masked prior, other line changed":         {types.StringValue("a: 1\npasswd: x\n"), types.StringValue("a: 2\npasswd: ******\n"), types.StringValue("a: 1\npasswd: x\n")},
		"real prior, password changed is a change": {types.StringValue("passwd: y\n"), types.StringValue("passwd: x\n"), types.StringValue("passwd: y\n")},
		"masked prior, password line removed":      {types.StringValue("a: 1\n"), types.StringValue("a: 1\npasswd: ******\n"), types.StringValue("a: 1\n")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			resp := &planmodifier.StringResponse{PlanValue: tc.plan}
			KeepPriorIfEquivalent().PlanModifyString(ctx, planmodifier.StringRequest{PlanValue: tc.plan, StateValue: tc.state, ConfigValue: tc.plan}, resp)
			if !resp.PlanValue.Equal(tc.want) {
				t.Errorf("plan = %v, want %v", resp.PlanValue, tc.want)
			}
		})
	}
}

// summaries returns the diagnostics' summaries, failing the test if any
// carries an attribute path or echoes a user_data value.
func summaries(t *testing.T, diags diag.Diagnostics, values ...string) []string {
	t.Helper()
	var out []string
	for _, d := range diags {
		if _, ok := d.(diag.DiagnosticWithPath); ok {
			t.Errorf("diagnostic %q carries an attribute path; Terraform would print the config line", d.Summary())
		}
		for _, v := range values {
			for _, line := range strings.Split(v, "\n") {
				if line = strings.TrimSpace(line); len(line) > 8 && strings.Contains(d.Detail()+d.Summary(), line) {
					t.Errorf("diagnostic %q echoes user_data line %q", d.Summary(), line)
				}
			}
		}
		out = append(out, d.Summary())
	}
	return out
}

func TestPlanDiagnostics(t *testing.T) {
	t.Parallel()
	const (
		real   = "#cloud-config\nruncmd: [echo hi]\npasswd: s3cret-value\n"
		masked = "#cloud-config\nruncmd: [echo hi]\npasswd: ******\n"
		other  = "#cloud-config\nruncmd: [echo bye]\npasswd: s3cret-value\n"
		hashed = "#cloud-config\nusers:\n  - name: u\n    hashed_passwd: $6$rounds=4096$abcdefgh\n    plain_text_passwd: notmasked-by-api\nchpasswd:\n  expire: false\n"
	)
	s := types.StringValue
	null := types.StringNull()
	// planned is the value after KeepPriorIfEquivalent; sent is what the
	// resource computed would reach the API.
	for name, tc := range map[string]struct {
		config, planned, prior, sent types.String
		want                         []string
	}{
		"masked-only difference kept, warns":      {s(real), s(masked), s(masked), null, []string{keptMaskedSummary}},
		"kept, base64 config":                     {s(b64(real)), s(masked), s(masked), null, []string{legacySummary, keptMaskedSummary}},
		"kept, old-import base64 state":           {s(real), s(b64(masked)), s(b64(masked)), null, []string{keptMaskedSummary}},
		"kept, password: line":                    {s("password: x\n"), s("password: ******\n"), s("password: ******\n"), null, []string{keptMaskedSummary}},
		"kept, unicode separator":                 {s("passwd:\u00a0x\n"), s("passwd:\u00a0******\n"), s("passwd:\u00a0******\n"), null, []string{keptMaskedSummary}},
		"ignore_changes: config equals prior":     {s(masked), s(masked), s(masked), null, nil},
		"other lines differ too":                  {s(other), s(other), s(masked), null, []string{passwordSummary}},
		"create with password":                    {s(real), s(real), null, s(real), []string{passwordSummary}},
		"no-op plan with password":                {s(real), s(real), s(real), null, []string{passwordSummary}},
		"hashed/plain_text/chpasswd: no warning":  {s(hashed), s(hashed), null, s(hashed), nil},
		"base64 config warns":                     {s(b64(cloudConfig)), s(b64(cloudConfig)), null, s(b64(cloudConfig)), []string{legacySummary}},
		"base64 password config warns twice":      {s(b64(real)), s(b64(real)), null, s(b64(real)), []string{legacySummary, passwordSummary}},
		"plain config kept as base64 prior":       {s(cloudConfig), s(b64(cloudConfig)), s(b64(cloudConfig)), null, nil},
		"replaced for another reason, real sent":  {s(real), s(masked), s(masked), s(real), nil},
		"create with masked value errors":         {s(masked), s(masked), null, s(masked), []string{maskedSendSummary}},
		"create with base64 masked value errors":  {s(b64(masked)), s(b64(masked)), null, s(b64(masked)), []string{legacySummary, maskedSendSummary}},
		"ignore_changes, replaced errors":         {s(masked), s(masked), s(masked), s(masked), []string{maskedSendSummary}},
		"re-image sends kept masked value errors": {s(real), s(masked), s(masked), s(masked), []string{maskedSendSummary}},
		"masked value plus a real change errors":  {s(strings.Replace(masked, "hi", "bye", 1)), s(strings.Replace(masked, "hi", "bye", 1)), s(masked), s(strings.Replace(masked, "hi", "bye", 1)), []string{maskedSendSummary}},
		"create with masked CRLF value errors":    {s("passwd: ******\r\n"), s("passwd: ******\r\n"), null, s("passwd: ******\r\n"), []string{maskedSendSummary}},
		"create with trailing space errors":       {s("passwd: ****** \n"), s("passwd: ****** \n"), null, s("passwd: ****** \n"), []string{maskedSendSummary}},
		"unknown planned":                         {types.StringUnknown(), types.StringUnknown(), s(masked), types.StringUnknown(), nil},
		"null planned":                            {null, null, s(masked), null, nil},
		"config omitted, prior kept":              {null, s(masked), s(masked), null, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := summaries(t, PlanDiagnostics(tc.config, tc.planned, tc.prior, tc.sent), tc.config.ValueString(), Normalize(tc.config.ValueString()))
			if strings.Join(got, "|") != strings.Join(tc.want, "|") {
				t.Errorf("diagnostics = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestReimageDiagnostics: a re-image that would send masked lines only warns
// (core may replace instead; Update calls SentDiagnostics), and otherwise
// reports what PlanDiagnostics does for a value that is sent.
func TestReimageDiagnostics(t *testing.T) {
	t.Parallel()
	const (
		real   = "#cloud-config\nruncmd: [echo hi]\npasswd: s3cret-value\n"
		masked = "#cloud-config\nruncmd: [echo hi]\npasswd: ******\n"
	)
	s := types.StringValue
	for name, tc := range map[string]struct {
		config, planned, prior types.String
		want                   []string
	}{
		"kept masked value warns":        {s(real), s(masked), s(masked), []string{maskedReimageSummary}},
		"base64 config, kept masked":     {s(b64(real)), s(b64(masked)), s(b64(masked)), []string{legacySummary, maskedReimageSummary}},
		"ignore_changes, masked":         {s(masked), s(masked), s(masked), []string{maskedReimageSummary}},
		"real value sent warns password": {s(real), s(real), s(masked), []string{passwordSummary}},
		"no password, nothing":           {s(cloudConfig), s(cloudConfig), s(cloudConfig), nil},
		"unknown planned, nothing":       {types.StringUnknown(), types.StringUnknown(), s(masked), nil},
		"masked plus real change warns":  {s(strings.Replace(masked, "hi", "bye", 1)), s(strings.Replace(masked, "hi", "bye", 1)), s(masked), []string{maskedReimageSummary}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d := ReimageDiagnostics(tc.config, tc.planned, tc.prior)
			if d.HasError() {
				t.Errorf("ReimageDiagnostics returned an error: %v", d)
			}
			got := summaries(t, d, tc.config.ValueString(), Normalize(tc.config.ValueString()))
			if strings.Join(got, "|") != strings.Join(tc.want, "|") {
				t.Errorf("diagnostics = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSentDiagnostics(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		sent    types.String
		wantErr bool
	}{
		"masked":        {types.StringValue("passwd: ******\n"), true},
		"base64 masked": {types.StringValue(b64("password: ******\n")), true},
		"real password": {types.StringValue("passwd: s3cret\n"), false},
		"null":          {types.StringNull(), false},
		"unknown":       {types.StringUnknown(), false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := SentDiagnostics(tc.sent).HasError(); got != tc.wantErr {
				t.Errorf("error = %v, want %v", got, tc.wantErr)
			}
		})
	}
}
