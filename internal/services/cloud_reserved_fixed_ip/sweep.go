package cloud_reserved_fixed_ip

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/G-Core/terraform-provider-gcore/internal/sweep"
)

const sweepResourceType = "gcore_cloud_reserved_fixed_ip"

func init() {
	resource.AddTestSweepers("gcore_cloud_reserved_fixed_ip", &resource.Sweeper{
		Name: "gcore_cloud_reserved_fixed_ip",
		F:    sweepCloudReservedFixedIPs,
	})
}

// sweepCloudReservedFixedIPs lists the unattached external reserved fixed IPs
// in the project and region, and deletes them only when
// sweep.EnvSweepAllReservedFixedIPs is set.
//
// Nothing can tie one of these to the run that created it. The name is computed
// by the API, no create or update variant accepts a name or tags, and an
// external address sits on the region's shared public network rather than a
// test one, so not even the parent carries a token. What bounds the delete is
// scope rather than precision: the list call is project-scoped, and the
// project is dedicated to acceptance tests, so every unattached address in it
// is a leftover.
//
// Internal addresses are never considered. They are attached to a port on a
// test network and are reclaimed with it, so they need nothing from here.
func sweepCloudReservedFixedIPs(_ string) error {
	defer sweep.Finish(sweepResourceType)

	ctx := context.Background()
	target, err := sweep.Resolve(ctx)
	if err != nil {
		return err
	}

	deleteAll := os.Getenv(sweep.EnvSweepAllReservedFixedIPs) == "1"
	return sweepReservedFixedIPs(ctx, target.Client, target.ProjectID, target.RegionID, deleteAll)
}

func sweepReservedFixedIPs(ctx context.Context, client *gcore.Client, projectID, regionID int64, deleteAll bool) error {
	var leftovers []cloud.ReservedFixedIP
	iter := client.Cloud.ReservedFixedIPs.ListAutoPaging(ctx, cloud.ReservedFixedIPListParams{
		ProjectID:     param.NewOpt(projectID),
		RegionID:      param.NewOpt(regionID),
		ExternalOnly:  param.NewOpt(true),
		AvailableOnly: param.NewOpt(true),
	})
	for iter.Next() {
		ip := iter.Current()
		sweep.RecordListed(sweepResourceType, 1)
		if isLeftover(ip) {
			leftovers = append(leftovers, ip)
			continue
		}
		sweep.RecordSkipped(sweepResourceType, ip.PortID, "attached or internal")
	}
	if err := iter.Err(); err != nil {
		if sweep.SkipSweepError(err) {
			log.Printf("[WARN] Skipping reserved fixed IP sweep: %s", err)
			return nil
		}
		return fmt.Errorf("error listing reserved fixed IPs: %w", err)
	}

	for _, ip := range leftovers {
		log.Printf("[INFO] Unattached reserved fixed IP %s (%s, created %s)",
			ip.PortID, ip.FixedIPAddress, ip.CreatedAt.UTC().Format(time.RFC3339))
	}

	if !deleteAll {
		if len(leftovers) > 0 {
			log.Printf("[INFO] Found %d unattached external reserved fixed IP(s) in project %d region %d; none deleted. "+
				"Set %s=1 to delete them.", len(leftovers), projectID, regionID, sweep.EnvSweepAllReservedFixedIPs)
		}
		for _, ip := range leftovers {
			sweep.RecordSkipped(sweepResourceType, ip.PortID, "unattached; set "+sweep.EnvSweepAllReservedFixedIPs+"=1 to delete")
		}
		return nil
	}

	for _, ip := range leftovers {
		// The flag is named in the line deliberately. With no ownership check,
		// a developer whose local run breaks because of this needs the log to
		// say why rather than being left to file a provider bug.
		log.Printf("[INFO] Deleting reserved fixed IP %s (%s) under %s=1",
			ip.PortID, ip.FixedIPAddress, sweep.EnvSweepAllReservedFixedIPs)
		if err := client.Cloud.ReservedFixedIPs.DeleteAndPoll(ctx, ip.PortID, cloud.ReservedFixedIPDeleteParams{
			ProjectID: param.NewOpt(projectID),
			RegionID:  param.NewOpt(regionID),
		}); err != nil {
			sweep.RecordFailure(sweepResourceType, ip.PortID, err)
			continue
		}
		sweep.RecordDeleted(sweepResourceType, ip.PortID)
	}
	return nil
}

// isLeftover reports whether an address is external and attached to nothing.
// Anything else is in use, whether or not a test owns it. The list call
// already asks for available addresses only; this checks again rather than
// trusting one filter with a delete.
func isLeftover(ip cloud.ReservedFixedIP) bool {
	return ip.IsExternal && len(ip.Attachments) == 0 && ip.Reservation.ResourceID == ""
}
