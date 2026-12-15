resource "gcore_cloud_baremetal_server" "example_cloud_baremetal_server" {
  project_id = 1
  flavor_name = "bm2-hf-medium"
  image_id = "2fa8c5b1-1234-4abc-9def-0123456789ab"
  interfaces = [{
    port_id = "75757793-5e33-4eed-ab5d-9ed5030e57f7"
    port_group = 0
  }]
  region_id = 7
  name = "bm-1"
  password = "x"
  ssh_key_id = "21b3c2d5-efe8-4367-99ff-86e1e060d27f"
  tags = {
    my-tag = "my-tag-value"
  }
  user_data = "x"
}
