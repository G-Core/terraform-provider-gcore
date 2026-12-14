package cloud_baremetal_server

import (
	"slices"
	"testing"

	"github.com/G-Core/gcore-go/packages/param"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func iface(portID string, group types.Int64) *CloudBaremetalServerInterfacesModel {
	return &CloudBaremetalServerInterfacesModel{PortID: types.StringValue(portID), PortGroup: group}
}

func TestKeepPortGroups(t *testing.T) {
	t.Parallel()

	state := []*CloudBaremetalServerInterfacesModel{
		iface("a", types.Int64Value(0)),
		iface("b", types.Int64Value(1)),
		iface("dpu", types.Int64Null()),
	}
	plan := []*CloudBaremetalServerInterfacesModel{
		iface("a", types.Int64Unknown()),
		iface("dpu", types.Int64Unknown()),
		iface("b", types.Int64Value(1)),
		iface("new", types.Int64Unknown()),
		{PortID: types.StringUnknown(), PortGroup: types.Int64Unknown()},
	}

	if !keepPortGroups(plan, state) {
		t.Fatal("expected a changed plan")
	}
	want := []types.Int64{types.Int64Value(0), types.Int64Null(), types.Int64Value(1), types.Int64Unknown(), types.Int64Unknown()}
	for i, group := range want {
		if !plan[i].PortGroup.Equal(group) {
			t.Errorf("interface %d: got port group %s, want %s", i, plan[i].PortGroup, group)
		}
	}

	if keepPortGroups(plan, state) {
		t.Error("a second run must not change the plan")
	}
}

func TestMovedPortGroups(t *testing.T) {
	t.Parallel()

	state := []*CloudBaremetalServerInterfacesModel{
		iface("a", types.Int64Value(0)),
		iface("b", types.Int64Value(0)),
		iface("dpu", types.Int64Null()),
	}
	plan := []*CloudBaremetalServerInterfacesModel{
		iface("a", types.Int64Value(0)),
		iface("b", types.Int64Value(1)),
		iface("dpu", types.Int64Value(0)),
		iface("new", types.Int64Value(1)),
		iface("c", types.Int64Unknown()),
	}

	moved := movedPortGroups(plan, state)
	if len(moved) != 1 || moved[0] != "b" {
		t.Errorf("got moved ports %v, want [b]", moved)
	}
}

func TestRebuildReasons(t *testing.T) {
	t.Parallel()
	state := CloudBaremetalServerModel{
		ImageID:           types.StringValue("image-1"),
		SSHKeyID:          types.StringNull(),
		UserData:          types.StringValue("#cloud-config"),
		PasswordWoVersion: types.Int64Null(),
		Name:              types.StringValue("old"),
	}

	same := state
	same.Name = types.StringValue("new")
	if got := rebuildReasons(same, state); len(got) != 0 {
		t.Errorf("reasons for a rename = %q, want none", got)
	}

	changed := state
	changed.ImageID = types.StringValue("image-2")
	changed.SSHKeyID = types.StringValue("key-1")
	changed.UserData = types.StringUnknown()
	changed.PasswordWoVersion = types.Int64Value(1)
	want := []string{"image_id", "ssh_key_id", "user_data", "password_wo_version"}
	if got := rebuildReasons(changed, state); !slices.Equal(got, want) {
		t.Errorf("reasons = %q, want %q", got, want)
	}
}

func TestRebuildParams(t *testing.T) {
	t.Parallel()
	plan := CloudBaremetalServerModel{
		ImageID:  types.StringValue("image-2"),
		SSHKeyID: types.StringNull(),
		UserData: types.StringValue("#cloud-config"),
	}
	body, err := rebuildParams(plan, types.StringNull(), param.NewOpt(int64(1))).MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(body), `{"image_id":"image-2","user_data":"#cloud-config"}`; got != want {
		t.Errorf("body = %s, want %s", got, want)
	}

	body, err = rebuildParams(CloudBaremetalServerModel{ImageID: types.StringValue("image-2"), SSHKeyID: types.StringValue("key-1")}, types.StringValue("secret"), param.Opt[int64]{}).MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(body), `{"image_id":"image-2","password":"secret","ssh_key_id":"key-1"}`; got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
}
