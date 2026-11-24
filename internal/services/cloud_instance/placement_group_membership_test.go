package cloud_instance

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/option"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestPlacementGroupMembership(t *testing.T) {
	const instancePath = "/cloud/v1/projects/7/instances/vm"
	const groupPath = "/cloud/v1/projects/7/placement_groups/target"
	for _, tc := range []struct {
		name         string
		current      any
		target       string
		groupRegion  int
		missingGroup bool
		missingVM    bool
		wantCurrent  string
		wantExists   bool
	}{
		{name: "current membership from API", current: "actual", target: "target", groupRegion: 3, wantCurrent: "actual", wantExists: true},
		{name: "wrong region", current: "actual", target: "target", groupRegion: 4, wantCurrent: "actual"},
		{name: "missing target", current: "actual", target: "target", missingGroup: true, wantCurrent: "actual"},
		{name: "no current group", target: "target", groupRegion: 3, wantExists: true},
		{name: "remove without reading a target", current: "actual", wantCurrent: "actual"},
		{name: "missing instance", target: "target", missingVM: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var paths []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				paths = append(paths, r.URL.Path)
				mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				if r.Method != http.MethodGet || r.URL.RawQuery != "" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				switch r.URL.Path {
				case instancePath:
					if tc.missingVM {
						w.WriteHeader(http.StatusNotFound)
						return
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"id": "vm", "region_id": 3, "placement_group_id": tc.current})
				case groupPath:
					if tc.missingGroup {
						w.WriteHeader(http.StatusNotFound)
						return
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"id": "target", "region_id": tc.groupRegion})
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			client := gcore.NewClient(option.WithBaseURL(server.URL), option.WithAPIKey("test"), option.WithCloudProjectID(1), option.WithCloudRegionID(99))
			data := &CloudInstanceModel{ProjectID: types.Int64Value(7), ServergroupID: types.StringValue("stale")}
			current, exists, err := placementGroupMembership(context.Background(), &client, "vm", tc.target, data)
			if tc.missingVM {
				if err == nil || !strings.Contains(err.Error(), "basic VMs do not support placement groups") {
					t.Errorf("expected a clear error for an instance not found by the global API, got %v", err)
				}
			} else if err != nil || current != tc.wantCurrent || exists != tc.wantExists {
				t.Errorf("got (%q, %t, %v), want (%q, %t, nil)", current, exists, err, tc.wantCurrent, tc.wantExists)
			}
			want := []string{instancePath}
			if tc.target != "" && !tc.missingVM {
				want = append(want, groupPath)
			}
			mu.Lock()
			defer mu.Unlock()
			if !slices.Equal(paths, want) {
				t.Errorf("paths = %v, want %v", paths, want)
			}
		})
	}
}
