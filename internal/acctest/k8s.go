package acctest

import "fmt"

// K8SVersionRef is the Terraform expression that holds the Kubernetes version
// tests give to a cluster. K8SVersionConfig declares it.
const K8SVersionRef = "local.k8s_version"

// K8SVersionPattern matches a Kubernetes version as the API reports it, such
// as "v1.34.13".
const K8SVersionPattern = `^v\d+\.\d+\.\d+$`

// K8SVersionConfig returns HCL that reads the Kubernetes versions new clusters
// can use in the configured project and region, and keeps the newest one in
// local.k8s_version.
//
// Tests resolve the version through the gcore_cloud_k8s_versions data source
// because the API retires old versions: a hardcoded version breaks once the API
// stops accepting it. The newest version is the last one to be retired.
//
// Prepend it to any test config that creates a cluster.
func K8SVersionConfig() string {
	return fmt.Sprintf(`
data "gcore_cloud_k8s_versions" "latest" {
  project_id = %s
  region_id  = %s
}

locals {
  # Key each version by its zero-padded numbers so that v1.34.13 sorts after v1.34.9.
  k8s_versions_by_key = {
    for v in data.gcore_cloud_k8s_versions.latest.items :
    format("%%05d.%%05d.%%05d", [for p in split(".", trimprefix(v.version, "v")) : tonumber(p)]...) => v.version
  }
  k8s_version = local.k8s_versions_by_key[reverse(sort(keys(local.k8s_versions_by_key)))[0]]
}
`, ProjectID(), RegionID())
}
