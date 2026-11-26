package cloud_instance

import (
	"context"
	"fmt"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/option"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/G-Core/terraform-provider-gcore/internal/logging"
)

// Deleting an instance, or detaching one of its interfaces, makes the API
// unassign every floating IP on the ports involved. That includes a reserved
// fixed IP port, which outlives both operations. The floating IP belongs to
// gcore_cloud_floating_ip, whose configuration has not changed, so Terraform
// plans nothing for it and it would stay detached until a later refresh
// noticed the drift. Delete and Update therefore record the attachments first
// and put back the ones whose port survived.
//
// A port the instance created does not survive, so a floating IP on it cannot
// be put back. It still exists and is still billed, and nothing in the apply
// output would say it is now unattached, so that case gets a warning.
//
// The sequence is not atomic. If the same apply detaches the floating IP
// through gcore_cloud_floating_ip without a dependency on the instance, the
// detach can land between the snapshot and the operation and is then undone
// here. The next plan shows that as drift on the floating IP and corrects it.
// Only the API can close the window, by keeping attachments across a delete
// or a detach.

// portFloatingIP is a floating IP attachment seen on an instance port.
type portFloatingIP struct {
	ID             string
	PortID         string
	FixedIPAddress string
}

// floatingIPsOnInstancePorts lists the floating IPs attached to the instance's
// ports. A 404 means the instance is already gone and there is nothing to
// record. Any other failure is returned: deleting without the snapshot could
// leave a floating IP detached with nothing to say so.
func floatingIPsOnInstancePorts(ctx context.Context, client *gcore.Client, data *CloudInstanceModel) ([]portFloatingIP, error) {
	interfaces, err := listInstanceInterfaces(ctx, client, data)
	if err != nil {
		return nil, err
	}

	return floatingIPsOnInterfaces(interfaces), nil
}

// listInstanceInterfaces lists the instance's interfaces. A 404 means the
// instance is gone and returns no interfaces and no error.
func listInstanceInterfaces(ctx context.Context, client *gcore.Client, data *CloudInstanceModel) ([]cloud.NetworkInterfaceUnion, error) {
	params := cloud.InstancesRegionalInterfaceListParams{}
	if !data.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
	}
	if !data.RegionID.IsNull() {
		params.RegionID = param.NewOpt(data.RegionID.ValueInt64())
	}

	interfaces, err := client.Cloud.InstancesRegional.Interfaces.List(
		ctx,
		data.ID.ValueString(),
		params,
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if isNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if interfaces == nil {
		return nil, nil
	}

	return interfaces.Results, nil
}

// floatingIPsOnInterfaces collects the floating IPs attached to the given
// interfaces.
func floatingIPsOnInterfaces(interfaces []cloud.NetworkInterfaceUnion) []portFloatingIP {
	var attachments []portFloatingIP
	for _, iface := range interfaces {
		for _, fip := range iface.FloatingipDetails {
			attachments = append(attachments, portFloatingIP{
				ID:             fip.ID,
				PortID:         iface.PortID,
				FixedIPAddress: fip.FixedIPAddress,
			})
		}
	}

	return attachments
}

// floatingIPsOnPort narrows a snapshot to one port.
func floatingIPsOnPort(attachments []portFloatingIP, portID string) []portFloatingIP {
	var onPort []portFloatingIP
	for _, attachment := range attachments {
		if attachment.PortID == portID {
			onPort = append(onPort, attachment)
		}
	}

	return onPort
}

// restoreFloatingIPs re-attaches the floating IPs that an operation unassigned
// from a port that still exists. operation names it for the user, for example
// "Deleting the instance". The operation has already happened, so a failure
// is a warning: the next apply re-attaches through gcore_cloud_floating_ip.
// A floating IP whose port went away with the operation is also a warning.
func restoreFloatingIPs(ctx context.Context, client *gcore.Client, data *CloudInstanceModel, attachments []portFloatingIP, operation string) diag.Diagnostics {
	var diags diag.Diagnostics

	for _, attachment := range attachments {
		portGone, err := restoreFloatingIP(ctx, client, data, attachment)
		if err != nil {
			diags.AddWarning(
				"Floating IP was left detached",
				fmt.Sprintf(
					"%s unassigned floating IP %s from port %s, and re-attaching it failed: %s\n\n"+
						"Run \"terraform apply\" to let gcore_cloud_floating_ip attach it again.",
					operation, attachment.ID, attachment.PortID, err.Error(),
				),
			)
			continue
		}
		if portGone {
			diags.AddWarning(
				"Floating IP is no longer attached",
				fmt.Sprintf(
					"%s removed port %s, so floating IP %s is not attached to anything. "+
						"It still exists and is still billed.\n\n"+
						"If a gcore_cloud_floating_ip resource manages it, that resource attaches it again or reports the drift on the next plan. "+
						"Otherwise attach it to another port or delete it.",
					operation, attachment.PortID, attachment.ID,
				),
			)
		}
	}

	return diags
}

// restoreFloatingIP re-attaches one floating IP if the operation detached it
// and its port still exists. portGone reports the case it cannot fix: the
// floating IP is detached and the port was removed by the operation.
func restoreFloatingIP(ctx context.Context, client *gcore.Client, data *CloudInstanceModel, attachment portFloatingIP) (portGone bool, err error) {
	getParams := cloud.FloatingIPGetParams{}
	portParams := cloud.ReservedFixedIPGetParams{}
	updateParams := cloud.FloatingIPUpdateParams{
		PortID: param.NewOpt(attachment.PortID),
	}
	if attachment.FixedIPAddress != "" {
		updateParams.FixedIPAddress = param.NewOpt(attachment.FixedIPAddress)
	}
	if !data.ProjectID.IsNull() {
		getParams.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
		portParams.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
		updateParams.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
	}
	if !data.RegionID.IsNull() {
		getParams.RegionID = param.NewOpt(data.RegionID.ValueInt64())
		portParams.RegionID = param.NewOpt(data.RegionID.ValueInt64())
		updateParams.RegionID = param.NewOpt(data.RegionID.ValueInt64())
	}

	fip, err := client.Cloud.FloatingIPs.Get(ctx, attachment.ID, getParams, option.WithMiddleware(logging.Middleware(ctx)))
	if isNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	// Still attached, or already moved by someone else: nothing to put back.
	if fip.PortID != "" {
		return false, nil
	}

	// A port the instance created is deleted with the instance or the
	// interface. Only a reserved fixed IP port survives.
	_, err = client.Cloud.ReservedFixedIPs.Get(ctx, attachment.PortID, portParams, option.WithMiddleware(logging.Middleware(ctx)))
	if isNotFound(err) {
		return true, nil
	}
	if err != nil {
		return false, err
	}

	_, err = client.Cloud.FloatingIPs.UpdateAndPoll(ctx, attachment.ID, updateParams, option.WithMiddleware(logging.Middleware(ctx)))

	return false, err
}
