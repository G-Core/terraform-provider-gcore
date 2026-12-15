package cloud_network_subnet_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/option"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/G-Core/terraform-provider-gcore/internal/services/cloud_network_subnet"
)

const (
	testNetworkID = "11111111-1111-4111-8111-111111111111"
	testSubnetID  = "33333333-3333-4333-8333-333333333333"
	testTaskID    = "22222222-2222-4222-8222-222222222222"
)

// recordedRequest is one write request that the fake API received.
type recordedRequest struct {
	method string
	path   string
	body   map[string]any
}

// fakeSubnetAPI serves the endpoints that Create and Update call. It records
// every write, and returns the same subnet for every subnet read. gatewayIP is
// the gateway_ip that subnet reads return; nil means the subnet has no gateway.
type fakeSubnetAPI struct {
	t         *testing.T
	gatewayIP any

	mu     sync.Mutex
	writes []recordedRequest
}

func (f *fakeSubnetAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == http.MethodPost || r.Method == http.MethodPatch:
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			f.t.Errorf("%s body is not a JSON object: %s: %q", r.Method, err, raw)
		}
		f.writes = append(f.writes, recordedRequest{method: r.Method, path: r.URL.Path, body: body})
		if r.Method == http.MethodPost {
			_ = json.NewEncoder(w).Encode(map[string]any{"tasks": []string{testTaskID}})
			return
		}
		_ = json.NewEncoder(w).Encode(f.subnet())
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/cloud/v1/tasks/"):
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":                testTaskID,
			"state":             "FINISHED",
			"created_resources": map[string]any{"subnets": []string{testSubnetID}},
		})
	case r.Method == http.MethodGet:
		_ = json.NewEncoder(w).Encode(f.subnet())
	default:
		f.t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (f *fakeSubnetAPI) subnet() map[string]any {
	return map[string]any{
		"id":              testSubnetID,
		"name":            "tf-test-subnet",
		"cidr":            "10.0.0.0/24",
		"network_id":      testNetworkID,
		"ip_version":      4,
		"enable_dhcp":     true,
		"gateway_ip":      f.gatewayIP,
		"dns_nameservers": []string{},
		"host_routes":     []any{},
		"tags":            []any{},
		"region":          "Luxembourg",
		"region_id":       2,
		"project_id":      1,
		"created_at":      "2026-01-01T00:00:00Z",
		"updated_at":      "2026-01-01T00:00:00Z",
	}
}

func (f *fakeSubnetAPI) recordedWrites() []recordedRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]recordedRequest(nil), f.writes...)
}

// TestCloudNetworkSubnetCreateSendsConnectToNetworkRouterFalse checks that
// Create always sends `connect_to_network_router: false`. The API default is
// true, and the request fails when the network has no router.
func TestCloudNetworkSubnetCreateSendsConnectToNetworkRouterFalse(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	api := &fakeSubnetAPI{t: t, gatewayIP: "10.0.0.1"}
	srv := httptest.NewServer(api)
	defer srv.Close()

	config := baseConfig()
	resp := createSubnet(ctx, t, srv.URL, config)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", resp.Diagnostics.Errors())
	}

	writes := api.recordedWrites()
	if len(writes) != 1 {
		t.Fatalf("got writes %+v, want exactly one POST", writes)
	}
	if want := "/cloud/v1/subnets/1/2"; writes[0].path != want {
		t.Fatalf("POST path %s, want %s", writes[0].path, want)
	}
	if got := writes[0].body["connect_to_network_router"]; got != false {
		t.Fatalf("connect_to_network_router = %v, want false; body %v", got, writes[0].body)
	}
}

// baseConfig returns the attributes of a minimal subnet configuration.
func baseConfig() map[string]tftypes.Value {
	return map[string]tftypes.Value{
		"project_id": tftypes.NewValue(tftypes.Number, 1),
		"region_id":  tftypes.NewValue(tftypes.Number, 2),
		"name":       tftypes.NewValue(tftypes.String, "tf-test-subnet"),
		"cidr":       tftypes.NewValue(tftypes.String, "10.0.0.0/24"),
		"network_id": tftypes.NewValue(tftypes.String, testNetworkID),
	}
}

// createSubnet runs Create with the config as both config and plan. Computed
// attributes that are not in the config are unknown in the plan, as Terraform
// would plan them.
func createSubnet(ctx context.Context, t *testing.T, baseURL string, config map[string]tftypes.Value) *resource.CreateResponse {
	t.Helper()
	schema := cloud_network_subnet.ResourceSchema(ctx)

	r := configuredSubnetResource(ctx, t, baseURL)
	req := resource.CreateRequest{
		Config: tfsdk.Config{Raw: subnetValue(ctx, t, config, false), Schema: schema},
		Plan:   tfsdk.Plan{Raw: subnetValue(ctx, t, config, true), Schema: schema},
	}
	resp := &resource.CreateResponse{State: tfsdk.State{Raw: subnetNull(ctx), Schema: schema}}
	r.Create(ctx, req, resp)
	return resp
}

func configuredSubnetResource(ctx context.Context, t *testing.T, baseURL string) resource.Resource {
	t.Helper()

	client := gcore.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("unit-test"),
		option.WithMaxRetries(0),
	)

	r := cloud_network_subnet.NewResource()
	configurable, ok := r.(resource.ResourceWithConfigure)
	if !ok {
		t.Fatal("the cloud_network_subnet resource no longer implements Configure")
	}
	configureResp := &resource.ConfigureResponse{}
	configurable.Configure(ctx, resource.ConfigureRequest{ProviderData: &client}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	return r
}

func subnetType(ctx context.Context) tftypes.Object {
	return cloud_network_subnet.ResourceSchema(ctx).Type().TerraformType(ctx).(tftypes.Object)
}

// subnetValue builds a resource object from the given overrides. The other
// attributes are null, or unknown when unknownComputed is set and the
// attribute is computed.
func subnetValue(ctx context.Context, t *testing.T, overrides map[string]tftypes.Value, unknownComputed bool) tftypes.Value {
	t.Helper()
	schema := cloud_network_subnet.ResourceSchema(ctx)
	objType := subnetType(ctx)
	values := map[string]tftypes.Value{}
	for name, attrType := range objType.AttributeTypes {
		value := tftypes.NewValue(attrType, nil)
		if unknownComputed && schema.Attributes[name].IsComputed() {
			value = tftypes.NewValue(attrType, tftypes.UnknownValue)
		}
		values[name] = value
	}
	for name, value := range overrides {
		if _, ok := objType.AttributeTypes[name]; !ok {
			t.Fatalf("no attribute %q in the object type", name)
		}
		values[name] = value
	}
	return tftypes.NewValue(objType, values)
}

func subnetNull(ctx context.Context) tftypes.Value {
	return tftypes.NewValue(subnetType(ctx), nil)
}

var _ = reflect.DeepEqual
