package cloud_network_router_test

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/G-Core/terraform-provider-gcore/internal/services/cloud_network_router"
)

func TestRouterGatewayPatch(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	gatewayModel := func(networkID types.String, enableSnat bool) cloud_network_router.CloudNetworkRouterModel {
		gateway, diags := customfield.NewObject(ctx, &cloud_network_router.CloudNetworkRouterExternalGatewayInfoModel{
			NetworkID:  networkID,
			EnableSnat: types.BoolValue(enableSnat),
		})
		if diags.HasError() {
			t.Fatalf("build gateway: %v", diags)
		}
		return cloud_network_router.CloudNetworkRouterModel{Name: types.StringValue("router"), ExternalGatewayInfo: gateway}
	}
	withGateway := gatewayModel(types.StringValue("external-network"), true)
	withoutGateway := withGateway
	withoutGateway.ExternalGatewayInfo = customfield.NullObject[cloud_network_router.CloudNetworkRouterExternalGatewayInfoModel](ctx)

	for _, tc := range []struct {
		name        string
		plan, state cloud_network_router.CloudNetworkRouterModel
		wantGateway string
	}{
		{"remove", withoutGateway, withGateway, "null"},
		{"already absent", withoutGateway, withoutGateway, ""},
		{"unchanged", withGateway, withGateway, ""},
		// the platform picks the network, so the body must leave network_id out
		{"add without network", gatewayModel(types.StringUnknown(), true), withoutGateway, `{"enable_snat":true}`},
		{"add with network", withGateway, withoutGateway, `{"enable_snat":true,"network_id":"external-network"}`},
		// the router keeps the value of a field that the body leaves out
		{"change snat", gatewayModel(types.StringValue("external-network"), false), withGateway, `{"enable_snat":false}`},
		{"change network", gatewayModel(types.StringValue("other-network"), true), withGateway, `{"network_id":"other-network"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			patch, err := tc.plan.MarshalJSONForUpdate(tc.state)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if len(patch) > 0 {
				if err := json.Unmarshal(patch, &fields); err != nil {
					t.Fatal(err)
				}
			}
			if got := string(fields["external_gateway_info"]); got != tc.wantGateway {
				t.Fatalf("external_gateway_info = %q, want %q (patch: %s)", got, tc.wantGateway, patch)
			}
		})
	}
}
