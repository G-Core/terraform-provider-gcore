package cloud_network_test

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

	"github.com/G-Core/terraform-provider-gcore/internal/services/cloud_network"
)

const (
	testNetworkID = "11111111-1111-4111-8111-111111111111"
	testTaskID    = "22222222-2222-4222-8222-222222222222"
)

// recordedRequest is one write request that the fake API received.
type recordedRequest struct {
	method string
	path   string
	body   map[string]any
}

// fakeNetworkAPI serves the endpoints that Create calls. It records every
// POST, and returns a fixed network for every network read.
type fakeNetworkAPI struct {
	t *testing.T

	mu     sync.Mutex
	writes []recordedRequest
}

func (f *fakeNetworkAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == http.MethodPost:
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			f.t.Errorf("POST body is not a JSON object: %s: %q", err, raw)
		}
		f.writes = append(f.writes, recordedRequest{method: r.Method, path: r.URL.Path, body: body})
		_ = json.NewEncoder(w).Encode(map[string]any{"tasks": []string{testTaskID}})
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/cloud/v1/tasks/"):
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":                testTaskID,
			"state":             "FINISHED",
			"created_resources": map[string]any{"networks": []string{testNetworkID}},
		})
	case r.Method == http.MethodGet:
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":         testNetworkID,
			"name":       "tf-test-network",
			"type":       "vxlan",
			"region":     "Luxembourg",
			"region_id":  2,
			"project_id": 1,
			"created_at": "2026-01-01T00:00:00Z",
			"updated_at": "2026-01-01T00:00:00Z",
			"subnets":    []string{},
			"tags":       []any{},
		})
	default:
		f.t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (f *fakeNetworkAPI) recordedWrites() []recordedRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]recordedRequest(nil), f.writes...)
}

// TestCloudNetworkCreateSendsCreateRouterFalse checks that Create always sends
// `create_router: false`. The API creates a hidden router with a public IP
// when `create_router` is omitted, so the new network must start without one.
func TestCloudNetworkCreateSendsCreateRouterFalse(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	schema := cloud_network.ResourceSchema(ctx)

	api := &fakeNetworkAPI{t: t}
	srv := httptest.NewServer(api)
	defer srv.Close()

	r := configuredNetworkResource(ctx, t, srv.URL)

	values := map[string]tftypes.Value{
		"project_id": tftypes.NewValue(tftypes.Number, 1),
		"region_id":  tftypes.NewValue(tftypes.Number, 2),
		"name":       tftypes.NewValue(tftypes.String, "tf-test-network"),
		"type":       tftypes.NewValue(tftypes.String, "vxlan"),
	}
	req := resource.CreateRequest{
		Config: tfsdk.Config{Raw: networkValue(ctx, t, values), Schema: schema},
		Plan:   tfsdk.Plan{Raw: networkValue(ctx, t, values), Schema: schema},
	}
	resp := &resource.CreateResponse{State: tfsdk.State{Raw: networkNull(ctx), Schema: schema}}
	r.Create(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", resp.Diagnostics.Errors())
	}

	writes := api.recordedWrites()
	if len(writes) != 1 {
		t.Fatalf("got writes %+v, want exactly one POST", writes)
	}
	if want := "/cloud/v1/networks/1/2"; writes[0].path != want {
		t.Fatalf("POST path %s, want %s", writes[0].path, want)
	}
	want := map[string]any{"name": "tf-test-network", "type": "vxlan", "create_router": false}
	if !reflect.DeepEqual(writes[0].body, want) {
		t.Fatalf("POST body:\n got %v\nwant %v", writes[0].body, want)
	}
}

func configuredNetworkResource(ctx context.Context, t *testing.T, baseURL string) resource.Resource {
	t.Helper()

	client := gcore.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("unit-test"),
		option.WithMaxRetries(0),
	)

	r := cloud_network.NewResource()
	configurable, ok := r.(resource.ResourceWithConfigure)
	if !ok {
		t.Fatal("the cloud_network resource no longer implements Configure")
	}
	configureResp := &resource.ConfigureResponse{}
	configurable.Configure(ctx, resource.ConfigureRequest{ProviderData: &client}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	return r
}

func networkType(ctx context.Context) tftypes.Object {
	return cloud_network.ResourceSchema(ctx).Type().TerraformType(ctx).(tftypes.Object)
}

// networkValue builds a resource object with every attribute null except the
// given overrides.
func networkValue(ctx context.Context, t *testing.T, overrides map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	objType := networkType(ctx)
	values := map[string]tftypes.Value{}
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range overrides {
		if _, ok := objType.AttributeTypes[name]; !ok {
			t.Fatalf("no attribute %q in the object type", name)
		}
		values[name] = value
	}
	return tftypes.NewValue(objType, values)
}

func networkNull(ctx context.Context) tftypes.Value {
	return tftypes.NewValue(networkType(ctx), nil)
}
