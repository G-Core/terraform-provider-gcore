// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_network_router

import (
	"context"

	"github.com/G-Core/terraform-provider-gcore/internal/apijson"
	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CloudNetworkRouterModel struct {
	ID                  types.String                                                         `tfsdk:"id" json:"id,computed"`
	ProjectID           types.Int64                                                          `tfsdk:"project_id" path:"project_id,optional"`
	RegionID            types.Int64                                                          `tfsdk:"region_id" path:"region_id,optional"`
	Interfaces          customfield.NestedObjectList[CloudNetworkRouterInterfacesModel]      `tfsdk:"interfaces" json:"interfaces,computed_optional"`
	Name                types.String                                                         `tfsdk:"name" json:"name,required"`
	ExternalGatewayInfo customfield.NestedObject[CloudNetworkRouterExternalGatewayInfoModel] `tfsdk:"external_gateway_info" json:"external_gateway_info,computed_optional"`
	Routes              customfield.NestedObjectList[CloudNetworkRouterRoutesModel]          `tfsdk:"routes" json:"routes,computed_optional"`
	CreatedAt           timetypes.RFC3339                                                    `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	CreatorTaskID       types.String                                                         `tfsdk:"creator_task_id" json:"creator_task_id,computed"`
	Distributed         types.Bool                                                           `tfsdk:"distributed" json:"distributed,computed"`
	Region              types.String                                                         `tfsdk:"region" json:"region,computed"`
	Status              types.String                                                         `tfsdk:"status" json:"status,computed"`
}

func (m CloudNetworkRouterModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m CloudNetworkRouterModel) MarshalJSONForUpdate(state CloudNetworkRouterModel) (data []byte, err error) {
	// Interfaces are managed via attach/detach API calls, exclude from PATCH
	mCopy := m
	mCopy.Interfaces = state.Interfaces

	// The router PATCH endpoint requires the full external_gateway_info
	// block whenever any subfield changes — network_id is server-required
	// even when the user only toggles enable_snat. MarshalForPatch normally
	// emits per-subfield diffs, which would send {"enable_snat":false} alone
	// and the API rejects with `400 ... 'network_id': ['Field required']`.
	// Force full-object emission by zeroing the state's gateway when it
	// differs from the plan, so the encoder sees plan=non-null, state=null
	// and emits every subfield.
	stateCopy := state
	if !m.ExternalGatewayInfo.IsNull() && !m.ExternalGatewayInfo.IsUnknown() &&
		!m.ExternalGatewayInfo.Equal(state.ExternalGatewayInfo) {
		stateCopy.ExternalGatewayInfo = customfield.NestedObject[CloudNetworkRouterExternalGatewayInfoModel]{}
	}

	return apijson.MarshalForPatch(mCopy, stateCopy)
}

// NormalizeExternalGateway sets external_gateway_info to null when the router
// has no gateway. Router.ExternalGatewayInfo in the SDK is a value type, so a
// router without a gateway comes back as an empty object
func (m *CloudNetworkRouterModel) NormalizeExternalGateway(ctx context.Context) {
	if m.ExternalGatewayInfo.IsNull() || m.ExternalGatewayInfo.IsUnknown() {
		return
	}
	gateway, diags := m.ExternalGatewayInfo.Value(ctx)
	if diags.HasError() || gateway == nil {
		return
	}
	if gateway.NetworkID.ValueString() == "" {
		m.ExternalGatewayInfo = customfield.NullObject[CloudNetworkRouterExternalGatewayInfoModel](ctx)
	}
}

type CloudNetworkRouterInterfacesModel struct {
	SubnetID types.String `tfsdk:"subnet_id" json:"subnet_id,required,no_refresh"`
}

type CloudNetworkRouterExternalGatewayInfoModel struct {
	NetworkID  types.String `tfsdk:"network_id" json:"network_id,computed_optional"`
	EnableSnat types.Bool   `tfsdk:"enable_snat" json:"enable_snat,computed_optional"`
}

type CloudNetworkRouterRoutesModel struct {
	Destination types.String `tfsdk:"destination" json:"destination,required"`
	Nexthop     types.String `tfsdk:"nexthop" json:"nexthop,required"`
}
