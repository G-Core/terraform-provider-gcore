// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package waap_domain_api_discovery_settings

import (
	"github.com/G-Core/terraform-provider-gcore/internal/apijson"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type WaapDomainAPIDiscoverySettingsModel struct {
	ID                               types.Int64  `tfsdk:"id" json:"-,computed"`
	DomainID                         types.Int64  `tfsdk:"domain_id" path:"domain_id,required"`
	DescriptionFileLocation          types.String `tfsdk:"description_file_location" json:"descriptionFileLocation,computed_optional"`
	DescriptionFileScanEnabled       types.Bool   `tfsdk:"description_file_scan_enabled" json:"descriptionFileScanEnabled,computed_optional"`
	DescriptionFileScanIntervalHours types.Int64  `tfsdk:"description_file_scan_interval_hours" json:"descriptionFileScanIntervalHours,computed_optional"`
	TrafficScanEnabled               types.Bool   `tfsdk:"traffic_scan_enabled" json:"trafficScanEnabled,computed_optional"`
	TrafficScanIntervalHours         types.Int64  `tfsdk:"traffic_scan_interval_hours" json:"trafficScanIntervalHours,computed_optional"`
}

func (m WaapDomainAPIDiscoverySettingsModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m WaapDomainAPIDiscoverySettingsModel) MarshalJSONForUpdate(state WaapDomainAPIDiscoverySettingsModel) (data []byte, err error) {
	return apijson.MarshalForPatch(m, state)
}
