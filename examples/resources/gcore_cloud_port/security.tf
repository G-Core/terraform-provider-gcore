# Apply a security group to the port.
resource "gcore_cloud_security_group" "web" {
  project_id = 1
  region_id  = 1

  name = "web"
}

resource "gcore_cloud_port" "web" {
  project_id = 1
  region_id  = 1

  network_id         = gcore_cloud_network.private.id
  ip_assignments     = [{ subnet_id = gcore_cloud_network_subnet.ipv4.id }]
  security_group_ids = [gcore_cloud_security_group.web.id]
}

# Turn off port security for a router or NAT appliance.
# Clear the security groups and the address pairs in the same change.
resource "gcore_cloud_port" "router" {
  project_id = 1
  region_id  = 1

  network_id            = gcore_cloud_network.private.id
  ip_assignments        = [{ subnet_id = gcore_cloud_network_subnet.ipv4.id }]
  port_security_enabled = false
  security_group_ids    = []
  allowed_address_pairs = []
}
