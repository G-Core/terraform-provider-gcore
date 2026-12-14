package cloud_port

import (
	"context"
	"fmt"
	"log"
	"slices"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/G-Core/terraform-provider-gcore/internal/sweep"
)

func init() {
	resource.AddTestSweepers("gcore_cloud_port", &resource.Sweeper{
		Name: "gcore_cloud_port",
		F:    sweepCloudPorts,
		// A port is skipped while attached, so sweep what holds it first.
		Dependencies: []string{"gcore_cloud_instance", "gcore_cloud_baremetal_server", "gcore_cloud_load_balancer", "gcore_cloud_floating_ip"},
	})
}

// sweepSkipReason returns why the sweeper must keep a port, or "" when only the run token
// decides. The sweeper deletes only standalone ports that the tests create.
func sweepSkipReason(port cloud.Port) string {
	switch {
	case port.JSON.AttachedTo.Valid():
		return "still attached to " + string(port.AttachedTo.ResourceType)
	case port.JSON.ManagedBy.Valid():
		return "managed by " + string(port.ManagedBy.Type)
	}
	return ""
}

// sweepCloudPorts reclaims the ports of a test run. Ports have no name, so the run token
// travels in the ownership tag that every test port sets.
func sweepCloudPorts(_ string) error {
	const resourceType = "gcore_cloud_port"
	defer sweep.Finish(resourceType)

	ctx := context.Background()
	target, err := sweep.Resolve(ctx)
	if err != nil {
		return err
	}

	// Collect first, delete second: deleting while paging by offset skips ports.
	var doomed []cloud.Port
	iter := target.Client.Cloud.Ports.ListAutoPaging(ctx, cloud.PortListParams{
		ProjectID: param.NewOpt(target.ProjectID),
		RegionIDs: []int64{target.RegionID},
		TagKey:    cloud.PortListParamsTagKey{Exact: []string{sweep.TagKey}},
	})
	for iter.Next() {
		port := iter.Current()
		sweep.RecordListed(resourceType, 1)

		if !sweep.ShouldSweepToken(resourceType, port.ID, port.Tags[sweep.TagKey]) {
			continue
		}
		if reason := sweepSkipReason(port); reason != "" {
			sweep.RecordSkipped(resourceType, port.ID, reason)
			continue
		}
		doomed = append(doomed, port)
	}
	if err := iter.Err(); err != nil {
		if sweep.SkipSweepError(err) {
			log.Printf("[WARN] Skipping port sweep: %s", err)
			return nil
		}
		return fmt.Errorf("error listing ports: %w", err)
	}

	// The API rejects the delete of a port whose address is in the address pairs of another
	// port, so delete the ports with address pairs first.
	slices.SortStableFunc(doomed, func(a, b cloud.Port) int {
		return len(b.AllowedAddressPairs) - len(a.AllowedAddressPairs)
	})

	for _, port := range doomed {
		log.Printf("[INFO] Deleting port: %s", port.ID)
		err := target.Client.Cloud.Ports.DeleteAndPoll(ctx, port.ID, cloud.PortDeleteParams{
			ProjectID: param.NewOpt(target.ProjectID),
		})
		if err != nil {
			sweep.RecordFailure(resourceType, port.ID, err)
			continue
		}
		sweep.RecordDeleted(resourceType, port.ID)
	}

	return nil
}
