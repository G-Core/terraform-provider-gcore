package cloud_instance

import (
	"testing"

	"github.com/G-Core/gcore-go/cloud"
)

func TestFindPlacementGroupMembership(t *testing.T) {
	t.Parallel()

	group := func(id string, members ...string) cloud.PlacementGroup {
		g := cloud.PlacementGroup{ServergroupID: id}
		for _, member := range members {
			g.Instances = append(g.Instances, cloud.PlacementGroupInstance{InstanceID: member})
		}
		return g
	}
	groups := []cloud.PlacementGroup{
		group("a", "other"),
		group("b"),
		group("c", "other", "vm"),
	}

	tests := []struct {
		name             string
		groups           []cloud.PlacementGroup
		target           string
		wantCurrent      string
		wantTargetExists bool
	}{
		// the instance was moved to c outside Terraform, so Update must leave
		// c rather than the group in state
		{name: "member of another group", groups: groups, target: "b", wantCurrent: "c", wantTargetExists: true},
		{name: "already in target", groups: groups, target: "c", wantCurrent: "c", wantTargetExists: true},
		{name: "target missing", groups: groups, target: "gone", wantCurrent: "c"},
		{name: "leaving all groups", groups: groups, target: "", wantCurrent: "c"},
		{name: "in no group", groups: groups[:2], target: "a", wantTargetExists: true},
		{name: "no groups", target: "a"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			current, targetExists := findPlacementGroupMembership(tt.groups, "vm", tt.target)
			if current != tt.wantCurrent || targetExists != tt.wantTargetExists {
				t.Errorf("got current=%q targetExists=%t, want current=%q targetExists=%t",
					current, targetExists, tt.wantCurrent, tt.wantTargetExists)
			}
		})
	}
}
