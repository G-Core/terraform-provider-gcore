package cloud_baremetal_server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/option"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// These tests pin the provider behaviour that the SDK move to the global view API must not change:
// a name change is one synchronous PATCH of the regional route, and a rebuild writes the legacy server
// JSON of the regional list to state.

const testServerID = "6c6aa80f-4234-4678-9abc-def012345678"

// legacyServer is a server in the legacy regional shape
var legacyServer = map[string]any{
	"id":        testServerID,
	"name":      "new-name",
	"region":    "Luxembourg",
	"status":    "ACTIVE",
	"vm_state":  "active",
	"addresses": map[string]any{"public": []map[string]any{{"addr": "203.0.113.5", "type": "fixed"}}},
	"flavor":    map[string]any{"flavor_id": "bm2-hf-small", "flavor_name": "bm2-hf-small"},
}

type requestRecord struct {
	mu       sync.Mutex
	requests []string
	bodies   map[string]string
}

func (r *requestRecord) add(req *http.Request) {
	body, _ := io.ReadAll(req.Body)
	r.mu.Lock()
	defer r.mu.Unlock()
	key := req.Method + " " + req.URL.Path
	if req.URL.RawQuery != "" {
		key += "?" + req.URL.RawQuery
	}
	r.requests = append(r.requests, key)
	if r.bodies == nil {
		r.bodies = map[string]string{}
	}
	r.bodies[req.Method+" "+req.URL.Path] = string(body)
}

func newLegacyAPI(t *testing.T, record *requestRecord) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		record.add(req)
		w.Header().Set("Content-Type", "application/json")
		var body any
		switch {
		case req.Method == http.MethodPatch && req.URL.Path == "/cloud/v1/bminstances/1/2/"+testServerID:
			body = legacyServer
		case req.Method == http.MethodPost && req.URL.Path == "/cloud/v1/bminstances/1/2/"+testServerID+"/rebuild":
			body = map[string]any{"tasks": []string{"task-1"}}
		case req.Method == http.MethodGet && req.URL.Path == "/cloud/v1/tasks/task-1":
			body = map[string]any{"id": "task-1", "state": "FINISHED", "task_type": "rebuild_bm", "created_on": "2026-11-19T10:00:00"}
		case req.Method == http.MethodGet && req.URL.Path == "/cloud/v1/bminstances/1/2":
			body = map[string]any{"count": 1, "results": []any{legacyServer}}
		default:
			w.WriteHeader(http.StatusNotFound)
			body = map[string]any{"message": "unexpected request " + req.Method + " " + req.URL.Path}
		}
		_ = json.NewEncoder(w).Encode(body)
	}))
}

// resourceValue returns a resource object with null attributes, except the given ones
func resourceValue(ctx context.Context, values map[string]tftypes.Value) tftypes.Value {
	objType := ResourceSchema(ctx).Type().TerraformType(ctx).(tftypes.Object)
	attrs := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		attrs[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range values {
		attrs[name] = value
	}
	return tftypes.NewValue(objType, attrs)
}

func baseValues(name, imageID string) map[string]tftypes.Value {
	return map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, testServerID),
		"project_id": tftypes.NewValue(tftypes.Number, 1),
		"region_id":  tftypes.NewValue(tftypes.Number, 2),
		"flavor":     tftypes.NewValue(tftypes.String, "bm2-hf-small"),
		"name":       tftypes.NewValue(tftypes.String, name),
		"image_id":   tftypes.NewValue(tftypes.String, imageID),
	}
}

func runUpdate(t *testing.T, plan, state map[string]tftypes.Value) (*requestRecord, *resource.UpdateResponse) {
	t.Helper()
	ctx := context.Background()
	record := &requestRecord{}
	server := newLegacyAPI(t, record)
	t.Cleanup(server.Close)

	client := gcore.NewClient(option.WithBaseURL(server.URL), option.WithAPIKey("test"))
	r := &CloudBaremetalServerResource{client: &client}

	sch := ResourceSchema(ctx)
	req := resource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: sch, Raw: resourceValue(ctx, plan)},
		State:  tfsdk.State{Schema: sch, Raw: resourceValue(ctx, state)},
		Config: tfsdk.Config{Schema: sch, Raw: resourceValue(ctx, plan)},
	}
	resp := &resource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: resourceValue(ctx, state)}}
	r.Update(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update returned errors: %v", resp.Diagnostics)
	}
	return record, resp
}

func stateString(t *testing.T, resp *resource.UpdateResponse, attribute string) string {
	t.Helper()
	var value types.String
	if diags := resp.State.GetAttribute(context.Background(), path.Root(attribute), &value); diags.HasError() {
		t.Fatalf("reading %s from state: %v", attribute, diags)
	}
	return value.ValueString()
}

func TestUpdateRenamesWithOneRegionalPatch(t *testing.T) {
	t.Parallel()

	record, resp := runUpdate(t, baseValues("new-name", "img-1"), baseValues("old-name", "img-1"))

	want := []string{"PATCH /cloud/v1/bminstances/1/2/" + testServerID}
	if !slices.Equal(record.requests, want) {
		t.Errorf("requests = %q, want %q (one synchronous regional PATCH and no task poll)", record.requests, want)
	}
	if body := record.bodies[want[0]]; !strings.Contains(body, `"name":"new-name"`) {
		t.Errorf("PATCH body = %s, want the new name", body)
	}
	if got := stateString(t, resp, "name"); got != "new-name" {
		t.Errorf("state name = %q, want the name of the PATCH response", got)
	}
	if got := stateString(t, resp, "vm_state"); got != "active" {
		t.Errorf("state vm_state = %q, want the legacy field of the PATCH response", got)
	}
}

func TestUpdateRebuildWritesTheLegacyServerToState(t *testing.T) {
	t.Parallel()

	record, resp := runUpdate(t, baseValues("new-name", "img-2"), baseValues("new-name", "img-1"))

	want := []string{
		"POST /cloud/v1/bminstances/1/2/" + testServerID + "/rebuild",
		"GET /cloud/v1/tasks/task-1",
		"GET /cloud/v1/bminstances/1/2?uuid=" + testServerID,
	}
	if !slices.Equal(record.requests, want) {
		t.Errorf("requests = %q, want %q (regional rebuild, task poll, regional list)", record.requests, want)
	}
	if body := record.bodies[strings.SplitN(want[0], "?", 2)[0]]; !strings.Contains(body, `"image_id":"img-2"`) {
		t.Errorf("rebuild body = %s, want the new image", body)
	}
	for attribute, value := range map[string]string{"vm_state": "active", "status": "ACTIVE", "region": "Luxembourg"} {
		if got := stateString(t, resp, attribute); got != value {
			t.Errorf("state %s = %q, want %q from the legacy server JSON", attribute, got, value)
		}
	}
}
