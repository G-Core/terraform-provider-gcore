package cloud_file_share

import (
	"context"
	"fmt"
	"regexp"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const bytesPerGiB = 1 << 30

// maxGracePeriodSeconds is the longest grace period that the API accepts.
const maxGracePeriodSeconds = 365 * 24 * 60 * 60

// gracePeriodPattern matches the `D HH:MM:SS` format without leading zeros in
// the day count. The API accepts "07 00:00:00" but returns "7 00:00:00", which
// would show as a change in every plan.
var gracePeriodPattern = regexp.MustCompile(`^(0|[1-9]\d*) ([01]\d|2[0-3]):([0-5]\d):([0-5]\d)$`)

// gracePeriodValidator checks that a quota grace period is in the format that
// the API returns, and that it is not more than 365 days.
type gracePeriodValidator struct{}

func (v gracePeriodValidator) Description(_ context.Context) string {
	return "value must be in the `D HH:MM:SS` format, without leading zeros in the day count, and not more than 365 days"
}

func (v gracePeriodValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v gracePeriodValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	value := req.ConfigValue.ValueString()
	match := gracePeriodPattern.FindStringSubmatch(value)
	if match == nil {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid Grace Period",
			fmt.Sprintf("grace_period must be in the `D HH:MM:SS` format, for example \"7 00:00:00\", without leading zeros in the day count. Got %q.", value),
		)
		return
	}

	var parts [4]int64
	for i := range parts {
		n, err := strconv.ParseInt(match[i+1], 10, 64)
		if err != nil {
			// Only a day count too large for int64 fails, and it is over the maximum
			n = maxGracePeriodSeconds + 1
		}
		parts[i] = n
	}
	days, hours, minutes, seconds := parts[0], parts[1], parts[2], parts[3]
	if days > 365 || days*86400+hours*3600+minutes*60+seconds > maxGracePeriodSeconds {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid Grace Period",
			fmt.Sprintf("grace_period must not be more than 365 days. Got %q.", value),
		)
	}
}

// quotaValidator checks share_settings.quota against the share type, the
// file share size and the other limits of the same quota.
type quotaValidator struct{}

func (v *quotaValidator) Description(_ context.Context) string {
	return "share_settings.quota is only allowed when type_name is 'vast', and its limits must be consistent"
}

func (v *quotaValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v *quotaValidator) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config CloudFileShareModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.ShareSettings.IsNull() || config.ShareSettings.IsUnknown() {
		return
	}
	settings, diags := config.ShareSettings.Value(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() || settings.Quota.IsNull() || settings.Quota.IsUnknown() {
		return
	}
	// Read each default quota on its own: decoding the whole quota fails when
	// one default is unknown, and the other one can still be checked
	quota, diags := settings.Quota.ToObjectValue(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	quotaPath := path.Root("share_settings").AtName("quota")

	// Only VAST shares have quotas. The API picks the type when type_name is
	// omitted, so the config must ask for a VAST share explicitly. Another
	// type_name is already rejected by typeNameShareSettingsValidator.
	if config.TypeName.IsNull() {
		resp.Diagnostics.AddAttributeError(
			quotaPath,
			"Missing Required Attribute",
			"quota needs type_name = \"vast\", because only VAST file shares have quotas",
		)
	}

	var maxBytes *int64
	if !config.Size.IsNull() && !config.Size.IsUnknown() {
		b := config.Size.ValueInt64() * bytesPerGiB
		maxBytes = &b
	}

	for _, name := range []string{"default_user_quota", "default_group_quota"} {
		limit, ok := quota.Attributes()[name].(types.Object)
		if !ok || limit.IsNull() || limit.IsUnknown() {
			continue
		}
		// Both defaults have the same attributes
		var q CloudFileShareShareSettingsQuotaDefaultUserQuotaModel
		// Check only this conversion: an error that the other default already
		// reported must not stop this one from being checked
		diags := limit.As(ctx, &q, basetypes.ObjectAsOptions{})
		resp.Diagnostics.Append(diags...)
		if diags.HasError() {
			continue
		}
		validateQuotaLimit(quotaPath.AtName(name), q.HardLimit, q.SoftLimit, q.GracePeriod, maxBytes, resp)
	}
}

// validateQuotaLimit checks one quota. Values that are unknown until apply are
// skipped. maxBytes is nil when the file share size is unknown.
func validateQuotaLimit(p path.Path, hardLimit, softLimit types.Int64, gracePeriod types.String, maxBytes *int64, resp *resource.ValidateConfigResponse) {
	hardKnown := !hardLimit.IsNull() && !hardLimit.IsUnknown()
	softKnown := !softLimit.IsNull() && !softLimit.IsUnknown()

	if hardKnown && maxBytes != nil && hardLimit.ValueInt64() > *maxBytes {
		resp.Diagnostics.AddAttributeError(
			p.AtName("hard_limit"),
			"Invalid Quota Limit",
			fmt.Sprintf("hard_limit must not be more than the file share size, %d bytes. Got %d.", *maxBytes, hardLimit.ValueInt64()),
		)
	}

	if hardKnown && softKnown && softLimit.ValueInt64() > hardLimit.ValueInt64() {
		resp.Diagnostics.AddAttributeError(
			p.AtName("soft_limit"),
			"Invalid Quota Limit",
			fmt.Sprintf("soft_limit must not be more than hard_limit, %d bytes. Got %d.", hardLimit.ValueInt64(), softLimit.ValueInt64()),
		)
	}

	// An unknown grace_period can still resolve to null
	if !gracePeriod.IsNull() && !gracePeriod.IsUnknown() && softLimit.IsNull() {
		resp.Diagnostics.AddAttributeError(
			p.AtName("grace_period"),
			"Missing Required Attribute",
			"grace_period needs soft_limit, because the grace period starts when the usage goes above soft_limit",
		)
	}
}

// emptyQuotaPath is share_settings.quota as a raw attribute path.
var emptyQuotaPath = tftypes.NewAttributePath().WithAttributeName("share_settings").WithAttributeName("quota")

// rejectEmptyQuotaOnCreate fails the plan when a new file share sets
// quota = {}. An empty quota removes both defaults from an existing share, but
// the create request needs at least one default, so the API would reject it.
func rejectEmptyQuotaOnCreate(req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if !req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	raw, _, err := tftypes.WalkAttributePath(req.Config.Raw, emptyQuotaPath)
	if err != nil {
		return
	}
	quota, ok := raw.(tftypes.Value)
	if !ok || quota.IsNull() || !quota.IsKnown() {
		return
	}
	var defaults map[string]tftypes.Value
	if quota.As(&defaults) != nil {
		return
	}
	// A default that is unknown until apply can still be set
	for _, d := range defaults {
		if !d.IsNull() {
			return
		}
	}

	resp.Diagnostics.AddAttributeError(
		path.Root("share_settings").AtName("quota"),
		"Invalid Attribute Value",
		"quota = {} removes both defaults from an existing file share. A new file share needs default_user_quota or default_group_quota. To create a file share without default quotas, omit quota.",
	)
}
