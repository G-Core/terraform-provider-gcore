package cloud_instance

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/option"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/G-Core/terraform-provider-gcore/internal/logging"
)

// interfaces is a list, so Terraform pairs a planned interface with the state
// interface at the same index. That pairing is wrong as soon as the list is
// edited anywhere but its end: removing the second of three interfaces leaves
// the third at index 1, still carrying the second one's port_id, and swapping
// the port of a reserved fixed IP interface changes no index at all. Comparing
// only the two lengths, as Update used to, then detached the wrong interface
// or did nothing.
//
// The functions here pair interfaces by what they connect to instead. Both
// ModifyPlan and Update use the same pairing, so the plan shows the port_id
// and ip_address that apply will produce.

// interfaceIdentity holds the attributes that decide whether a configured
// interface is already attached. IPAddress never decides that on its own: the
// attach endpoint takes no address, so a changed one could not be applied by
// re-attaching. It only picks between interfaces that both qualify, such as two
// on the same subnet.
type interfaceIdentity struct {
	Type      types.String
	PortID    types.String
	SubnetID  types.String
	NetworkID types.String
	IPAddress types.String
}

func interfaceIdentityOf(iface *CloudInstanceInterfacesModel) *interfaceIdentity {
	if iface == nil {
		return nil
	}

	return &interfaceIdentity{
		Type:      iface.Type,
		PortID:    iface.PortID,
		SubnetID:  iface.SubnetID,
		NetworkID: iface.NetworkID,
		IPAddress: iface.IPAddress,
	}
}

func interfaceIdentitiesOf(ifaces []*CloudInstanceInterfacesModel) []*interfaceIdentity {
	identities := make([]*interfaceIdentity, len(ifaces))
	for i, iface := range ifaces {
		identities[i] = interfaceIdentityOf(iface)
	}

	return identities
}

// interfaceIdentityFromValue reads an identity from a list element without
// decoding it into the model. The model's Go slices cannot hold an unknown
// collection such as security_groups built from a resource that does not
// exist yet, and the plan must not fail on one.
func interfaceIdentityFromValue(elem attr.Value) *interfaceIdentity {
	obj, ok := elem.(types.Object)
	if !ok || obj.IsNull() || obj.IsUnknown() {
		return nil
	}

	attrs := obj.Attributes()
	str := func(name string) types.String {
		if val, ok := attrs[name].(types.String); ok {
			return val
		}

		return types.StringNull()
	}

	return &interfaceIdentity{
		Type:      str("type"),
		PortID:    str("port_id"),
		SubnetID:  str("subnet_id"),
		NetworkID: str("network_id"),
		IPAddress: str("ip_address"),
	}
}

func known(val types.String) bool {
	return !val.IsNull() && !val.IsUnknown() && val.ValueString() != ""
}

// provides reports whether the attached interface current is the one wanted
// asks for. An attribute of wanted that is not known yet matches nothing: the
// value is still changing, so the interface is treated as new.
//
// strict also requires the two types to be equal. Without it an interface is
// recognised across types, which import needs: it records a reserved fixed IP
// port and an any_subnet interface as type "subnet", and neither may be
// re-attached just because the configuration names it differently.
func (wanted *interfaceIdentity) provides(current *interfaceIdentity, strict bool) bool {
	if wanted == nil || current == nil || !known(wanted.Type) || !known(current.Type) {
		return false
	}

	wantedType := strings.ToLower(wanted.Type.ValueString())
	currentType := strings.ToLower(current.Type.ValueString())
	if strict && wantedType != currentType {
		return false
	}

	switch wantedType {
	case "reserved_fixed_ip":
		return known(wanted.PortID) && wanted.PortID.Equal(current.PortID)
	case "external":
		return currentType == "external"
	case "subnet":
		return known(wanted.SubnetID) && wanted.SubnetID.Equal(current.SubnetID)
	case "any_subnet":
		return currentType != "external" && known(wanted.NetworkID) && wanted.NetworkID.Equal(current.NetworkID)
	}

	return false
}

// sameIP reports whether both interfaces have the same known IP address.
func (wanted *interfaceIdentity) sameIP(current *interfaceIdentity) bool {
	return known(wanted.IPAddress) && wanted.IPAddress.Equal(current.IPAddress)
}

func (wanted *interfaceIdentity) isReservedFixedIP() bool {
	return wanted != nil && strings.EqualFold(wanted.Type.ValueString(), "reserved_fixed_ip")
}

// matchPass is one round of matchInterfaces. Each round pairs only the wanted
// interfaces that earlier rounds left unpaired.
type matchPass struct {
	reservedOnly bool
	strict       bool
	sameIP       bool
}

// matchPasses run from the most exact pairing to the loosest.
//
// Reserved fixed IP interfaces go first. They name their port exactly, and
// import records that port as type "subnet", so a subnet or any_subnet
// interface on the same subnet could otherwise claim it in an earlier round
// and leave the reserved interface to be attached again while its port is in
// use.
//
// Within a type, an interface with the same IP address wins, so removing one of
// two interfaces on a subnet detaches the one whose address left the
// configuration.
var matchPasses = []matchPass{
	{reservedOnly: true},
	{strict: true, sameIP: true},
	{strict: true},
	{sameIP: true},
	{},
}

// matchInterfaces pairs each wanted interface with the attached interface that
// already provides it. The result has one entry per wanted interface: the
// index into current, or -1 when the interface has to be attached. An index of
// current that appears nowhere in the result has to be detached.
//
// Interfaces of the same type are paired before interfaces of different types,
// so an any_subnet interface does not claim the port a subnet interface on the
// same network names exactly. Among equal candidates the one at the same index
// wins, which keeps an unchanged list paired with itself.
func matchInterfaces(wanted, current []*interfaceIdentity) []int {
	matches := make([]int, len(wanted))
	for i := range matches {
		matches[i] = -1
	}
	claimed := make([]bool, len(current))

	for _, pass := range matchPasses {
		fits := func(w, c *interfaceIdentity) bool {
			return w.provides(c, pass.strict) && (!pass.sameIP || w.sameIP(c))
		}

		for i, w := range wanted {
			if matches[i] >= 0 || (pass.reservedOnly && !w.isReservedFixedIP()) {
				continue
			}
			if i < len(current) && !claimed[i] && fits(w, current[i]) {
				matches[i] = i
				claimed[i] = true
				continue
			}
			for j, c := range current {
				if !claimed[j] && fits(w, c) {
					matches[i] = j
					claimed[j] = true
					break
				}
			}
		}
	}

	return matches
}

// planInterfaceComputedFields rewrites the planned port_id and ip_address of
// every interface so they follow the pairing instead of the list index. An
// interface that stays attached keeps the values of its own state entry. One
// that will be attached plans the configured value, or unknown.
//
// Terraform runs ModifyPlan again during apply with the final configuration,
// so Update always receives a plan this function has aligned.
func planInterfaceComputedFields(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	var config, state, plan types.List

	interfacesPath := path.Root("interfaces")
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, interfacesPath, &config)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, interfacesPath, &state)...)
	resp.Diagnostics.Append(resp.Plan.GetAttribute(ctx, interfacesPath, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// An unknown list has no elements to pair yet. The pairing happens when
	// Terraform plans again during apply.
	for _, list := range []types.List{config, state, plan} {
		if list.IsNull() || list.IsUnknown() {
			return
		}
	}

	configElems, stateElems, planElems := config.Elements(), state.Elements(), plan.Elements()
	if len(configElems) != len(planElems) {
		return
	}

	wanted := make([]*interfaceIdentity, len(configElems))
	for i, elem := range configElems {
		wanted[i] = interfaceIdentityFromValue(elem)
	}
	current := make([]*interfaceIdentity, len(stateElems))
	for i, elem := range stateElems {
		current[i] = interfaceIdentityFromValue(elem)
	}

	matches := matchInterfaces(wanted, current)

	for i, planElem := range planElems {
		planObj, ok := planElem.(types.Object)
		configObj, configOK := configElems[i].(types.Object)
		if !ok || !configOK || planObj.IsNull() || planObj.IsUnknown() || configObj.IsNull() || configObj.IsUnknown() {
			continue
		}

		var stateAttrs map[string]attr.Value
		if j := matches[i]; j >= 0 {
			if stateObj, ok := stateElems[j].(types.Object); ok {
				stateAttrs = stateObj.Attributes()
			}
		}

		for _, name := range []string{"port_id", "ip_address"} {
			planned := types.StringUnknown()
			if configured, ok := configObj.Attributes()[name].(types.String); ok && !configured.IsNull() {
				planned = configured
			} else if attached, ok := stateAttrs[name].(types.String); ok && known(attached) {
				planned = attached
			}

			if current, ok := planObj.Attributes()[name].(types.String); ok && current.Equal(planned) {
				continue
			}
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, interfacesPath.AtListIndex(i).AtName(name), planned)...)
		}
	}
}

// applyInterfaceChanges detaches the state interfaces the plan no longer has
// and attaches the planned ones the instance does not have yet.
//
// Detaches run first. Attaching a subnet of a network the instance is already
// on is accepted by the API and creates no port, so a replacement on the same
// network only works once the old interface is gone.
func (r *CloudInstanceResource) applyInterfaceChanges(ctx context.Context, instanceID string, data, state *CloudInstanceModel) diag.Diagnostics {
	var diags diag.Diagnostics

	if data.Interfaces == nil || state.Interfaces == nil {
		return diags
	}

	planned, attached := *data.Interfaces, *state.Interfaces
	matches := matchInterfaces(interfaceIdentitiesOf(planned), interfaceIdentitiesOf(attached))

	kept := make([]bool, len(attached))
	for i, j := range matches {
		if j < 0 {
			continue
		}
		kept[j] = true

		// A planned value that only became known during apply left these
		// unknown in the plan. The interface stays, so its values do too.
		if planned[i].PortID.IsUnknown() {
			planned[i].PortID = attached[j].PortID
		}
		if planned[i].IPAddress.IsUnknown() {
			planned[i].IPAddress = attached[j].IPAddress
		}
	}

	var toDetach []int
	for j := len(attached) - 1; j >= 0; j-- {
		if !kept[j] && attached[j] != nil {
			toDetach = append(toDetach, j)
		}
	}

	// Everything that can be rejected without the API is checked before the
	// first detach, so a bad configuration never takes an interface away.
	for _, j := range toDetach {
		if attached[j].PortID.IsNull() || attached[j].IPAddress.IsNull() {
			diags.AddError(
				"cannot detach interface",
				fmt.Sprintf("Interface at index %d is missing port_id or ip_address required for detach", j),
			)
			return diags
		}
	}

	type pendingAttach struct {
		index  int
		params cloud.InstancesRegionalInterfaceAttachParams
	}
	var toAttach []pendingAttach
	for i, j := range matches {
		if j >= 0 || planned[i] == nil {
			continue
		}

		attachParams, summary, detail := interfaceAttachParams(planned[i], i, data)
		if summary != "" {
			diags.AddError(summary, detail)
			return diags
		}
		toAttach = append(toAttach, pendingAttach{index: i, params: attachParams})
	}

	if len(toDetach) == 0 && len(toAttach) == 0 {
		return diags
	}

	// Detaching a reserved fixed IP port keeps the port but makes the API
	// unassign its floating IPs, the same as an instance delete. See
	// floating_ip_preserve.go. The same list records the ports the instance
	// has now, so a rollback can tell which ones this apply attached.
	before, err := listInstanceInterfaces(ctx, r.client, data)
	if err != nil {
		diags.AddError(
			"failed to list instance interfaces before changing them",
			fmt.Sprintf(
				"%s\n\nNo interface was detached or attached. Detaching one unassigns the floating IPs on its port, "+
					"and without this list they could not be re-attached to a port that outlives the detach. "+
					"Retry the operation.",
				err.Error(),
			),
		)
		return diags
	}
	floatingIPs := floatingIPsOnInterfaces(before)

	rollback := &interfaceRollback{
		r:           r,
		instanceID:  instanceID,
		data:        data,
		state:       state,
		portsBefore: make(map[string]bool, len(before)),
	}
	for _, iface := range before {
		rollback.portsBefore[iface.PortID] = true
	}

	for _, j := range toDetach {
		stateIface := attached[j]
		if err := r.detachInterface(ctx, instanceID, data, stateIface.PortID.ValueString(), stateIface.IPAddress.ValueString()); err != nil {
			diags.AddError(
				"failed to detach interface",
				fmt.Sprintf("Interface at index %d: %s", j, err.Error())+rollback.run(ctx),
			)
			return diags
		}
		rollback.detached = append(rollback.detached, detachedInterface{index: j, iface: stateIface})

		diags.Append(restoreFloatingIPs(
			ctx, r.client, data,
			floatingIPsOnPort(floatingIPs, stateIface.PortID.ValueString()),
			"Detaching the interface",
		)...)
	}

	for _, pending := range toAttach {
		// An attach that fails can still have created its port, for example
		// when polling its task times out, so the rollback checks for new
		// ports from here on.
		rollback.attached = true
		if err := r.attachInterface(ctx, instanceID, data, pending.params); err != nil {
			diags.AddError(
				"failed to attach interface",
				fmt.Sprintf("Interface at index %d: %s", pending.index, err.Error())+rollback.run(ctx),
			)
			return diags
		}
	}

	return diags
}

// rollbackTimeout bounds the rollback after a failed interface change.
const rollbackTimeout = 5 * time.Minute

// detachedInterface is a state interface that this apply has detached.
type detachedInterface struct {
	index int
	iface *CloudInstanceInterfacesModel
}

// interfaceRollback puts the instance's interfaces back the way the state
// records them after a step of applyInterfaceChanges failed.
//
// Terraform keeps the prior state when Update fails, and Read refreshes only
// the interfaces that state already lists. An interface this apply attached
// would therefore be invisible to the next plan, and the next apply would
// attach it a second time. An interface this apply detached would stay
// missing, and a failed swap of the only interface would leave the instance
// with no network at all.
type interfaceRollback struct {
	r          *CloudInstanceResource
	instanceID string
	data       *CloudInstanceModel
	state      *CloudInstanceModel

	// portsBefore holds the instance's ports before the first change.
	portsBefore map[string]bool
	// attached reports that an attach was sent, so new ports may exist.
	attached bool
	detached []detachedInterface
}

// run detaches the ports this apply attached, then attaches again the
// interfaces it detached. New ports go first: attaching a subnet of a network
// the instance is already on creates no port, so an old interface can only
// come back once its replacement is gone.
//
// It returns a paragraph for the error that reports the failure, so the user
// learns what the apply changed and what became of it. It is empty when the
// apply had changed nothing.
func (rb *interfaceRollback) run(ctx context.Context) string {
	if !rb.attached && len(rb.detached) == 0 {
		return ""
	}

	// The failure may be a cancelled or expired context, for example an
	// interrupted apply. The rollback still has to run, within its own limit.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), rollbackTimeout)
	defer cancel()

	var b strings.Builder
	if rb.attached {
		rb.removeNewPorts(ctx, &b)
	}
	if len(rb.detached) > 0 {
		rb.restoreDetached(ctx, &b)
	}

	return b.String()
}

// removeNewPorts detaches every port that the instance did not have before
// this apply.
func (rb *interfaceRollback) removeNewPorts(ctx context.Context, b *strings.Builder) {
	current, err := listInstanceInterfaces(ctx, rb.r.client, rb.data)
	if err != nil {
		b.WriteString("\n\nThe apply could not check whether interfaces it attached before this error are still on " +
			"the instance: " + err.Error() + ". Any such interface is missing from the Terraform state, so the next " +
			"apply would attach it again. Compare the instance's interfaces with the configuration and detach " +
			"the extra ones before running \"terraform apply\" again.")
		return
	}

	var removed, failed []string
	for _, iface := range current {
		if rb.portsBefore[iface.PortID] {
			continue
		}

		label := "port " + iface.PortID
		ip := ""
		if len(iface.IPAssignments) > 0 {
			ip = iface.IPAssignments[0].IPAddress
			label += ", IP " + ip
		}

		if err := rb.r.detachInterface(ctx, rb.instanceID, rb.data, iface.PortID, ip); err != nil {
			failed = append(failed, fmt.Sprintf("%s: %s", label, err.Error()))
			continue
		}
		removed = append(removed, label)
	}

	if len(removed) > 0 {
		b.WriteString("\n\nThese interfaces, attached by the apply before this error, were detached again: " +
			strings.Join(removed, "; ") + ".")
	}
	if len(failed) > 0 {
		b.WriteString("\n\nThese interfaces, attached by the apply before this error, could not be detached again: " +
			strings.Join(failed, "; ") + ". They are missing from the Terraform state, so the next apply would " +
			"attach them again. Detach them before running \"terraform apply\" again.")
	}
}

// restoreDetached attaches again the interfaces this apply detached.
func (rb *interfaceRollback) restoreDetached(ctx context.Context, b *strings.Builder) {
	var restored, failed []string
	newPort := false

	// Detaches ran from the end of the list. Attaching in the original
	// order keeps the instance's NICs as close to that order as possible.
	for k := len(rb.detached) - 1; k >= 0; k-- {
		d := rb.detached[k]
		label := fmt.Sprintf("index %d (%s)", d.index, describeInterface(d.iface))

		attachParams, summary, detail := interfaceAttachParams(d.iface, d.index, rb.state)
		if summary != "" {
			failed = append(failed, fmt.Sprintf("%s: %s", label, detail))
			continue
		}

		if err := rb.r.attachInterface(ctx, rb.instanceID, rb.data, attachParams); err != nil {
			failed = append(failed, fmt.Sprintf("%s: %s", label, err.Error()))
			continue
		}

		restored = append(restored, label)
		if attachParams.OfReservedFixedIP == nil {
			newPort = true
		}
	}

	b.WriteString("\n\nBefore this error, the apply had detached interfaces from the instance to replace them.")
	if len(restored) > 0 {
		b.WriteString("\n\nThese were attached again: " + strings.Join(restored, "; ") + ".")
		if newPort {
			b.WriteString(" An interface that is not a reserved fixed IP gets a new port, so its IP address " +
				"can differ, and a floating IP that was on the old port is no longer attached.")
		}
	}
	if len(failed) > 0 {
		b.WriteString("\n\nThese could not be attached again and are missing from the instance: " +
			strings.Join(failed, "; ") + ". If they were its only interfaces, the instance has no network access. " +
			"Fix the cause of the first error, then run \"terraform apply\" again to attach the configured interfaces.")
	}
}

// describeInterface names a state interface in an error message.
func describeInterface(iface *CloudInstanceInterfacesModel) string {
	desc := iface.Type.ValueString()
	if known(iface.PortID) {
		desc += ", port " + iface.PortID.ValueString()
	}
	if known(iface.IPAddress) {
		desc += ", IP " + iface.IPAddress.ValueString()
	}

	return desc
}

// attachInterface attaches one interface and waits for the task to finish.
func (r *CloudInstanceResource) attachInterface(ctx context.Context, instanceID string, data *CloudInstanceModel, attachParams cloud.InstancesRegionalInterfaceAttachParams) error {
	if !data.ProjectID.IsNull() {
		attachParams.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
	}
	if !data.RegionID.IsNull() {
		attachParams.RegionID = param.NewOpt(data.RegionID.ValueInt64())
	}

	return r.client.Cloud.InstancesRegional.Interfaces.AttachAndPoll(
		ctx,
		instanceID,
		attachParams,
		option.WithMiddleware(logging.Middleware(ctx)),
	)
}

// detachInterface detaches one port and waits for the task to finish.
func (r *CloudInstanceResource) detachInterface(ctx context.Context, instanceID string, data *CloudInstanceModel, portID, ipAddress string) error {
	detachParams := cloud.InstancesRegionalInterfaceDetachParams{
		IPAddress: ipAddress,
		PortID:    portID,
	}
	if !data.ProjectID.IsNull() {
		detachParams.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
	}
	if !data.RegionID.IsNull() {
		detachParams.RegionID = param.NewOpt(data.RegionID.ValueInt64())
	}

	return r.client.Cloud.InstancesRegional.Interfaces.DetachAndPoll(
		ctx,
		instanceID,
		detachParams,
		option.WithMiddleware(logging.Middleware(ctx)),
	)
}

// attachSecurityGroupIDs returns the security groups an attached interface
// gets. Create applies the interface's own groups, or the deprecated
// top-level ones when it has none, and an attach has to do the same: the
// top-level assign that Update runs later skips groups that did not change,
// so a port attached without them would keep the project's default group.
func attachSecurityGroupIDs(iface *CloudInstanceInterfacesModel, instance *CloudInstanceModel) []string {
	var ids []string
	if iface.SecurityGroups != nil {
		for _, sg := range *iface.SecurityGroups {
			if sg != nil && known(sg.ID) {
				ids = append(ids, sg.ID.ValueString())
			}
		}
	}
	if len(ids) > 0 || instance == nil || instance.SecurityGroups == nil {
		return ids
	}

	for _, sg := range *instance.SecurityGroups {
		if sg != nil && known(sg.ID) {
			ids = append(ids, sg.ID.ValueString())
		}
	}

	return ids
}

// securityGroupParams converts group IDs to the attach request type of one
// interface variant.
func securityGroupParams[T any](ids []string, build func(id string) T) []T {
	if len(ids) == 0 {
		return nil
	}

	groups := make([]T, len(ids))
	for i, id := range ids {
		groups[i] = build(id)
	}

	return groups
}

// interfaceAttachParams builds the attach request for one interface of
// instance, which supplies the top-level security groups. A non-empty summary
// reports an interface that cannot be attached.
func interfaceAttachParams(planIface *CloudInstanceInterfacesModel, i int, instance *CloudInstanceModel) (attachParams cloud.InstancesRegionalInterfaceAttachParams, summary, detail string) {
	ifaceType := planIface.Type.ValueString()
	sgIDs := attachSecurityGroupIDs(planIface, instance)

	var interfaceName param.Opt[string]
	if known(planIface.InterfaceName) {
		interfaceName = param.NewOpt(planIface.InterfaceName.ValueString())
	}

	switch ifaceType {
	case "external":
		attachParams.OfExternal = &cloud.InstancesRegionalInterfaceAttachParamsBodyExternal{
			Type:          "external",
			InterfaceName: interfaceName,
			SecurityGroups: securityGroupParams(sgIDs, func(id string) cloud.InstancesRegionalInterfaceAttachParamsBodyExternalSecurityGroup {
				return cloud.InstancesRegionalInterfaceAttachParamsBodyExternalSecurityGroup{ID: id}
			}),
		}
		if !planIface.IPFamily.IsNull() {
			attachParams.OfExternal.IPFamily = cloud.InterfaceIPFamily(planIface.IPFamily.ValueString())
		}
	case "subnet":
		if planIface.SubnetID.IsNull() {
			return attachParams, "missing subnet_id", fmt.Sprintf("Interface at index %d with type 'subnet' requires subnet_id", i)
		}
		attachParams.OfSubnet = &cloud.InstancesRegionalInterfaceAttachParamsBodySubnet{
			Type:          "subnet",
			SubnetID:      planIface.SubnetID.ValueString(),
			InterfaceName: interfaceName,
			SecurityGroups: securityGroupParams(sgIDs, func(id string) cloud.InstancesRegionalInterfaceAttachParamsBodySubnetSecurityGroup {
				return cloud.InstancesRegionalInterfaceAttachParamsBodySubnetSecurityGroup{ID: id}
			}),
		}
	case "any_subnet":
		if planIface.NetworkID.IsNull() {
			return attachParams, "missing network_id", fmt.Sprintf("Interface at index %d with type 'any_subnet' requires network_id", i)
		}
		attachParams.OfAnySubnet = &cloud.InstancesRegionalInterfaceAttachParamsBodyAnySubnet{
			Type:          "any_subnet",
			NetworkID:     planIface.NetworkID.ValueString(),
			InterfaceName: interfaceName,
			SecurityGroups: securityGroupParams(sgIDs, func(id string) cloud.InstancesRegionalInterfaceAttachParamsBodyAnySubnetSecurityGroup {
				return cloud.InstancesRegionalInterfaceAttachParamsBodyAnySubnetSecurityGroup{ID: id}
			}),
		}
		if !planIface.IPFamily.IsNull() {
			attachParams.OfAnySubnet.IPFamily = cloud.InterfaceIPFamily(planIface.IPFamily.ValueString())
		}
	case "reserved_fixed_ip":
		if planIface.PortID.IsNull() {
			return attachParams, "missing port_id", fmt.Sprintf("Interface at index %d with type 'reserved_fixed_ip' requires port_id", i)
		}
		attachParams.OfReservedFixedIP = &cloud.InstancesRegionalInterfaceAttachParamsBodyReservedFixedIP{
			Type:          "reserved_fixed_ip",
			PortID:        planIface.PortID.ValueString(),
			InterfaceName: interfaceName,
			SecurityGroups: securityGroupParams(sgIDs, func(id string) cloud.InstancesRegionalInterfaceAttachParamsBodyReservedFixedIPSecurityGroup {
				return cloud.InstancesRegionalInterfaceAttachParamsBodyReservedFixedIPSecurityGroup{ID: id}
			}),
		}
	default:
		return attachParams, "invalid interface type", fmt.Sprintf("Interface at index %d has invalid type: %s", i, ifaceType)
	}

	return attachParams, "", ""
}
