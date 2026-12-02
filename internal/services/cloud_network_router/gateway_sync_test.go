package cloud_network_router_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/option"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/G-Core/terraform-provider-gcore/internal/services/cloud_network_router"
)

const (
	syncRouterID       = "11111111-1111-4111-8111-111111111111"
	syncStateNetworkID = "55555555-5555-4555-8555-555555555555"
)

// TestCloudNetworkRouterReadClearsRemovedGateway checks that a gateway removed
// outside Terraform leaves state, so the next plan adds it back
func TestCloudNetworkRouterReadClearsRemovedGateway(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	schema := cloud_network_router.ResourceSchema(ctx)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || !strings.HasPrefix(r.URL.Path, "/cloud/v1/routers/") {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(syncRouterBody())
	}))
	defer srv.Close()

	state := syncRouterValue(ctx, t, syncGatewayValue(ctx, t, tftypes.NewValue(tftypes.String, syncStateNetworkID)))
	req := resource.ReadRequest{State: tfsdk.State{Raw: state, Schema: schema}}
	resp := &resource.ReadResponse{State: tfsdk.State{Raw: state, Schema: schema}}
	syncRouterResource(ctx, t, srv.URL).Read(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", resp.Diagnostics.Errors())
	}

	var model cloud_network_router.CloudNetworkRouterModel
	if d := resp.State.Get(ctx, &model); d.HasError() {
		t.Fatalf("read state: %v", d)
	}
	if !model.ExternalGatewayInfo.IsNull() {
		t.Fatalf("external_gateway_info = %v, want null", model.ExternalGatewayInfo)
	}
}

// TestCloudNetworkRouterGatewayComputedFieldsStayUnknown checks that adding a
// gateway back leaves its computed fields unknown. A null from state would
// fail the apply with "Provider produced inconsistent result after apply"
func TestCloudNetworkRouterGatewayComputedFieldsStayUnknown(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	schema := cloud_network_router.ResourceSchema(ctx)
	gateway := schema.Attributes["external_gateway_info"].(rschema.SingleNestedAttribute)
	state := tfsdk.State{
		Raw:    syncRouterValue(ctx, t, tftypes.NewValue(syncRouterType(ctx).AttributeTypes["external_gateway_info"], nil)),
		Schema: schema,
	}

	for _, name := range []string{"network_id", "type"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			attrPath := path.Root("external_gateway_info").AtName(name)
			req := planmodifier.StringRequest{
				Path:        attrPath,
				State:       state,
				StateValue:  types.StringNull(),
				ConfigValue: types.StringNull(),
				PlanValue:   types.StringUnknown(),
			}
			resp := &planmodifier.StringResponse{PlanValue: req.PlanValue}
			for _, m := range gateway.Attributes[name].(rschema.StringAttribute).PlanModifiers {
				m.PlanModifyString(ctx, req, resp)
			}
			if resp.Diagnostics.HasError() {
				t.Fatalf("plan %s: %v", attrPath, resp.Diagnostics.Errors())
			}
			if !resp.PlanValue.IsUnknown() {
				t.Fatalf("%s = %v, want unknown", attrPath, resp.PlanValue)
			}
		})
	}
}

func syncRouterResource(ctx context.Context, t *testing.T, baseURL string) resource.Resource {
	t.Helper()
	client := gcore.NewClient(option.WithBaseURL(baseURL), option.WithAPIKey("unit-test"), option.WithMaxRetries(0))
	r := cloud_network_router.NewResource()
	configureResp := &resource.ConfigureResponse{}
	r.(resource.ResourceWithConfigure).Configure(ctx, resource.ConfigureRequest{ProviderData: &client}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configure the resource: %v", configureResp.Diagnostics)
	}
	return r
}

// syncRouterBody returns a router GET response for a router without a gateway
func syncRouterBody() map[string]any {
	return map[string]any{
		"id":                    syncRouterID,
		"name":                  "tf-test-router",
		"status":                "ACTIVE",
		"distributed":           false,
		"external_gateway_info": nil,
		"interfaces":            []any{},
		"routes":                []any{},
		"project_id":            1,
		"region_id":             2,
		"region":                "Luxembourg",
		"created_at":            "2026-01-01T00:00:00Z",
		"creator_task_id":       nil,
	}
}

func syncRouterType(ctx context.Context) tftypes.Object {
	return cloud_network_router.ResourceSchema(ctx).Type().TerraformType(ctx).(tftypes.Object)
}

func syncRouterValue(ctx context.Context, t *testing.T, gateway tftypes.Value) tftypes.Value {
	t.Helper()
	return syncObjectValue(t, syncRouterType(ctx), map[string]tftypes.Value{
		"id":                    tftypes.NewValue(tftypes.String, syncRouterID),
		"project_id":            tftypes.NewValue(tftypes.Number, 1),
		"region_id":             tftypes.NewValue(tftypes.Number, 2),
		"name":                  tftypes.NewValue(tftypes.String, "tf-test-router"),
		"external_gateway_info": gateway,
	})
}

func syncGatewayValue(ctx context.Context, t *testing.T, networkID tftypes.Value) tftypes.Value {
	t.Helper()
	gatewayType := syncRouterType(ctx).AttributeTypes["external_gateway_info"].(tftypes.Object)
	return syncObjectValue(t, gatewayType, map[string]tftypes.Value{
		"network_id":  networkID,
		"enable_snat": tftypes.NewValue(tftypes.Bool, true),
		"type":        tftypes.NewValue(tftypes.String, "manual"),
	})
}

// syncObjectValue builds an object of objType with the given attributes and
// null for every other attribute
func syncObjectValue(t *testing.T, objType tftypes.Object, attrs map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		if v, ok := attrs[name]; ok {
			values[name] = v
			continue
		}
		values[name] = tftypes.NewValue(attrType, nil)
	}
	return tftypes.NewValue(objType, values)
}
