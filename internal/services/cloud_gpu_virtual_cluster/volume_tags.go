package cloud_gpu_virtual_cluster

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// plannedVolumeTags returns servers_settings.volumes[].tags by volume index.
func plannedVolumeTags(m *CloudGPUVirtualClusterModel) []*map[string]types.String {
	if m == nil || m.ServersSettings == nil || m.ServersSettings.Volumes == nil {
		return nil
	}
	tags := make([]*map[string]types.String, len(*m.ServersSettings.Volumes))
	for i, vol := range *m.ServersSettings.Volumes {
		if vol != nil {
			tags[i] = vol.Tags
		}
	}
	return tags
}

// setVolumeTags writes the planned volumes[].tags into the state Update
// returns. Volume tags cannot change in place: the servers_settings replace
// check replaces the cluster when a configured tag is added or changed, and
// lets a removed tag (or tags = {}, or tags left out) through. Update sends
// nothing for that, so the volume keeps the tag and Terraform stops managing
// it; the state must still take the planned map, or the apply fails with an
// inconsistent result (Update starts from the prior state).
func setVolumeTags(m *CloudGPUVirtualClusterModel, planned []*map[string]types.String) {
	if m == nil || m.ServersSettings == nil || m.ServersSettings.Volumes == nil {
		return
	}
	for i, vol := range *m.ServersSettings.Volumes {
		if vol != nil && i < len(planned) {
			vol.Tags = planned[i]
		}
	}
}
