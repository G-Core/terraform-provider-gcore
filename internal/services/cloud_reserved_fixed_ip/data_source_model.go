// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_reserved_fixed_ip

import (
	"context"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CloudReservedFixedIPDataSourceModel struct {
	PortID              types.String                                                                         `tfsdk:"port_id" path:"port_id,required"`
	ProjectID           types.Int64                                                                          `tfsdk:"project_id" path:"project_id,optional"`
	RegionID            types.Int64                                                                          `tfsdk:"region_id" path:"region_id,optional"`
	CreatedAt           timetypes.RFC3339                                                                    `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	CreatorTaskID       types.String                                                                         `tfsdk:"creator_task_id" json:"creator_task_id,computed"`
	FixedIPAddress      types.String                                                                         `tfsdk:"fixed_ip_address" json:"fixed_ip_address,computed"`
	FixedIpv6Address    types.String                                                                         `tfsdk:"fixed_ipv6_address" json:"fixed_ipv6_address,computed"`
	IsExternal          types.Bool                                                                           `tfsdk:"is_external" json:"is_external,computed"`
	IsVip               types.Bool                                                                           `tfsdk:"is_vip" json:"is_vip,computed"`
	Name                types.String                                                                         `tfsdk:"name" json:"name,computed"`
	NetworkID           types.String                                                                         `tfsdk:"network_id" json:"network_id,computed"`
	Region              types.String                                                                         `tfsdk:"region" json:"region,computed"`
	Status              types.String                                                                         `tfsdk:"status" json:"status,computed"`
	SubnetID            types.String                                                                         `tfsdk:"subnet_id" json:"subnet_id,computed"`
	SubnetV6ID          types.String                                                                         `tfsdk:"subnet_v6_id" json:"subnet_v6_id,computed"`
	UpdatedAt           timetypes.RFC3339                                                                    `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	AllowedAddressPairs customfield.NestedObjectList[CloudReservedFixedIPAllowedAddressPairsDataSourceModel] `tfsdk:"allowed_address_pairs" json:"allowed_address_pairs,computed"`
	Attachments         customfield.NestedObjectList[CloudReservedFixedIPAttachmentsDataSourceModel]         `tfsdk:"attachments" json:"attachments,computed"`
}

func (m *CloudReservedFixedIPDataSourceModel) toReadParams(_ context.Context) (params cloud.ReservedFixedIPGetParams, diags diag.Diagnostics) {
	params = cloud.ReservedFixedIPGetParams{}

	if !m.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(m.ProjectID.ValueInt64())
	}
	if !m.RegionID.IsNull() {
		params.RegionID = param.NewOpt(m.RegionID.ValueInt64())
	}

	return
}

type CloudReservedFixedIPAllowedAddressPairsDataSourceModel struct {
	IPAddress  types.String `tfsdk:"ip_address" json:"ip_address,computed"`
	MacAddress types.String `tfsdk:"mac_address" json:"mac_address,computed"`
}

type CloudReservedFixedIPAttachmentsDataSourceModel struct {
	ResourceID   types.String `tfsdk:"resource_id" json:"resource_id,computed"`
	ResourceType types.String `tfsdk:"resource_type" json:"resource_type,computed"`
}
