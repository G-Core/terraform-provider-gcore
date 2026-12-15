package cloud_network_router

import (
	"context"

	"github.com/tidwall/gjson"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
)

// ClearRemovedGateway sets external_gateway_info to null when the router GET
// response has no gateway. UnmarshalComputed keeps the state value for a JSON
// null, so without this a gateway removed outside Terraform stays in state and
// the plan never adds it back
func (m *CloudNetworkRouterModel) ClearRemovedGateway(ctx context.Context, body []byte) {
	gateway := gjson.GetBytes(body, "external_gateway_info")
	if gateway.Exists() && gateway.Type == gjson.Null {
		m.ExternalGatewayInfo = customfield.NullObject[CloudNetworkRouterExternalGatewayInfoModel](ctx)
	}
}
