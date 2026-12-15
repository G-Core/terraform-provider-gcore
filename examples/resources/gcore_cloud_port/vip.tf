# Share a virtual IP (VIP) between two ports, for example for keepalived.
# The VIP port owns the address. Each target port lists it in allowed_address_pairs.
# The references make Terraform create the VIP port first and delete it last.
resource "gcore_cloud_port" "vip" {
  project_id = 1
  region_id  = 1

  network_id     = gcore_cloud_network.private.id
  ip_assignments = [{ subnet_id = gcore_cloud_network_subnet.ipv4.id, ip_address = "172.16.0.100" }]
}

resource "gcore_cloud_port" "node" {
  count = 2

  project_id = 1
  region_id  = 1

  network_id     = gcore_cloud_network.private.id
  ip_assignments = [{ subnet_id = gcore_cloud_network_subnet.ipv4.id }]
  allowed_address_pairs = [
    { ip_address = gcore_cloud_port.vip.ip_assignments[0].ip_address },
  ]
}
