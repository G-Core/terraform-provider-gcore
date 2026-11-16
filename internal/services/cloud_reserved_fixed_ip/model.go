// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_reserved_fixed_ip

import (
	"github.com/G-Core/terraform-provider-gcore/internal/apijson"
	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CloudReservedFixedIPModel struct {
	ID                  types.String                                                               `tfsdk:"id" json:"id,computed"`
	ProjectID           types.Int64                                                                `tfsdk:"project_id" path:"project_id,optional"`
	RegionID            types.Int64                                                                `tfsdk:"region_id" path:"region_id,optional"`
	Type                types.String                                                               `tfsdk:"type" json:"type,required,no_refresh"`
	IPAddress           types.String                                                               `tfsdk:"ip_address" json:"ip_address,optional,no_refresh"`
	IPFamily            types.String                                                               `tfsdk:"ip_family" json:"ip_family,optional,no_refresh"`
	NetworkID           types.String                                                               `tfsdk:"network_id" json:"network_id,computed_optional"`
	PortID              types.String                                                               `tfsdk:"port_id" json:"port_id,computed_optional"`
	SubnetID            types.String                                                               `tfsdk:"subnet_id" json:"subnet_id,computed_optional"`
	IsVip               types.Bool                                                                 `tfsdk:"is_vip" json:"is_vip,computed_optional"`
	CreatedAt           timetypes.RFC3339                                                          `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	CreatorTaskID       types.String                                                               `tfsdk:"creator_task_id" json:"creator_task_id,computed"`
	FixedIPAddress      types.String                                                               `tfsdk:"fixed_ip_address" json:"fixed_ip_address,computed"`
	FixedIpv6Address    types.String                                                               `tfsdk:"fixed_ipv6_address" json:"fixed_ipv6_address,computed"`
	IsExternal          types.Bool                                                                 `tfsdk:"is_external" json:"is_external,computed"`
	Name                types.String                                                               `tfsdk:"name" json:"name,computed"`
	Region              types.String                                                               `tfsdk:"region" json:"region,computed"`
	Status              types.String                                                               `tfsdk:"status" json:"status,computed"`
	SubnetV6ID          types.String                                                               `tfsdk:"subnet_v6_id" json:"subnet_v6_id,computed"`
	UpdatedAt           timetypes.RFC3339                                                          `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	AllowedAddressPairs customfield.NestedObjectList[CloudReservedFixedIPAllowedAddressPairsModel] `tfsdk:"allowed_address_pairs" json:"allowed_address_pairs,computed"`
	Attachments         customfield.NestedObjectList[CloudReservedFixedIPAttachmentsModel]         `tfsdk:"attachments" json:"attachments,computed"`
}

func (m CloudReservedFixedIPModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m CloudReservedFixedIPModel) MarshalJSONForUpdate(state CloudReservedFixedIPModel) (data []byte, err error) {
	return apijson.MarshalForPatch(m, state)
}

type CloudReservedFixedIPAllowedAddressPairsModel struct {
	IPAddress  types.String `tfsdk:"ip_address" json:"ip_address,computed"`
	MacAddress types.String `tfsdk:"mac_address" json:"mac_address,computed"`
}

type CloudReservedFixedIPAttachmentsModel struct {
	ResourceID   types.String `tfsdk:"resource_id" json:"resource_id,computed"`
	ResourceType types.String `tfsdk:"resource_type" json:"resource_type,computed"`
}
