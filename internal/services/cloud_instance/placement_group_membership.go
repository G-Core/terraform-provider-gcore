package cloud_instance

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/option"
	"github.com/G-Core/gcore-go/packages/param"

	"github.com/G-Core/terraform-provider-gcore/internal/logging"
)

// placementGroupMembership reads the global instance because servergroup_id in Terraform state can be stale
func placementGroupMembership(ctx context.Context, client *gcore.Client, instanceID, targetID string, data *CloudInstanceModel) (string, bool, error) {
	var projectID param.Opt[int64]
	if !data.ProjectID.IsNull() {
		projectID = param.NewOpt(data.ProjectID.ValueInt64())
	}
	logRequest := option.WithMiddleware(logging.Middleware(ctx))
	instance, err := client.Cloud.Instances.Get(ctx, instanceID, cloud.InstanceGetParams{ProjectID: projectID}, logRequest)
	var apiErr *gcore.Error
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
		return "", false, fmt.Errorf("instance %s was not found by the global instance API; basic VMs do not support placement groups: %w", instanceID, err)
	}
	if err != nil {
		return "", false, err
	}
	current := instance.PlacementGroupID
	if targetID == "" {
		return current, false, nil
	}
	group, err := client.Cloud.PlacementGroups.Get(ctx, targetID, cloud.PlacementGroupGetParams{ProjectID: projectID}, logRequest)
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
		return current, false, nil
	}
	if err != nil {
		return current, false, err
	}
	return current, group.RegionID == instance.RegionID, nil
}
