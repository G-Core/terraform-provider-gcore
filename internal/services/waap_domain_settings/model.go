// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package waap_domain_settings

import (
	"github.com/G-Core/terraform-provider-gcore/internal/apijson"
	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type WaapDomainSettingsModel struct {
	ID       types.Int64                                           `tfsdk:"id" json:"-,computed"`
	DomainID types.Int64                                           `tfsdk:"domain_id" path:"domain_id,required"`
	API      customfield.NestedObject[WaapDomainSettingsAPIModel]  `tfsdk:"api" json:"api,computed_optional"`
	DDOS     customfield.NestedObject[WaapDomainSettingsDDOSModel] `tfsdk:"ddos" json:"ddos,computed_optional"`
}

func (m WaapDomainSettingsModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m WaapDomainSettingsModel) MarshalJSONForUpdate(state WaapDomainSettingsModel) (data []byte, err error) {
	return apijson.MarshalForPatch(m, state)
}

type WaapDomainSettingsAPIModel struct {
	APIURLs customfield.List[types.String] `tfsdk:"api_urls" json:"api_urls,computed_optional"`
	IsAPI   types.Bool                     `tfsdk:"is_api" json:"is_api,computed_optional"`
}

type WaapDomainSettingsDDOSModel struct {
	BurstThreshold  types.Int64 `tfsdk:"burst_threshold" json:"burst_threshold,computed_optional"`
	GlobalThreshold types.Int64 `tfsdk:"global_threshold" json:"global_threshold,computed_optional"`
}
