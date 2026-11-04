// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package waap_domain_settings

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

var _ resource.ResourceWithUpgradeState = (*WaapDomainSettingsResource)(nil)

func (r *WaapDomainSettingsResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{}
}
