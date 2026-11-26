package cloud_instance

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/option"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// fakeInterfaceAPI serves the instance interface endpoints that
// applyInterfaceChanges calls. Attaching a port or subnet listed in failPorts
// returns 400, the way the API answers for a port that is already in use.
//
// ports is the instance's port list. An attach adds to it, a subnet attach
// with a new port named "port-<subnet>", and a detach removes from it.
type fakeInterfaceAPI struct {
	mu        sync.Mutex
	failPorts map[string]bool
	ports     []string
	calls     []string
	bodies    []map[string]any
}

func (f *fakeInterfaceAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/interfaces"):
		results := make([]map[string]any, len(f.ports))
		for i, port := range f.ports {
			results[i] = map[string]any{
				"port_id":        port,
				"ip_assignments": []map[string]any{{"ip_address": "10.0.9." + port, "subnet_id": "subnet"}},
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"count": len(results), "results": results})
	case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/cloud/v1/tasks/"):
		_, _ = w.Write([]byte(`{"id":"task","state":"FINISHED"}`))
	case r.Method == http.MethodPost:
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.bodies = append(f.bodies, body)
		action := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
		portID, _ := body["port_id"].(string)
		subnetID, _ := body["subnet_id"].(string)
		target := portID
		if target == "" {
			target = subnetID
		}
		f.calls = append(f.calls, action+" "+target)

		if action == "attach_interface" && f.failPorts[target] {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"message":"port is already in use"}`))
			return
		}

		switch {
		case action == "attach_interface" && portID != "":
			f.ports = append(f.ports, portID)
		case action == "attach_interface" && subnetID != "":
			f.ports = append(f.ports, "port-"+subnetID)
		case action == "detach_interface":
			f.ports = slices.DeleteFunc(f.ports, func(port string) bool { return port == portID })
		}
		_, _ = w.Write([]byte(`{"tasks":["task"]}`))
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func newRollbackTestResource(t *testing.T, api *fakeInterfaceAPI) *CloudInstanceResource {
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

func instanceWithInterfaces(ifaces ...*CloudInstanceInterfacesModel) *CloudInstanceModel {
	return &CloudInstanceModel{
		ID:         types.StringValue("instance"),
		ProjectID:  types.Int64Value(1),
		RegionID:   types.Int64Value(2),
		Interfaces: &ifaces,
	}
}

func reservedModel(portID, ip string) *CloudInstanceInterfacesModel {
	return &CloudInstanceInterfacesModel{
		Type:      types.StringValue("reserved_fixed_ip"),
		PortID:    types.StringValue(portID),
		IPAddress: optionalString(ip),
	}
}

func TestApplyInterfaceChangesRollsBackDetachWhenAttachFails(t *testing.T) {
	t.Parallel()

	api := &fakeInterfaceAPI{failPorts: map[string]bool{"port-b": true}}
	r := newRollbackTestResource(t, api)

	state := instanceWithInterfaces(reservedModel("port-a", "10.0.0.5"))
	plan := instanceWithInterfaces(&CloudInstanceInterfacesModel{
		Type:      types.StringValue("reserved_fixed_ip"),
		PortID:    types.StringValue("port-b"),
		IPAddress: types.StringUnknown(),
	})

	diags := r.applyInterfaceChanges(context.Background(), "instance", plan, state)

	wantCalls := []string{
		"detach_interface port-a",
		"attach_interface port-b",
		"attach_interface port-a",
	}
	if !reflect.DeepEqual(api.calls, wantCalls) {
		t.Fatalf("calls = %q, want %q", api.calls, wantCalls)
	}
	if !diags.HasError() {
		t.Fatal("expected an error")
	}

	detail := diags.Errors()[0].Detail()
	for _, want := range []string{"port is already in use", "attached again: index 0 (reserved_fixed_ip, port port-a, IP 10.0.0.5)."} {
		if !strings.Contains(detail, want) {
			t.Errorf("detail does not contain %q:\n%s", want, detail)
		}
	}
	if strings.Contains(detail, "new port") || strings.Contains(detail, "no network access") {
		t.Errorf("detail reports a lost or replaced port after a clean rollback:\n%s", detail)
	}
}

func TestApplyInterfaceChangesReportsFailedRollback(t *testing.T) {
	t.Parallel()

	api := &fakeInterfaceAPI{failPorts: map[string]bool{"port-a": true, "port-b": true}}
	r := newRollbackTestResource(t, api)

	state := instanceWithInterfaces(reservedModel("port-a", "10.0.0.5"))
	plan := instanceWithInterfaces(reservedModel("port-b", "10.0.0.6"))

	diags := r.applyInterfaceChanges(context.Background(), "instance", plan, state)
	if !diags.HasError() {
		t.Fatal("expected an error")
	}

	detail := diags.Errors()[0].Detail()
	for _, want := range []string{"could not be attached again", "port port-a", "no network access"} {
		if !strings.Contains(detail, want) {
			t.Errorf("detail does not contain %q:\n%s", want, detail)
		}
	}
}

func TestApplyInterfaceChangesRollbackWarnsAboutNewPort(t *testing.T) {
	t.Parallel()

	api := &fakeInterfaceAPI{failPorts: map[string]bool{"port-b": true}}
	r := newRollbackTestResource(t, api)

	state := instanceWithInterfaces(&CloudInstanceInterfacesModel{
		Type:      types.StringValue("subnet"),
		SubnetID:  types.StringValue("subnet-a"),
		PortID:    types.StringValue("port-a"),
		IPAddress: types.StringValue("10.0.0.5"),
	})
	plan := instanceWithInterfaces(reservedModel("port-b", "10.0.0.6"))

	diags := r.applyInterfaceChanges(context.Background(), "instance", plan, state)

	wantCalls := []string{
		"detach_interface port-a",
		"attach_interface port-b",
		"attach_interface subnet-a",
	}
	if !reflect.DeepEqual(api.calls, wantCalls) {
		t.Fatalf("calls = %q, want %q", api.calls, wantCalls)
	}

	detail := diags.Errors()[0].Detail()
	if !strings.Contains(detail, "gets a new port") {
		t.Errorf("detail does not warn about the new port:\n%s", detail)
	}
}

func TestApplyInterfaceChangesValidatesBeforeDetaching(t *testing.T) {
	t.Parallel()

	api := &fakeInterfaceAPI{}
	r := newRollbackTestResource(t, api)

	state := instanceWithInterfaces(reservedModel("port-a", "10.0.0.5"))
	plan := instanceWithInterfaces(&CloudInstanceInterfacesModel{
		Type:     types.StringValue("subnet"),
		SubnetID: types.StringNull(),
	})

	diags := r.applyInterfaceChanges(context.Background(), "instance", plan, state)
	if !diags.HasError() || diags.Errors()[0].Summary() != "missing subnet_id" {
		t.Fatalf("diags = %v, want missing subnet_id", diags)
	}
	if len(api.calls) != 0 {
		t.Fatalf("calls = %q, want none before the plan is valid", api.calls)
	}
}

func subnetModel(subnetID, portID, ip string) *CloudInstanceInterfacesModel {
	return &CloudInstanceInterfacesModel{
		Type:      types.StringValue("subnet"),
		SubnetID:  types.StringValue(subnetID),
		PortID:    optionalString(portID),
		IPAddress: optionalString(ip),
	}
}

// Terraform keeps the prior state when Update fails, and Read refreshes only
// the interfaces in it. A port attached before the failure has to go, or the
// next apply attaches it a second time.
func TestApplyInterfaceChangesRollbackDetachesNewPorts(t *testing.T) {
	t.Parallel()

	api := &fakeInterfaceAPI{
		failPorts: map[string]bool{"subnet-c": true},
		ports:     []string{"port-a"},
	}
	r := newRollbackTestResource(t, api)

	state := instanceWithInterfaces(subnetModel("subnet-a", "port-a", "10.0.0.5"))
	plan := instanceWithInterfaces(subnetModel("subnet-b", "", ""), subnetModel("subnet-c", "", ""))

	diags := r.applyInterfaceChanges(context.Background(), "instance", plan, state)

	// The new port goes before the old interface comes back, so a
	// replacement on the same network cannot block the re-attach.
	wantCalls := []string{
		"detach_interface port-a",
		"attach_interface subnet-b",
		"attach_interface subnet-c",
		"detach_interface port-subnet-b",
		"attach_interface subnet-a",
	}
	if !reflect.DeepEqual(api.calls, wantCalls) {
		t.Fatalf("calls = %q, want %q", api.calls, wantCalls)
	}
	if !diags.HasError() {
		t.Fatal("expected an error")
	}

	detail := diags.Errors()[0].Detail()
	for _, want := range []string{
		"were detached again: port port-subnet-b, IP 10.0.9.port-subnet-b.",
		"attached again: index 0 (subnet, port port-a, IP 10.0.0.5).",
	} {
		if !strings.Contains(detail, want) {
			t.Errorf("detail does not contain %q:\n%s", want, detail)
		}
	}
}

func TestApplyInterfaceChangesRollbackWithoutDetach(t *testing.T) {
	t.Parallel()

	api := &fakeInterfaceAPI{
		failPorts: map[string]bool{"subnet-c": true},
		ports:     []string{"port-a"},
	}
	r := newRollbackTestResource(t, api)

	state := instanceWithInterfaces(subnetModel("subnet-a", "port-a", "10.0.0.5"))
	plan := instanceWithInterfaces(
		subnetModel("subnet-a", "port-a", "10.0.0.5"),
		subnetModel("subnet-b", "", ""),
		subnetModel("subnet-c", "", ""),
	)

	diags := r.applyInterfaceChanges(context.Background(), "instance", plan, state)

	wantCalls := []string{
		"attach_interface subnet-b",
		"attach_interface subnet-c",
		"detach_interface port-subnet-b",
	}
	if !reflect.DeepEqual(api.calls, wantCalls) {
		t.Fatalf("calls = %q, want %q", api.calls, wantCalls)
	}
	if !reflect.DeepEqual(api.ports, []string{"port-a"}) {
		t.Errorf("ports = %q, want only the original port", api.ports)
	}

	detail := diags.Errors()[0].Detail()
	if strings.Contains(detail, "had detached interfaces") {
		t.Errorf("detail reports a detach that did not happen:\n%s", detail)
	}
}

func TestApplyInterfaceChangesAttachSendsNameAndSecurityGroups(t *testing.T) {
	t.Parallel()

	sgs := func(ids ...string) *[]*CloudInstanceInterfacesSecurityGroupsModel {
		groups := make([]*CloudInstanceInterfacesSecurityGroupsModel, len(ids))
		for i, id := range ids {
			groups[i] = &CloudInstanceInterfacesSecurityGroupsModel{ID: types.StringValue(id)}
		}
		return &groups
	}

	tests := []struct {
		name     string
		iface    *CloudInstanceInterfacesModel
		topLevel *[]*CloudInstanceSecurityGroupsModel
		wantSGs  []any
		wantName any
	}{
		{
			name: "interface groups and name",
			iface: &CloudInstanceInterfacesModel{
				Type:           types.StringValue("reserved_fixed_ip"),
				PortID:         types.StringValue("port-b"),
				InterfaceName:  types.StringValue("eth1"),
				SecurityGroups: sgs("sg-1", "sg-2"),
			},
			wantSGs:  []any{map[string]any{"id": "sg-1"}, map[string]any{"id": "sg-2"}},
			wantName: "eth1",
		},
		{
			name:     "top-level groups when the interface has none",
			iface:    subnetModel("subnet-b", "", ""),
			topLevel: &[]*CloudInstanceSecurityGroupsModel{{ID: types.StringValue("sg-top")}},
			wantSGs:  []any{map[string]any{"id": "sg-top"}},
		},
		{
			name:  "no groups anywhere",
			iface: subnetModel("subnet-b", "", ""),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			api := &fakeInterfaceAPI{}
			r := newRollbackTestResource(t, api)

			state := instanceWithInterfaces()
			plan := instanceWithInterfaces(tt.iface)
			plan.SecurityGroups = tt.topLevel

			if diags := r.applyInterfaceChanges(context.Background(), "instance", plan, state); diags.HasError() {
				t.Fatalf("diags = %v", diags)
			}
			if len(api.bodies) != 1 {
				t.Fatalf("bodies = %v, want one attach", api.bodies)
			}

			body := api.bodies[0]
			var wantSGs any
			if tt.wantSGs != nil {
				wantSGs = tt.wantSGs
			}
			if got := body["security_groups"]; !reflect.DeepEqual(got, wantSGs) {
				t.Errorf("security_groups = %v, want %v", got, wantSGs)
			}
			if got := body["interface_name"]; got != tt.wantName {
				t.Errorf("interface_name = %v, want %v", got, tt.wantName)
			}
		})
	}
}

func TestRollbackRestoresStateSecurityGroups(t *testing.T) {
	t.Parallel()

	api := &fakeInterfaceAPI{failPorts: map[string]bool{"port-b": true}, ports: []string{"port-a"}}
	r := newRollbackTestResource(t, api)

	old := subnetModel("subnet-a", "port-a", "10.0.0.5")
	old.SecurityGroups = &[]*CloudInstanceInterfacesSecurityGroupsModel{{ID: types.StringValue("sg-old")}}
	state := instanceWithInterfaces(old)
	plan := instanceWithInterfaces(reservedModel("port-b", ""))

	_ = r.applyInterfaceChanges(context.Background(), "instance", plan, state)

	last := api.bodies[len(api.bodies)-1]
	if last["subnet_id"] != "subnet-a" {
		t.Fatalf("last request = %v, want the re-attach of subnet-a", last)
	}
	if want := []any{map[string]any{"id": "sg-old"}}; !reflect.DeepEqual(last["security_groups"], want) {
		t.Errorf("security_groups = %v, want %v", last["security_groups"], want)
	}
}
