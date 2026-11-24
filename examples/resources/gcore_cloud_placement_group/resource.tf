resource "gcore_cloud_placement_group" "example_cloud_placement_group" {
  project_id = 1
  name = "web-affinity"
  policy = "anti-affinity"
  region_id = 5
}
