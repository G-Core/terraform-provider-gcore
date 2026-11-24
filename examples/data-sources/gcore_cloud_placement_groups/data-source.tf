data "gcore_cloud_placement_groups" "example_cloud_placement_groups" {
  project_id = 1
  ids = ["47003067-550a-4f17-93b6-81ee16ba061e"]
  managed = false
  managed_by = "system"
  member_ids = ["6c6aa80f-7836-4dc2-a2ae-125e248be476"]
  name = {
    contains = ["string"]
    exact = ["string"]
    prefix = ["string"]
    suffix = ["string"]
  }
  policies = ["anti-affinity"]
  region_ids = [1, 5]
}
