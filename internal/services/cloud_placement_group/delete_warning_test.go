package cloud_placement_group

import (
	"context"
	"strings"
	"testing"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestNonEmptyDeleteWarning(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	member := func(id string) CloudPlacementGroupInstancesModel {
		return CloudPlacementGroupInstancesModel{InstanceID: types.StringValue(id), InstanceName: types.StringValue("vm-" + id)}
	}
	group := func(members customfield.NestedObjectSet[CloudPlacementGroupInstancesModel]) *CloudPlacementGroupModel {
		return &CloudPlacementGroupModel{ServergroupID: types.StringValue("pg-1"), Instances: members}
	}

	tests := []struct {
		name        string
		state       *CloudPlacementGroupModel
		wantWarning bool
	}{
		{name: "no state", state: nil},
		{name: "members never read", state: group(customfield.NullObjectSet[CloudPlacementGroupInstancesModel](ctx))},
		{name: "members unknown", state: group(customfield.UnknownObjectSet[CloudPlacementGroupInstancesModel](ctx))},
		{name: "empty group", state: group(customfield.NewObjectSetMust(ctx, []CloudPlacementGroupInstancesModel{}))},
		{
			name:        "group with members",
			state:       group(customfield.NewObjectSetMust(ctx, []CloudPlacementGroupInstancesModel{member("b"), member("a")})),
			wantWarning: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			warning, ok := nonEmptyDeleteWarning(ctx, tt.state, false)
			if ok != tt.wantWarning {
				t.Fatalf("warning = %t, want %t", ok, tt.wantWarning)
			}
			if !ok {
				return
			}

			for _, want := range []string{"pg-1", "2 instance(s): a, b", "servergroup_id"} {
				if !strings.Contains(warning.Detail(), want) {
					t.Errorf("warning detail is missing %q:\n%s", want, warning.Detail())
				}
			}
		})
	}
}

func TestNonEmptyDeleteWarningOnReplace(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	state := &CloudPlacementGroupModel{
		ServergroupID: types.StringValue("pg-1"),
		Instances: customfield.NewObjectSetMust(ctx, []CloudPlacementGroupInstancesModel{
			{InstanceID: types.StringValue("a"), InstanceName: types.StringValue("vm-a")},
		}),
	}

	warning, ok := nonEmptyDeleteWarning(ctx, state, true)
	if !ok {
		t.Fatal("no warning for replacing a group with members")
	}
	if !strings.HasPrefix(warning.Summary(), "Replacing") {
		t.Errorf("summary = %q, want it to start with Replacing", warning.Summary())
	}
	if !strings.Contains(warning.Detail(), "move to the new group") {
		t.Errorf("warning detail does not explain referencing instances:\n%s", warning.Detail())
	}
}

func TestReplacesGroup(t *testing.T) {
	t.Parallel()

	base := func() *CloudPlacementGroupModel {
		return &CloudPlacementGroupModel{
			Name:      types.StringValue("pg"),
			Policy:    types.StringValue("affinity"),
			GroupID:   types.StringNull(),
			ProjectID: types.Int64Value(1),
			RegionID:  types.Int64Value(2),
		}
	}

	tests := []struct {
		name   string
		change func(*CloudPlacementGroupModel)
		want   bool
	}{
		{name: "no change", change: func(*CloudPlacementGroupModel) {}},
		{name: "name", change: func(m *CloudPlacementGroupModel) { m.Name = types.StringValue("other") }, want: true},
		{name: "unknown name", change: func(m *CloudPlacementGroupModel) { m.Name = types.StringUnknown() }, want: true},
		{name: "policy", change: func(m *CloudPlacementGroupModel) { m.Policy = types.StringValue("anti-affinity") }, want: true},
		{name: "project_id", change: func(m *CloudPlacementGroupModel) { m.ProjectID = types.Int64Value(3) }, want: true},
		{name: "region_id", change: func(m *CloudPlacementGroupModel) { m.RegionID = types.Int64Value(3) }, want: true},
		// RequiresReplaceIfConfigured ignores an unset project_id
		{name: "project_id removed", change: func(m *CloudPlacementGroupModel) { m.ProjectID = types.Int64Null() }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			plan := base()
			tt.change(plan)
			if got := replacesGroup(plan, base()); got != tt.want {
				t.Errorf("replacesGroup = %t, want %t", got, tt.want)
			}
		})
	}
}
