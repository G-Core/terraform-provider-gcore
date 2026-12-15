# Create a port with a chosen IPv4 address and a chosen IPv6 address of one network.
resource "gcore_cloud_port" "dual_stack" {
  project_id = 1
  region_id  = 1

  network_id = gcore_cloud_network.private.id
  ip_assignments = [
    { subnet_id = gcore_cloud_network_subnet.ipv4.id, ip_address = "172.16.0.20" },
    { subnet_id = gcore_cloud_network_subnet.ipv6.id, ip_address = "fd00::20" },
  ]
}
