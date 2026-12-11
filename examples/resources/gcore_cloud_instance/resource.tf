resource "gcore_cloud_instance" "example_cloud_instance" {
  project_id = 1
  region_id  = 1

  name               = "web-1"
  flavor_name        = "g1-standard-2-4"
  boot_volume_id     = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
  interfaces         = [{ port_id = "bbbbbbbb-cccc-dddd-eeee-ffffffffffff" }]
  data_volume_ids    = ["cccccccc-dddd-eeee-ffff-000000000000"]
  placement_group_id = "dddddddd-eeee-ffff-0000-111111111111"
  ssh_key_id         = "eeeeeeee-ffff-0000-1111-222222222222"
  tags = {
    my-tag = "my-tag-value"
  }
}
