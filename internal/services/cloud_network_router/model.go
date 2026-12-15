// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_network_router

import (
	"github.com/G-Core/terraform-provider-gcore/internal/apijson"
	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CloudNetworkRouterModel struct {
	ID                  types.String                                                         `tfsdk:"id" json:"id,computed"`
	ProjectID           types.Int64                                                          `tfsdk:"project_id" path:"project_id,required"`
	RegionID            types.Int64                                                          `tfsdk:"region_id" path:"region_id,required"`
	Interfaces          *[]*CloudNetworkRouterInterfacesModel                                `tfsdk:"interfaces" json:"interfaces,optional"`
	Name                types.String                                                         `tfsdk:"name" json:"name,required"`
	ExternalGatewayInfo customfield.NestedObject[CloudNetworkRouterExternalGatewayInfoModel] `tfsdk:"external_gateway_info" json:"external_gateway_info,computed_optional"`
	Routes              customfield.NestedObjectList[CloudNetworkRouterRoutesModel]          `tfsdk:"routes" json:"routes,computed_optional"`
	CreatedAt           timetypes.RFC3339                                                    `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	CreatorTaskID       types.String                                                         `tfsdk:"creator_task_id" json:"creator_task_id,computed"`
	Distributed         types.Bool                                                           `tfsdk:"distributed" json:"distributed,computed"`
	Region              types.String                                                         `tfsdk:"region" json:"region,computed"`
	Status              types.String                                                         `tfsdk:"status" json:"status,computed"`
	TaskID              types.String                                                         `tfsdk:"task_id" json:"task_id,computed"`
	UpdatedAt           timetypes.RFC3339                                                    `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
}

func (m CloudNetworkRouterModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m CloudNetworkRouterModel) MarshalJSONForUpdate(state CloudNetworkRouterModel) (data []byte, err error) {
	return apijson.MarshalForPatch(m, state)
}

type CloudNetworkRouterInterfacesModel struct {
	SubnetID types.String `tfsdk:"subnet_id" json:"subnet_id,required,no_refresh"`
}

type CloudNetworkRouterExternalGatewayInfoModel struct {
	EnableSnat types.Bool   `tfsdk:"enable_snat" json:"enable_snat,computed_optional"`
	NetworkID  types.String `tfsdk:"network_id" json:"network_id,optional"`
}

type CloudNetworkRouterRoutesModel struct {
	Destination types.String `tfsdk:"destination" json:"destination,required"`
	Nexthop     types.String `tfsdk:"nexthop" json:"nexthop,required"`
}
