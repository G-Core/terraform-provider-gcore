package cloud_port

import (
	"net/netip"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// IP assignments are a list, because one subnet can give a port several addresses. The API reports
// the addresses in its own order, so the provider matches them to the entries of the plan or state
// instead of comparing the lists by index.

// isKnown reports whether a value is set and known.
func isKnown(v types.String) bool {
	return !v.IsNull() && !v.IsUnknown()
}

// sameIP compares two addresses as IPs, so "fd00::0010" equals "fd00::10".
func sameIP(a, b string) bool {
	if a == b {
		return true
	}
	pa, errA := netip.ParseAddr(a)
	pb, errB := netip.ParseAddr(b)
	return errA == nil && errB == nil && pa == pb
}

// matchIPAssignments returns the addresses of the API in the order of prior, the entries of the
// plan or the state. Each API address is used once:
//
//  1. An entry with a known address takes the API address with the same subnet and IP. The entry
//     keeps its own spelling of the IP.
//  2. Each other entry takes the next free API address of its subnet, in API order. An entry with
//     an address that the API no longer returns gets the new address.
//  3. API addresses that no entry takes come last, in API order.
//
// An entry that gets no address is dropped, so the result always holds the addresses of the API.
func matchIPAssignments(prior []CloudPortIPAssignmentsModel, api []cloud.PortIPAssignment) []CloudPortIPAssignmentsModel {
	used := make([]bool, len(api))
	matched := make([]*CloudPortIPAssignmentsModel, len(prior))

	for i, entry := range prior {
		if !isKnown(entry.IPAddress) {
			continue
		}
		for j, assignment := range api {
			if used[j] || assignment.SubnetID != entry.SubnetID.ValueString() || !sameIP(assignment.IPAddress, entry.IPAddress.ValueString()) {
				continue
			}
			used[j] = true
			matched[i] = &CloudPortIPAssignmentsModel{SubnetID: entry.SubnetID, IPAddress: entry.IPAddress}
			break
		}
	}

	for i, entry := range prior {
		if matched[i] != nil {
			continue
		}
		for j, assignment := range api {
			if used[j] || assignment.SubnetID != entry.SubnetID.ValueString() {
				continue
			}
			used[j] = true
			matched[i] = &CloudPortIPAssignmentsModel{
				SubnetID:  entry.SubnetID,
				IPAddress: types.StringValue(assignment.IPAddress),
			}
			break
		}
	}

	result := make([]CloudPortIPAssignmentsModel, 0, len(api))
	for _, entry := range matched {
		if entry != nil {
			result = append(result, *entry)
		}
	}
	for j, assignment := range api {
		if !used[j] {
			result = append(result, CloudPortIPAssignmentsModel{
				SubnetID:  types.StringValue(assignment.SubnetID),
				IPAddress: types.StringValue(assignment.IPAddress),
			})
		}
	}
	return result
}

// planIPAssignments fills the omitted addresses of the configured entries from the state, so an
// unchanged entry does not show an unknown address in the plan. An omitted address takes the next
// state address of its subnet that no configured address names, in state order. This is the order
// in which the API keeps addresses for entries without an address. An entry without a free state
// address keeps an unknown address, which the API allocates.
func planIPAssignments(config, state []CloudPortIPAssignmentsModel) []CloudPortIPAssignmentsModel {
	used := make([]bool, len(state))
	for _, entry := range config {
		if !isKnown(entry.IPAddress) || !isKnown(entry.SubnetID) {
			continue
		}
		for j, current := range state {
			if !used[j] && current.SubnetID.ValueString() == entry.SubnetID.ValueString() &&
				sameIP(current.IPAddress.ValueString(), entry.IPAddress.ValueString()) {
				used[j] = true
				break
			}
		}
	}

	plan := make([]CloudPortIPAssignmentsModel, len(config))
	for i, entry := range config {
		plan[i] = entry
		// A known address is the configured one. An unknown address comes from another resource.
		if !entry.IPAddress.IsNull() {
			continue
		}
		plan[i].IPAddress = types.StringUnknown()
		if !isKnown(entry.SubnetID) {
			continue
		}
		for j, current := range state {
			if !used[j] && current.SubnetID.ValueString() == entry.SubnetID.ValueString() && isKnown(current.IPAddress) {
				used[j] = true
				plan[i].IPAddress = current.IPAddress
				break
			}
		}
	}
	return plan
}
