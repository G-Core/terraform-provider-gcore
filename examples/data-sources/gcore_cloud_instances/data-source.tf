data "gcore_cloud_instances" "example_cloud_instances" {
  project_id = 1
  created_at = {
    gt = "2019-12-27T18:11:19.117Z"
    gte = "2019-12-27T18:11:19.117Z"
    lt = "2019-12-27T18:11:19.117Z"
    lte = "2019-12-27T18:11:19.117Z"
  }
  flavor_name = {
    contains = ["string"]
    exact = ["string"]
    prefix = ["string"]
    suffix = ["string"]
  }
  ids = ["string"]
  ip_address = {
    contains = ["string"]
    exact = ["string"]
  }
  managed = true
  managed_by = "k8s_cluster"
  managed_by_resource_ids = ["string"]
  managed_by_resource_names = ["string"]
  name = {
    contains = ["string"]
    exact = ["string"]
    prefix = ["string"]
    suffix = ["string"]
  }
  network_ids = ["string"]
  region_ids = [0]
  security_group_ids = ["string"]
  statuses = ["active"]
  subnet_ids = ["string"]
  tag_key = {
    contains = ["string"]
    exact = ["string"]
    prefix = ["string"]
    suffix = ["string"]
  }
  tag_value = {
    contains = ["string"]
    exact = ["string"]
    prefix = ["string"]
    suffix = ["string"]
  }
  tags = {
    env = ["prod"]
  }
  updated_at = {
    gt = "2019-12-27T18:11:19.117Z"
    gte = "2019-12-27T18:11:19.117Z"
    lt = "2019-12-27T18:11:19.117Z"
    lte = "2019-12-27T18:11:19.117Z"
  }
}
