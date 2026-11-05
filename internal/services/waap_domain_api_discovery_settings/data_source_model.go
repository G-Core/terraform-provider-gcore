// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package waap_domain_api_discovery_settings

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type WaapDomainAPIDiscoverySettingsDataSourceModel struct {
	ID                               types.Int64  `tfsdk:"id" path:"domain_id,computed"`
	DomainID                         types.Int64  `tfsdk:"domain_id" path:"domain_id,required"`
	DescriptionFileLocation          types.String `tfsdk:"description_file_location" json:"descriptionFileLocation,computed"`
	DescriptionFileScanEnabled       types.Bool   `tfsdk:"description_file_scan_enabled" json:"descriptionFileScanEnabled,computed"`
	DescriptionFileScanIntervalHours types.Int64  `tfsdk:"description_file_scan_interval_hours" json:"descriptionFileScanIntervalHours,computed"`
	TrafficScanEnabled               types.Bool   `tfsdk:"traffic_scan_enabled" json:"trafficScanEnabled,computed"`
	TrafficScanIntervalHours         types.Int64  `tfsdk:"traffic_scan_interval_hours" json:"trafficScanIntervalHours,computed"`
}
