package cloud_network_router_test

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/G-Core/terraform-provider-gcore/internal/services/cloud_network_router"
)

func TestRouterGatewayRemovalPatch(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	gateway, diags := customfield.NewObject(ctx, &cloud_network_router.CloudNetworkRouterExternalGatewayInfoModel{
		NetworkID:  types.StringValue("external-network"),
		EnableSnat: types.BoolValue(true),
	})
	if diags.HasError() {
		t.Fatalf("build gateway: %v", diags)
	}
	withGateway := cloud_network_router.CloudNetworkRouterModel{Name: types.StringValue("router"), ExternalGatewayInfo: gateway}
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
