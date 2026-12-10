package cloud_port

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
)

const (
	testPortID    = "1f0ca628-a73b-42c0-bdac-7b10d023e097"
	testNetworkID = "bc688791-f1b0-44eb-97d4-07697294b1e1"
	testSubnetA   = "b39792c3-3160-4356-912e-ba396c95cdca"
	testSubnetB   = "b39792c3-3160-4356-912e-ba396c95cdcb"
	testSGA       = "351b0dd7-ca09-431c-be53-935db3785061"
	testSGB       = "351b0dd7-ca09-431c-be53-935db3785062"
	testSGC       = "351b0dd7-ca09-431c-be53-935db3785063"
)

func TestHydrateKeepsTheOrderOfThePlannedAssignments(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	port := apiPort()
	port["ip_assignments"] = []any{
		map[string]any{"subnet_id": testSubnetA, "ip_address": "10.0.0.5"},
		map[string]any{"subnet_id": testSubnetB, "ip_address": "fd00::5"},
		map[string]any{"subnet_id": testSubnetA, "ip_address": "10.0.0.6"},
	}

	data := createPlan(ctx)
	data.IPAssignments = assignments(ctx, testSubnetB, "fd00::5", testSubnetA, "", testSubnetA, "10.0.0.6")
	if diags := hydrate(ctx, data, toPort(t, port), true); diags.HasError() {
		t.Fatalf("hydrate: %v", diags)
	}
	want := []string{testSubnetB + "=fd00::5", testSubnetA + "=10.0.0.5", testSubnetA + "=10.0.0.6"}
	if got := ipList(t, ctx, data.IPAssignments); !slices.Equal(got, want) {
		t.Errorf("ip_assignments = %q, want %q in plan order", got, want)
	}
}

func TestHydrateIgnoresTheOrderOfTheAPI(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	port := apiPort()
	port["security_group_ids"] = []any{testSGA, testSGB}
	port["allowed_address_pairs"] = []any{map[string]any{"ip_address": "10.0.0.100"}, map[string]any{"ip_address": "10.0.0.101"}}
	port["ip_assignments"] = []any{
		map[string]any{"subnet_id": testSubnetA, "ip_address": "10.0.0.5"},
		map[string]any{"subnet_id": testSubnetB, "ip_address": "fd00::5"},
	}

	prior := func() *CloudPortModel {
		model := statePort(ctx)
		model.SecurityGroupIDs = stringSet(ctx, testSGB, testSGA)
		model.AllowedAddressPairs = addressPairs(ctx, "10.0.0.101", "10.0.0.100")
		model.IPAssignments = assignments(ctx, testSubnetB, "fd00::5", testSubnetA, "10.0.0.5")
		return model
	}
	data := prior()
	if diags := hydrate(ctx, data, toPort(t, port), false); diags.HasError() {
		t.Fatalf("hydrate: %v", diags)
	}
	if got, want := toState(t, ctx, data).Raw, toState(t, ctx, prior()).Raw; !got.Equal(want) {
		t.Errorf("state changed after a read in another order:\n got %v\nwant %v", got, want)
	}
}

func TestHydrateRecordsExternalChanges(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	port := apiPort()
	port["security_group_ids"] = []any{testSGC}
	port["tags"] = map[string]any{"env": "dev"}
	port["ip_assignments"] = []any{map[string]any{"subnet_id": testSubnetA, "ip_address": "10.0.0.9"}}

	data := statePort(ctx)
	data.Tags = stringMap(ctx, "env", "prod")
	if diags := hydrate(ctx, data, toPort(t, port), false); diags.HasError() {
		t.Fatalf("hydrate: %v", diags)
	}
	if !data.SecurityGroupIDs.Equal(stringSet(ctx, testSGC)) || !data.Tags.Equal(stringMap(ctx, "env", "dev")) {
		t.Errorf("state = %v %v, want the remote security groups and tags", data.SecurityGroupIDs, data.Tags)
	}
	if got := ipList(t, ctx, data.IPAssignments); !slices.Equal(got, []string{testSubnetA + "=10.0.0.9"}) {
		t.Errorf("ip_assignments = %q, want the remote address", got)
	}
}

// apiPort returns a port as the API returns it
func apiPort() map[string]any {
	return map[string]any{
		"id":                    testPortID,
		"region_id":             2,
		"network_id":            testNetworkID,
		"mac_address":           "fa:16:3e:f2:87:16",
		"ip_assignments":        []any{map[string]any{"subnet_id": testSubnetA, "ip_address": "10.0.0.5"}},
		"port_security_enabled": true,
		"security_group_ids":    []any{testSGA},
		"allowed_address_pairs": []any{},
		"tags":                  map[string]any{},
		"system_tags":           map[string]any{"os_type": "linux"},
		"managed_by":            nil,
		"capabilities":          nil,
		"attached_to":           nil,
		"created_at":            "2026-11-25T10:00:00Z",
		"updated_at":            "2026-11-25T10:00:00Z",
	}
}

func toPort(t *testing.T, raw map[string]any) *cloud.Port {
	t.Helper()
	body, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	var port cloud.Port
	if err := json.Unmarshal(body, &port); err != nil {
		t.Fatalf("decoding the port: %v", err)
	}
	return &port
}

// statePort returns the state of the port of apiPort
func statePort(ctx context.Context) *CloudPortModel {
	return &CloudPortModel{
		ID:                  types.StringValue(testPortID),
		ProjectID:           types.Int64Value(1),
		RegionID:            types.Int64Value(2),
		NetworkID:           types.StringValue(testNetworkID),
		PortSecurityEnabled: types.BoolValue(true),
		SecurityGroupIDs:    stringSet(ctx, testSGA),
		Tags:                customfield.NewMapMust(ctx, map[string]types.String{}),
		AllowedAddressPairs: customfield.NewObjectSetMust(ctx, []CloudPortAllowedAddressPairsModel{}),
		IPAssignments:       assignments(ctx, testSubnetA, "10.0.0.5"),
		CreatedAt:           timetypes.NewRFC3339ValueMust("2026-11-25T10:00:00Z"),
		MacAddress:          types.StringValue("fa:16:3e:f2:87:16"),
		UpdatedAt:           timetypes.NewRFC3339ValueMust("2026-11-25T10:00:00Z"),
		SystemTags:          customfield.NewMapMust(ctx, map[string]types.String{"os_type": types.StringValue("linux")}),
		AttachedTo:          customfield.NullObject[CloudPortAttachedToModel](ctx),
		Capabilities:        customfield.NullObject[CloudPortCapabilitiesModel](ctx),
		ManagedBy:           customfield.NullObject[CloudPortManagedByModel](ctx),
	}
}

// createPlan returns the plan of a new port: inputs as configured, every other value unknown
func createPlan(ctx context.Context) *CloudPortModel {
	return &CloudPortModel{
		ID:                  types.StringUnknown(),
		ProjectID:           types.Int64Value(1),
		RegionID:            types.Int64Value(2),
		NetworkID:           types.StringUnknown(),
		PortSecurityEnabled: types.BoolUnknown(),
		SecurityGroupIDs:    customfield.UnknownSet[types.String](ctx),
		Tags:                customfield.UnknownMap[types.String](ctx),
		AllowedAddressPairs: customfield.UnknownObjectSet[CloudPortAllowedAddressPairsModel](ctx),
		IPAssignments:       customfield.UnknownObjectList[CloudPortIPAssignmentsModel](ctx),
		CreatedAt:           timetypes.NewRFC3339Unknown(),
		MacAddress:          types.StringUnknown(),
		UpdatedAt:           timetypes.NewRFC3339Unknown(),
		SystemTags:          customfield.UnknownMap[types.String](ctx),
		AttachedTo:          customfield.UnknownObject[CloudPortAttachedToModel](ctx),
		Capabilities:        customfield.UnknownObject[CloudPortCapabilitiesModel](ctx),
		ManagedBy:           customfield.UnknownObject[CloudPortManagedByModel](ctx),
	}
}

func stringSet(ctx context.Context, values ...string) customfield.Set[types.String] {
	elems := make([]attr.Value, len(values))
	for i, v := range values {
		elems[i] = types.StringValue(v)
	}
	return customfield.NewSetMust[types.String](ctx, elems)
}

func stringMap(ctx context.Context, kv ...string) customfield.Map[types.String] {
	m := map[string]types.String{}
	for i := 0; i+1 < len(kv); i += 2 {
		m[kv[i]] = types.StringValue(kv[i+1])
	}
	return customfield.NewMapMust(ctx, m)
}

// assignments builds IP assignments from subnet and address pairs, and an empty address is null
func assignments(ctx context.Context, pairs ...string) customfield.NestedObjectList[CloudPortIPAssignmentsModel] {
	list := make([]CloudPortIPAssignmentsModel, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		address := types.StringNull()
		if pairs[i+1] != "" {
			address = types.StringValue(pairs[i+1])
		}
		list = append(list, CloudPortIPAssignmentsModel{SubnetID: types.StringValue(pairs[i]), IPAddress: address})
	}
	value, diags := customfield.NewObjectList(ctx, list)
	if diags.HasError() {
		panic(diags)
	}
	return value
}

func addressPairs(ctx context.Context, addresses ...string) customfield.NestedObjectSet[CloudPortAllowedAddressPairsModel] {
	list := make([]CloudPortAllowedAddressPairsModel, len(addresses))
	for i, address := range addresses {
		list[i] = CloudPortAllowedAddressPairsModel{IPAddress: types.StringValue(address)}
	}
	return customfield.NewObjectSetMust(ctx, list)
}

func toPlan(t *testing.T, ctx context.Context, model *CloudPortModel) tfsdk.Plan {
	t.Helper()
	plan := tfsdk.Plan{Schema: ResourceSchema(ctx), Raw: nullObject(ctx)}
	if diags := plan.Set(ctx, model); diags.HasError() {
		t.Fatalf("building plan: %v", diags)
	}
	return plan
}

func toState(t *testing.T, ctx context.Context, model *CloudPortModel) tfsdk.State {
	t.Helper()
	state := tfsdk.State{Schema: ResourceSchema(ctx), Raw: nullObject(ctx)}
	if diags := state.Set(ctx, model); diags.HasError() {
		t.Fatalf("building state: %v", diags)
	}
	return state
}

func nullObject(ctx context.Context) tftypes.Value {
	return tftypes.NewValue(ResourceSchema(ctx).Type().TerraformType(ctx), nil)
}

func ipList(t *testing.T, ctx context.Context, value customfield.NestedObjectList[CloudPortIPAssignmentsModel]) []string {
	t.Helper()
	entries, diags := value.AsStructSliceT(ctx)
	if diags.HasError() {
		t.Fatalf("reading IP assignments: %v", diags)
	}
	out := make([]string, len(entries))
	for i, e := range entries {
		address := e.IPAddress.ValueString()
		if e.IPAddress.IsUnknown() {
			address = "?"
		}
		out[i] = e.SubnetID.ValueString() + "=" + address
	}
	return out
}
