# Create an instance with a public IPv4 address and a public IPv6 address on one port.
# The external network is shared, so the data sources list it with owned_by = "any".
data "gcore_cloud_networks" "external" {
  project_id = 1
  region_id  = 1

  external = true
  owned_by = "any"
}

data "gcore_cloud_network_subnets" "external" {
  project_id = 1
  region_id  = 1

  network_id = data.gcore_cloud_networks.external.items[0].id
  owned_by   = "any"
}

locals {
  external_subnets = data.gcore_cloud_network_subnets.external.items
  ipv4_subnet_id   = [for s in local.external_subnets : s.id if s.ip_version == 4 && s.available_ips > 0][0]
  ipv6_subnet_id   = [for s in local.external_subnets : s.id if s.ip_version == 6][0]
}

resource "gcore_cloud_port" "dual_stack" {
  project_id = 1
  region_id  = 1

  network_id = data.gcore_cloud_networks.external.items[0].id
  ip_assignments = [
    { subnet_id = local.ipv4_subnet_id },
    { subnet_id = local.ipv6_subnet_id },
  ]

  lifecycle {
    # The first IPv4 subnet with free addresses can change later. Keep the addresses of the port.
    ignore_changes = [ip_assignments]
  }
}

resource "gcore_cloud_instance" "dual_stack" {
  project_id = 1
  region_id  = 1

  name           = "my-instance"
  flavor_name    = "g1-standard-2-4"
  boot_volume_id = gcore_cloud_volume.boot.id
  ssh_key_id     = gcore_cloud_ssh_key.my_key.id
  interfaces     = [{ port_id = gcore_cloud_port.dual_stack.id }]
}

output "addresses" {
  value = [for a in gcore_cloud_port.dual_stack.ip_assignments : a.ip_address]
}
