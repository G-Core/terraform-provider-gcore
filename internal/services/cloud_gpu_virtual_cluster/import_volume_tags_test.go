package cloud_gpu_virtual_cluster

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/option"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// TestImportStateBackfillsVolumeTags: volumes[].tags is no_refresh, so import
// must read it from the raw GET or the next plan replaces the cluster. User
// tags are kept, read_only ones dropped, and a volume with no user tags gets
// null (what a config without tags produces), not an empty map.
func TestImportStateBackfillsVolumeTags(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "c1", "name": "c", "flavor": "f", "servers_count": 1,
			"servers_settings": {
				"username": "ubuntu",
				"interfaces": [{"type": "external", "ip_family": "ipv4"}],
				"volumes": [
					{"boot_index": 0, "name": "boot", "size": 10, "type": "ssd_hiiops", "image_id": "img",
					 "tags": [{"key": "env", "value": "prod", "read_only": false},
					          {"key": "sys", "value": "x", "read_only": true}]},
					{"boot_index": 1, "name": "data", "size": 20, "type": "ssd_hiiops",
					 "tags": [{"key": "sys", "value": "x", "read_only": true}]},
					{"boot_index": 2, "name": "scratch", "size": 30, "type": "ssd_hiiops"}
				]
			}
		}`))
	}))
	t.Cleanup(server.Close)
	client := gcore.NewClient(option.WithBaseURL(server.URL), option.WithAPIKey("test"))

	sch := ResourceSchema(ctx)
	objType := sch.Type().TerraformType(ctx).(tftypes.Object)
	resp := &resource.ImportStateResponse{State: tfsdk.State{Raw: tftypes.NewValue(objType, nil), Schema: sch}}
	(&CloudGPUVirtualClusterResource{client: &client}).ImportState(ctx, resource.ImportStateRequest{ID: "1/2/c1"}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ImportState: %v", resp.Diagnostics)
	}

	want := []map[string]string{{"env": "prod"}, nil, nil}
	for i, w := range want {
		var got types.Map
		resp.Diagnostics.Append(resp.State.GetAttribute(ctx, path.Root("servers_settings").AtName("volumes").AtListIndex(i).AtName("tags"), &got)...)
		if resp.Diagnostics.HasError() {
			t.Fatalf("reading volume %d tags: %v", i, resp.Diagnostics)
		}
		if w == nil {
			if !got.IsNull() {
				t.Errorf("volume %d: want null tags, got %v", i, got)
			}
			continue
		}
		var m map[string]string
		resp.Diagnostics.Append(got.ElementsAs(ctx, &m, false)...)
		if len(m) != len(w) || m["env"] != w["env"] {
			t.Errorf("volume %d: want %v, got %v", i, w, m)
		}
	}
}

// TestUpdateRemovedVolumeTagMatchesPlan: removing an imported volume tag (or
// all of them) plans no replacement and no API call; the state Update writes
// must be the planned tags, or Terraform reports an inconsistent result.
func TestUpdateRemovedVolumeTagMatchesPlan(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "c1", "name": "c", "flavor": "f", "servers_count": 1,
			"servers_settings": {
				"interfaces": [{"type": "external", "ip_family": "ipv4"}],
				"volumes": [
					{"boot_index": 0, "name": "boot", "size": 10, "type": "ssd_hiiops", "image_id": "img",
					 "tags": [{"key": "env", "value": "prod", "read_only": false},
					          {"key": "team", "value": "ml", "read_only": false}]},
					{"boot_index": 1, "name": "data", "size": 20, "type": "ssd_hiiops",
					 "tags": [{"key": "env", "value": "prod", "read_only": false}]}
				]
			}
		}`))
	}))
	t.Cleanup(server.Close)
	client := gcore.NewClient(option.WithBaseURL(server.URL), option.WithAPIKey("test"))
	res := &CloudGPUVirtualClusterResource{client: &client}

	sch := ResourceSchema(ctx)
	objType := sch.Type().TerraformType(ctx).(tftypes.Object)
	imported := &resource.ImportStateResponse{State: tfsdk.State{Raw: tftypes.NewValue(objType, nil), Schema: sch}}
	res.ImportState(ctx, resource.ImportStateRequest{ID: "1/2/c1"}, imported)
	if imported.Diagnostics.HasError() {
		t.Fatalf("ImportState: %v", imported.Diagnostics)
	}
	calls = 0

	volTags := func(i int) path.Path {
		return path.Root("servers_settings").AtName("volumes").AtListIndex(i).AtName("tags")
	}
	plan := tfsdk.Plan{Schema: sch, Raw: imported.State.Raw.Copy()}
	var diags diag.Diagnostics
	diags.Append(plan.SetAttribute(ctx, volTags(0), map[string]string{"env": "prod"})...)
	diags.Append(plan.SetAttribute(ctx, volTags(1), types.MapNull(types.StringType))...)
	if diags.HasError() {
		t.Fatalf("building plan: %v", diags)
	}

	resp := &resource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: imported.State.Raw.Copy()}}
	res.Update(ctx, resource.UpdateRequest{Plan: plan, State: imported.State, Config: tfsdk.Config{Schema: sch, Raw: plan.Raw}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update: %v", resp.Diagnostics)
	}
	if calls != 0 {
		t.Errorf("Update made %d API calls, want 0", calls)
	}
	if !resp.State.Raw.Equal(plan.Raw) {
		t.Errorf("Update state differs from the plan:\nstate: %v\nplan:  %v", resp.State.Raw, plan.Raw)
	}
}
