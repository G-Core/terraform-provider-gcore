package cloud_port

import (
	"context"
	"slices"
	"testing"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// entries builds IP assignments from "subnet=address" items. "?" is an unknown address and an
// empty address is null.
func entries(items ...string) []CloudPortIPAssignmentsModel {
	out := make([]CloudPortIPAssignmentsModel, len(items))
	for i, item := range items {
		subnet, address, _ := cutLast(item)
		out[i].SubnetID = types.StringValue(subnet)
		switch address {
		case "?":
			out[i].IPAddress = types.StringUnknown()
		case "":
			out[i].IPAddress = types.StringNull()
		default:
			out[i].IPAddress = types.StringValue(address)
		}
	}
	return out
}

func cutLast(item string) (string, string, bool) {
	for i := len(item) - 1; i >= 0; i-- {
		if item[i] == '=' {
			return item[:i], item[i+1:], true
		}
	}
	return item, "", false
}

func apiAssignments(items ...string) []cloud.PortIPAssignment {
	out := make([]cloud.PortIPAssignment, len(items))
	for i, item := range items {
		subnet, address, _ := cutLast(item)
		out[i] = cloud.PortIPAssignment{SubnetID: subnet, IPAddress: address}
	}
	return out
}

func render(list []CloudPortIPAssignmentsModel) []string {
	out := make([]string, len(list))
	for i, e := range list {
		address := e.IPAddress.ValueString()
		if e.IPAddress.IsUnknown() {
			address = "?"
		}
		out[i] = e.SubnetID.ValueString() + "=" + address
	}
	return out
}

func TestMatchIPAssignments(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		prior []string
		api   []string
		want  []string
	}{
		"same order": {
			prior: []string{"A=10.0.0.5", "B=fd00::5"},
			api:   []string{"A=10.0.0.5", "B=fd00::5"},
			want:  []string{"A=10.0.0.5", "B=fd00::5"},
		},
		"API returns another order": {
			prior: []string{"B=fd00::5", "A=10.0.0.6", "A=10.0.0.5"},
			api:   []string{"A=10.0.0.5", "A=10.0.0.6", "B=fd00::5"},
			want:  []string{"B=fd00::5", "A=10.0.0.6", "A=10.0.0.5"},
		},
		"repeated subnet with unknown addresses": {
			prior: []string{"A=?", "A=?"},
			api:   []string{"A=10.0.0.5", "A=10.0.0.6"},
			want:  []string{"A=10.0.0.5", "A=10.0.0.6"},
		},
		"explicit address first, then allocations": {
			prior: []string{"A=?", "A=10.0.0.9"},
			api:   []string{"A=10.0.0.9", "A=10.0.0.5"},
			want:  []string{"A=10.0.0.5", "A=10.0.0.9"},
		},
		"unknown address in another subnet": {
			prior: []string{"B=?", "A=10.0.0.5"},
			api:   []string{"A=10.0.0.5", "B=fd00::7"},
			want:  []string{"B=fd00::7", "A=10.0.0.5"},
		},
		"address changed outside terraform": {
			prior: []string{"A=10.0.0.5"},
			api:   []string{"A=10.0.0.8"},
			want:  []string{"A=10.0.0.8"},
		},
		"address released outside terraform": {
			prior: []string{"A=10.0.0.5", "A=10.0.0.6"},
			api:   []string{"A=10.0.0.6"},
			want:  []string{"A=10.0.0.6"},
		},
		"address added outside terraform": {
			prior: []string{"A=10.0.0.5"},
			api:   []string{"B=fd00::1", "A=10.0.0.5"},
			want:  []string{"A=10.0.0.5", "B=fd00::1"},
		},
		"IPv6 spelling is kept": {
			prior: []string{"B=fd00::0010"},
			api:   []string{"B=fd00::10"},
			want:  []string{"B=fd00::0010"},
		},
		"no prior entries": {
			prior: nil,
			api:   []string{"A=10.0.0.5", "B=fd00::5"},
			want:  []string{"A=10.0.0.5", "B=fd00::5"},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := render(matchIPAssignments(entries(tc.prior...), apiAssignments(tc.api...)))
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPlanIPAssignments(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		config []string
		state  []string
		want   []string
	}{
		"unchanged entries keep their addresses": {
			config: []string{"A=", "A="},
			state:  []string{"A=10.0.0.5", "A=10.0.0.6"},
			want:   []string{"A=10.0.0.5", "A=10.0.0.6"},
		},
		"a new entry gets an unknown address": {
			config: []string{"A=", "A=", "B="},
			state:  []string{"A=10.0.0.5", "A=10.0.0.6"},
			want:   []string{"A=10.0.0.5", "A=10.0.0.6", "B=?"},
		},
		"a shorter list releases the last address of the subnet": {
			config: []string{"A="},
			state:  []string{"A=10.0.0.5", "A=10.0.0.6"},
			want:   []string{"A=10.0.0.5"},
		},
		"an explicit address is not given to another entry": {
			config: []string{"A=", "A=10.0.0.5"},
			state:  []string{"A=10.0.0.5", "A=10.0.0.6"},
			want:   []string{"A=10.0.0.6", "A=10.0.0.5"},
		},
		"entries move with their subnets": {
			config: []string{"B=", "A="},
			state:  []string{"A=10.0.0.5", "B=fd00::5"},
			want:   []string{"B=fd00::5", "A=10.0.0.5"},
		},
		"an address from another resource stays unknown": {
			config: []string{"A=?"},
			state:  []string{"A=10.0.0.5"},
			want:   []string{"A=?"},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := render(planIPAssignments(entries(tc.config...), entries(tc.state...)))
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestModifyPlanKeepsAddressesOfUnchangedEntries(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := &CloudPortResource{}

	state := statePort(ctx)
	state.IPAssignments = assignments(ctx, testSubnetA, "10.0.0.5", testSubnetA, "10.0.0.6")
	config := statePort(ctx)
	config.IPAssignments = assignments(ctx, testSubnetA, "", testSubnetA, "", testSubnetB, "")
	plan := statePort(ctx)
	plan.IPAssignments = assignments(ctx, testSubnetA, "", testSubnetA, "", testSubnetB, "")

	p := toPlan(t, ctx, plan)
	resp := &resource.ModifyPlanResponse{Plan: p}
	r.ModifyPlan(ctx, resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: p.Schema, Raw: toPlan(t, ctx, config).Raw},
		Plan:   p,
		State:  toState(t, ctx, state),
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan: %v", resp.Diagnostics)
	}
	var got *CloudPortModel
	resp.Plan.Get(ctx, &got)
	want := []string{testSubnetA + "=10.0.0.5", testSubnetA + "=10.0.0.6", testSubnetB + "=?"}
	if ips := ipList(t, ctx, got.IPAssignments); !slices.Equal(ips, want) {
		t.Errorf("planned ip_assignments = %q, want %q", ips, want)
	}
}
