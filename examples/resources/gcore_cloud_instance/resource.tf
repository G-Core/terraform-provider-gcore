resource "gcore_cloud_instance" "example_cloud_instance" {
  project_id = 1
  boot_volume_id = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
  flavor_name = "g2-standard-32-64"
  interfaces = [{
    port_id = "bbbbbbbb-cccc-dddd-eeee-ffffffffffff"
  }]
  region_id = 7
  data_volume_ids = ["string"]
  name = "web-1"
  password = "x"
  placement_group_id = "placement_group_id"
  ssh_key_id = "ssh_key_id"
  tags = {
    foo = "my-tag-value"
  }
  user_data = "x"
}
