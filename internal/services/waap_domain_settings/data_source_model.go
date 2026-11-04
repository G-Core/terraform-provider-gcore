// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package waap_domain_settings

import (
	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type WaapDomainSettingsDataSourceModel struct {
	ID       types.Int64                                                     `tfsdk:"id" path:"domain_id,computed"`
	DomainID types.Int64                                                     `tfsdk:"domain_id" path:"domain_id,required"`
	API      customfield.NestedObject[WaapDomainSettingsAPIDataSourceModel]  `tfsdk:"api" json:"api,computed"`
	DDOS     customfield.NestedObject[WaapDomainSettingsDDOSDataSourceModel] `tfsdk:"ddos" json:"ddos,computed"`
}

type WaapDomainSettingsAPIDataSourceModel struct {
	APIURLs customfield.List[types.String] `tfsdk:"api_urls" json:"api_urls,computed"`
	IsAPI   types.Bool                     `tfsdk:"is_api" json:"is_api,computed"`
}

type WaapDomainSettingsDDOSDataSourceModel struct {
	BurstThreshold     types.Int64 `tfsdk:"burst_threshold" json:"burst_threshold,computed"`
	GlobalThreshold    types.Int64 `tfsdk:"global_threshold" json:"global_threshold,computed"`
	SubSecondThreshold types.Int64 `tfsdk:"sub_second_threshold" json:"sub_second_threshold,computed"`
}
