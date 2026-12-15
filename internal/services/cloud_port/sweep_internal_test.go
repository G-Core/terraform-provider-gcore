package cloud_port

import (
	"encoding/json"
	"testing"

	"github.com/G-Core/gcore-go/cloud"

	"github.com/G-Core/terraform-provider-gcore/internal/sweep"
)

func sweepPort(t *testing.T, change func(map[string]any)) cloud.Port {
	t.Helper()
	raw := apiPort()
	change(raw)
	data, _ := json.Marshal(raw)
	var port cloud.Port
	if err := json.Unmarshal(data, &port); err != nil {
		t.Fatal(err)
	}
	return port
}

func TestSweepSelectsOnlyStandaloneTestPorts(t *testing.T) {
	t.Setenv(sweep.EnvSweepRunID, "run-1")
	token := sweep.Token("run-1")

	cases := map[string]struct {
		change func(map[string]any)
		want   bool
	}{
		"standalone test port": {
			change: func(p map[string]any) { p["tags"] = map[string]any{sweep.TagKey: token} },
			want:   true,
		},
		"untagged port": {
			change: func(p map[string]any) {},
		},
		"port of another run": {
			change: func(p map[string]any) { p["tags"] = map[string]any{sweep.TagKey: sweep.Token("run-2")} },
		},
		"attached test port": {
			change: func(p map[string]any) {
				p["tags"] = map[string]any{sweep.TagKey: token}
				p["attached_to"] = map[string]any{"resource_id": testPortID, "resource_type": "instance", "trunk": nil}
			},
		},
		"platform-managed port": {
			change: func(p map[string]any) {
				p["tags"] = map[string]any{sweep.TagKey: token}
				p["managed_by"] = map[string]any{"type": "router", "resource_id": nil, "resource_name": nil}
			},
		},
	}
	for name, tc := range cases {
		port := sweepPort(t, tc.change)
		got := sweep.ShouldSweepToken("gcore_cloud_port", port.ID, port.Tags[sweep.TagKey]) && sweepSkipReason(port) == ""
		if got != tc.want {
			t.Errorf("%s: swept = %v, want %v", name, got, tc.want)
		}
	}
}
