package cloud_instance

import (
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func subnetIface(subnetID, portID string) *interfaceIdentity {
	return &interfaceIdentity{
		Type:     types.StringValue("subnet"),
		SubnetID: types.StringValue(subnetID),
		PortID:   optionalString(portID),
	}
}

func reservedIface(portID string) *interfaceIdentity {
	return &interfaceIdentity{
		Type:   types.StringValue("reserved_fixed_ip"),
		PortID: types.StringValue(portID),
	}
}

func optionalString(val string) types.String {
	if val == "" {
		return types.StringNull()
	}

	return types.StringValue(val)
}

func TestMatchInterfaces(t *testing.T) {
	t.Parallel()

	external := &interfaceIdentity{Type: types.StringValue("external")}

	tests := []struct {
		name    string
		wanted  []*interfaceIdentity
		current []*interfaceIdentity
		want    []int
	}{
		{
			name:    "unchanged list pairs with itself",
			wanted:  []*interfaceIdentity{external, subnetIface("s1", ""), reservedIface("p1")},
			current: []*interfaceIdentity{external, subnetIface("s1", "a"), reservedIface("p1")},
			want:    []int{0, 1, 2},
		},
		{
			// The planned entries at index 1 still carry the port of the
			// removed interface. The pairing must ignore that.
			name:    "middle interface removed",
			wanted:  []*interfaceIdentity{subnetIface("s1", "a"), subnetIface("s3", "b")},
			current: []*interfaceIdentity{subnetIface("s1", "a"), subnetIface("s2", "b"), subnetIface("s3", "c")},
			want:    []int{0, 2},
		},
		{
			name:    "reserved port swapped in place",
			wanted:  []*interfaceIdentity{reservedIface("p2")},
			current: []*interfaceIdentity{reservedIface("p1")},
			want:    []int{-1},
		},
		{
			name:    "interface appended",
			wanted:  []*interfaceIdentity{subnetIface("s1", ""), subnetIface("s2", "")},
			current: []*interfaceIdentity{subnetIface("s1", "a")},
			want:    []int{0, -1},
		},
		{
			name:    "interfaces reordered",
			wanted:  []*interfaceIdentity{subnetIface("s2", ""), subnetIface("s1", "")},
			current: []*interfaceIdentity{subnetIface("s1", "a"), subnetIface("s2", "b")},
			want:    []int{1, 0},
		},
		{
			// Import records a reserved port as type "subnet".
			name:   "imported reserved port keeps its interface",
			wanted: []*interfaceIdentity{reservedIface("p1")},
			current: []*interfaceIdentity{{
				Type:      types.StringValue("subnet"),
				PortID:    types.StringValue("p1"),
				SubnetID:  types.StringValue("s1"),
				NetworkID: types.StringValue("n1"),
			}},
			want: []int{0},
		},
		{
			// Import records an any_subnet interface as type "subnet" too.
			name: "imported any_subnet keeps its interface",
			wanted: []*interfaceIdentity{{
				Type:      types.StringValue("any_subnet"),
				NetworkID: types.StringValue("n1"),
			}},
			current: []*interfaceIdentity{{
				Type:      types.StringValue("subnet"),
				PortID:    types.StringValue("a"),
				SubnetID:  types.StringValue("s1"),
				NetworkID: types.StringValue("n1"),
			}},
			want: []int{0},
		},
		{
			// The subnet interface names its port exactly, so any_subnet
			// must not take it even though it comes first.
			name: "any_subnet does not claim an exact subnet match",
			wanted: []*interfaceIdentity{
				{Type: types.StringValue("any_subnet"), NetworkID: types.StringValue("n1")},
				{Type: types.StringValue("subnet"), SubnetID: types.StringValue("s1"), NetworkID: types.StringValue("n1")},
			},
			current: []*interfaceIdentity{
				{Type: types.StringValue("subnet"), SubnetID: types.StringValue("s1"), NetworkID: types.StringValue("n1")},
				{Type: types.StringValue("any_subnet"), NetworkID: types.StringValue("n1")},
			},
			want: []int{1, 0},
		},
		{
			// Import records the reserved port as a subnet interface, so a
			// subnet entry would claim it in the same-type round. The
			// reserved entry pairs by port before that.
			name: "imported reserved port is not claimed by a subnet interface",
			wanted: []*interfaceIdentity{
				{Type: types.StringValue("subnet"), SubnetID: types.StringValue("s1")},
				reservedIface("p1"),
			},
			current: []*interfaceIdentity{
				{Type: types.StringValue("subnet"), SubnetID: types.StringValue("s1"), PortID: types.StringValue("p1")},
				{Type: types.StringValue("subnet"), SubnetID: types.StringValue("s1"), PortID: types.StringValue("p2")},
			},
			want: []int{1, 0},
		},
		{
			name: "imported reserved port is not claimed by an any_subnet interface",
			wanted: []*interfaceIdentity{
				{Type: types.StringValue("any_subnet"), NetworkID: types.StringValue("n1")},
				reservedIface("p1"),
			},
			current: []*interfaceIdentity{
				{Type: types.StringValue("subnet"), SubnetID: types.StringValue("s1"), NetworkID: types.StringValue("n1"), PortID: types.StringValue("p1")},
				{Type: types.StringValue("subnet"), SubnetID: types.StringValue("s2"), NetworkID: types.StringValue("n1"), PortID: types.StringValue("p2")},
			},
			want: []int{1, 0},
		},
		{
			// Two interfaces on one subnet only differ by address.
			name: "first of two interfaces on a subnet removed",
			wanted: []*interfaceIdentity{
				{Type: types.StringValue("subnet"), SubnetID: types.StringValue("s1"), IPAddress: types.StringValue("10.0.0.6")},
			},
			current: []*interfaceIdentity{
				{Type: types.StringValue("subnet"), SubnetID: types.StringValue("s1"), IPAddress: types.StringValue("10.0.0.5")},
				{Type: types.StringValue("subnet"), SubnetID: types.StringValue("s1"), IPAddress: types.StringValue("10.0.0.6")},
			},
			want: []int{1},
		},
		{
			// The address only breaks ties. A changed one keeps the
			// interface, as before.
			name: "changed address still pairs by subnet",
			wanted: []*interfaceIdentity{
				{Type: types.StringValue("subnet"), SubnetID: types.StringValue("s1"), IPAddress: types.StringValue("10.0.0.7")},
			},
			current: []*interfaceIdentity{
				{Type: types.StringValue("subnet"), SubnetID: types.StringValue("s1"), IPAddress: types.StringValue("10.0.0.5")},
			},
			want: []int{0},
		},
		{
			name: "unknown subnet is treated as new",
			wanted: []*interfaceIdentity{{
				Type:     types.StringValue("subnet"),
				SubnetID: types.StringUnknown(),
			}},
			current: []*interfaceIdentity{subnetIface("s1", "a")},
			want:    []int{-1},
		},
		{
			name:    "null element is never paired",
			wanted:  []*interfaceIdentity{nil, subnetIface("s1", "")},
			current: []*interfaceIdentity{subnetIface("s1", "a"), nil},
			want:    []int{-1, 0},
		},
		{
			name:    "type match is case insensitive",
			wanted:  []*interfaceIdentity{{Type: types.StringValue("External")}},
			current: []*interfaceIdentity{external},
			want:    []int{0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := matchInterfaces(tt.wanted, tt.current)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("matchInterfaces() = %v, want %v", got, tt.want)
			}
		})
	}
}
