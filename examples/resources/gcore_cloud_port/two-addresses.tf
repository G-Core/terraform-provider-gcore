# Get two addresses from one subnet. Each entry gives one address.
resource "gcore_cloud_port" "two_addresses" {
  project_id = 1
  region_id  = 1

  network_id = gcore_cloud_network.private.id
  ip_assignments = [
    { subnet_id = gcore_cloud_network_subnet.ipv4.id },
    { subnet_id = gcore_cloud_network_subnet.ipv4.id },
  ]
}

output "two_addresses" {
  value = [for a in gcore_cloud_port.two_addresses.ip_assignments : a.ip_address]
}
