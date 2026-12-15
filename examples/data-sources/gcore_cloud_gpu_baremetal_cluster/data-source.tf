data "gcore_cloud_gpu_baremetal_cluster" "example_cloud_gpu_baremetal_cluster" {
  project_id = 1
  region_id = 7
  cluster_id = "1aaaab48-10d0-46d9-80cc-85209284ceb4"
}

# Look up a cluster by its attributes instead of its ID.
# Set either cluster_id or find_one_by, not both. Exactly one cluster must match.
data "gcore_cloud_gpu_baremetal_cluster" "by_name" {
  project_id = 1
  region_id = 7
  find_one_by = {
    name = {
      exact = ["my-gpu-cluster"]
    }
  }
}
