package cloud_placement_group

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
	resource.AddTestSweepers("gcore_cloud_placement_group", &resource.Sweeper{
		Name: "gcore_cloud_placement_group",
		F:    sweepCloudPlacementGroups,
	})
}

func sweepCloudPlacementGroups(_ string) error {
	const resourceType = "gcore_cloud_placement_group"
	defer sweep.Finish(resourceType)

	ctx := context.Background()
	target, err := sweep.Resolve(ctx)
	if err != nil {
		return err
	}

	// Collect first, delete second. Deleting while iterating an
	// offset-paginated collection shifts it, so the next offset skips exactly
	// as many items as were removed.
	var doomed []cloud.PlacementGroup
	iter := target.Client.Cloud.PlacementGroups.ListAutoPaging(ctx, cloud.PlacementGroupListParams{
		ProjectID: param.NewOpt(target.ProjectID),
		RegionIDs: []int64{target.RegionID},
		Name:      cloud.PlacementGroupListParamsName{Prefix: []string{"tf-test-", "tf_test_"}},
	})
	for iter.Next() {
		group := iter.Current()
		sweep.RecordListed(resourceType, 1)
		if !group.JSON.ManagedBy.Valid() && sweep.ShouldSweep(resourceType, group.Name) {
			doomed = append(doomed, group)
		}
	}
	if err := iter.Err(); err != nil {
		if sweep.SkipSweepError(err) {
			log.Printf("[WARN] Skipping placement group sweep: %s", err)
			return nil
		}
		return fmt.Errorf("error listing placement groups: %w", err)
	}

	for _, group := range doomed {
		log.Printf("[INFO] Deleting placement group: %s (%s)", group.Name, group.ID)
		if err := target.Client.Cloud.PlacementGroups.DeleteAndPoll(ctx, group.ID, cloud.PlacementGroupDeleteParams{
			ProjectID: param.NewOpt(target.ProjectID),
		}); err != nil {
			sweep.RecordFailure(resourceType, group.Name, err)
			continue
		}
		sweep.RecordDeleted(resourceType, group.Name)
	}

	return nil
}
