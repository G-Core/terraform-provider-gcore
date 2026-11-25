resource "gcore_cloud_load_balancer" "example_cloud_load_balancer" {
  project_id    = 1
  region_id     = 7
  name          = "new_load_balancer"
  flavor        = "lb1-1-2"
  vip_ip_family = "ipv4"
  logging = {
    destination_region_id = 1
    enabled               = true
    retention_policy = {
      period = 45
    }
    topic_name = "my-log-name"
  }
  tags = {
    my-tag = "my-tag-value"
  }
}
