resource "gcore_cloud_port" "example_cloud_port" {
  project_id = 1
  region_id = 1
  allowed_address_pairs = [{
    ip_address = "192.168.123.20"
  }]
  ip_assignments = [{
    subnet_id = "b39792c3-3160-4356-912e-ba396c95cdcf"
    ip_address = "192.168.123.20"
  }]
  network_id = "bc688791-f1b0-44eb-97d4-07697294b1e1"
  port_security_enabled = true
  security_group_ids = ["351b0dd7-ca09-431c-be53-935db3785067"]
  tags = {
    my-tag = "my-tag-value"
  }
}
