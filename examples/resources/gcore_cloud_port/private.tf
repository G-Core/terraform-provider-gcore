# Create a port in a private subnet. The API picks a free address.
resource "gcore_cloud_port" "private" {
  project_id = 1
  region_id  = 1

  network_id = gcore_cloud_network.private.id
  ip_assignments = [
    { subnet_id = gcore_cloud_network_subnet.ipv4.id },
  ]
}

output "private_ip" {
  value = gcore_cloud_port.private.ip_assignments[0].ip_address
}
