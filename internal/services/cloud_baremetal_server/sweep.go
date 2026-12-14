package cloud_baremetal_server

import (
	"context"
	"fmt"
	"log"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/G-Core/terraform-provider-gcore/internal/sweep"
)

func init() {
	resource.AddTestSweepers("gcore_cloud_baremetal_server", &resource.Sweeper{
		Name: "gcore_cloud_baremetal_server",
		F:    sweepCloudBaremetalServers,
	})
}

// sweepCloudBaremetalServers deletes the bare metal servers of a test run. The delete keeps the
// ports of a server, and the port sweeper deletes them afterwards.
func sweepCloudBaremetalServers(_ string) error {
	const resourceType = "gcore_cloud_baremetal_server"
	defer sweep.Finish(resourceType)

	ctx := context.Background()
	target, err := sweep.Resolve(ctx)
	if err != nil {
		return err
	}

	// Collect first, delete second: deleting while paging by offset skips servers.
	var doomed []cloud.BaremetalServer
	iter := target.Client.Cloud.Baremetal.Servers.ListAutoPaging(ctx, cloud.BaremetalServerListParams{
		ProjectID: param.NewOpt(target.ProjectID),
		RegionIDs: []int64{target.RegionID},
		Name:      cloud.BaremetalServerListParamsName{Prefix: []string{"tf-test-", "tf_test_"}},
	})
	for iter.Next() {
		server := iter.Current()
		sweep.RecordListed(resourceType, 1)
		if !server.JSON.ManagedBy.Valid() && sweep.ShouldSweep(resourceType, server.Name) {
			doomed = append(doomed, server)
		}
	}
	if err := iter.Err(); err != nil {
		if sweep.SkipSweepError(err) {
			log.Printf("[WARN] Skipping bare metal server sweep: %s", err)
			return nil
		}
		return fmt.Errorf("error listing bare metal servers: %w", err)
	}

	for _, server := range doomed {
		log.Printf("[INFO] Deleting bare metal server: %s (%s)", server.Name, server.ID)
		if err := target.Client.Cloud.Baremetal.Servers.DeleteAndPoll(ctx, server.ID, cloud.BaremetalServerDeleteParams{
			ProjectID: param.NewOpt(target.ProjectID),
		}); err != nil {
			sweep.RecordFailure(resourceType, server.Name, err)
			continue
		}
		sweep.RecordDeleted(resourceType, server.Name)
	}

	return nil
}
