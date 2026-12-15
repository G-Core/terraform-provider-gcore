data "gcore_cloud_ports" "example_cloud_ports" {
  project_id = 1
  attached = true
  attached_to_resource_ids = ["string"]
  attached_to_resource_types = ["baremetal_server"]
  created_at = {
    gt = "2019-12-27T18:11:19.117Z"
    gte = "2019-12-27T18:11:19.117Z"
    lt = "2019-12-27T18:11:19.117Z"
    lte = "2019-12-27T18:11:19.117Z"
  }
  ids = ["string"]
  ip_address = {
    contains = ["string"]
    exact = ["string"]
  }
  managed = true
  managed_by = "file_share"
  managed_by_resource_ids = ["string"]
  managed_by_resource_names = ["string"]
  network_ids = ["string"]
  public = true
  region_ids = [0]
  security_group_ids = ["string"]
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
