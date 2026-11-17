package cloud_instance

import (
	"context"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/option"
	"github.com/G-Core/gcore-go/packages/param"

	"github.com/G-Core/terraform-provider-gcore/internal/logging"
)

// placementGroupMembership lists the region's placement groups and returns the
// group that has the instance as a member, or "" when it is in none, and
// whether targetID exists. The instance GET never returns its group, and
// servergroup_id in state goes stale when membership changes outside
// Terraform, so the group member lists are the only source of truth
func placementGroupMembership(ctx context.Context, client *gcore.Client, instanceID, targetID string, data *CloudInstanceModel) (current string, targetExists bool, err error) {
	params := cloud.PlacementGroupListParams{}
	if !data.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
	}
	if !data.RegionID.IsNull() {
		params.RegionID = param.NewOpt(data.RegionID.ValueInt64())
	}

	var groups []cloud.PlacementGroup
	iter := client.Cloud.PlacementGroups.ListAutoPaging(ctx, params, option.WithMiddleware(logging.Middleware(ctx)))
	for iter.Next() {
		groups = append(groups, iter.Current())
	}
	if err := iter.Err(); err != nil {
		return "", false, err
	}

	current, targetExists = findPlacementGroupMembership(groups, instanceID, targetID)

	return current, targetExists, nil
}

// findPlacementGroupMembership is the lookup behind placementGroupMembership,
// kept separate so tests can run it without the API
func findPlacementGroupMembership(groups []cloud.PlacementGroup, instanceID, targetID string) (current string, targetExists bool) {
	for _, group := range groups {
		if group.ServergroupID == targetID {
			targetExists = true
		}
		for _, member := range group.Instances {
			if member.InstanceID == instanceID {
				current = group.ServergroupID
			}
		}
	}

	return current, targetExists
}
