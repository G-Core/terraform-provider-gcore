package cloud_instance

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/option"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// fakeVolumeUpdateAPI accepts volume attach and detach calls and finishes their
// tasks. Every other call fails with 500, so the Update step after the volume
// changes (the re-read of the instance) fails.
type fakeVolumeUpdateAPI struct {
	mu    sync.Mutex
	calls []string
}

func (f *fakeVolumeUpdateAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	action := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
	switch {
	case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/cloud/v1/tasks/"):
		_, _ = w.Write([]byte(`{"id":"task","state":"FINISHED"}`))
	case r.Method == http.MethodPost && (action == "attach" || action == "detach"):
		parts := strings.Split(r.URL.Path, "/")
		f.calls = append(f.calls, action+" "+parts[len(parts)-2])
		_, _ = w.Write([]byte(`{"tasks":["task"]}`))
	default:
		f.calls = append(f.calls, r.Method+" "+r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"message":"later step fails"}`))
	}
}

func (f *fakeVolumeUpdateAPI) volumeCalls() []string {
	f.mu.Lock()
	defer f.mu.Unlock()

	var out []string
	for _, call := range f.calls {
		if strings.HasPrefix(call, "attach ") || strings.HasPrefix(call, "detach ") {
			out = append(out, call)
		}
	}
	return out
}

// instanceRaw builds an instance object with every attribute null apart from
// the identity, name, flavor and the given volume IDs (the first one boots).
func instanceRaw(t *testing.T, volumeIDs ...string) tftypes.Value {
	t.Helper()

	objType := ResourceSchema(context.Background()).Type().TerraformType(context.Background()).(tftypes.Object)
	volumeType := objType.AttributeTypes["volumes"].(tftypes.List).ElementType.(tftypes.Object)

	volumes := make([]tftypes.Value, len(volumeIDs))
	for i, id := range volumeIDs {
		volumes[i] = tftypes.NewValue(volumeType, map[string]tftypes.Value{
			"volume_id":      tftypes.NewValue(tftypes.String, id),
			"boot_index":     tftypes.NewValue(tftypes.Number, i),
			"attachment_tag": tftypes.NewValue(tftypes.String, nil),
		})
	}

	attrs := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, typ := range objType.AttributeTypes {
		attrs[name] = tftypes.NewValue(typ, nil)
	}
	attrs["id"] = tftypes.NewValue(tftypes.String, "instance")
	attrs["project_id"] = tftypes.NewValue(tftypes.Number, 1)
	attrs["region_id"] = tftypes.NewValue(tftypes.Number, 1)
	attrs["name"] = tftypes.NewValue(tftypes.String, "vm")
	attrs["flavor"] = tftypes.NewValue(tftypes.String, "g1-standard-1-2")
	attrs["volumes"] = tftypes.NewValue(objType.AttributeTypes["volumes"], volumes)

	return tftypes.NewValue(objType, attrs)
}

// runFailingUpdate runs Update from prior to planned, the way the framework
// does: the response state starts as the prior state. It returns the state
// Terraform would persist.
func runFailingUpdate(t *testing.T, r *CloudInstanceResource, prior, planned tftypes.Value) *CloudInstanceModel {
	t.Helper()

	ctx := context.Background()
	schema := ResourceSchema(ctx)
	req := resource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: schema, Raw: planned},
		State: tfsdk.State{Schema: schema, Raw: prior},
	}
	resp := &resource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: prior.Copy()}}

	r.Update(ctx, req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("Update succeeded, want the failing re-read to fail it")
	}
	if !strings.Contains(resp.Diagnostics.Errors()[0].Summary(), "failed to read instance after update") {
		t.Fatalf("Update failed with %v, want the re-read failure", resp.Diagnostics)
	}

	var saved *CloudInstanceModel
	if diags := resp.State.Get(ctx, &saved); diags.HasError() {
		t.Fatalf("reading saved state: %v", diags)
	}
	return saved
}

func newVolumeUpdateTestResource(t *testing.T, api *fakeVolumeUpdateAPI) *CloudInstanceResource {
	t.Helper()

	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)

	client := gcore.NewClient(
		option.WithBaseURL(srv.URL+"/"),
		option.WithAPIKey("test"),
		option.WithMaxRetries(0),
	)
	return &CloudInstanceResource{client: &client}
}

func savedVolumeIDs(m *CloudInstanceModel) []string {
	var ids []string
	if m.Volumes != nil {
		for _, v := range *m.Volumes {
			ids = append(ids, v.VolumeID.ValueString())
		}
	}
	return ids
}

func TestUpdateSavesFinishedVolumeChangesWhenALaterStepFails(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		prior     []string
		planned   []string
		wantSaved []string
		wantCalls []string
	}{
		{"attach", []string{"boot"}, []string{"boot", "data"}, []string{"boot", "data"}, []string{"attach data"}},
		{"detach", []string{"boot", "data"}, []string{"boot"}, []string{"boot"}, []string{"detach data"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			api := &fakeVolumeUpdateAPI{}
			r := newVolumeUpdateTestResource(t, api)
			planned := instanceRaw(t, tc.planned...)

			saved := runFailingUpdate(t, r, instanceRaw(t, tc.prior...), planned)

			if got := savedVolumeIDs(saved); strings.Join(got, ",") != strings.Join(tc.wantSaved, ",") {
				t.Errorf("saved volumes = %v, want %v", got, tc.wantSaved)
			}
			if saved.Name.ValueString() != "vm" || saved.Flavor.ValueString() != "g1-standard-1-2" {
				t.Errorf("saved name/flavor = %q/%q, want the prior values", saved.Name.ValueString(), saved.Flavor.ValueString())
			}
			if got := api.volumeCalls(); strings.Join(got, ",") != strings.Join(tc.wantCalls, ",") {
				t.Fatalf("volume calls = %v, want %v", got, tc.wantCalls)
			}

			// Retry from the saved state: the finished call must not be repeated.
			ctx := context.Background()
			retryPrior := tfsdk.State{Schema: ResourceSchema(ctx)}
			if diags := retryPrior.Set(ctx, saved); diags.HasError() {
				t.Fatalf("building retry state: %v", diags)
			}
			runFailingUpdate(t, r, retryPrior.Raw, planned)

			if got := api.volumeCalls(); strings.Join(got, ",") != strings.Join(tc.wantCalls, ",") {
				t.Errorf("volume calls after retry = %v, want only %v", got, tc.wantCalls)
			}
		})
	}
}
