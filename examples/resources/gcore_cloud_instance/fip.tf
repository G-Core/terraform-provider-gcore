# Create an instance on a private port, and make it reachable through a floating IP.
# The floating IP belongs to the port, so it stays when the instance is replaced.
resource "gcore_cloud_network" "private" {
  project_id = 1
  region_id  = 1

  name = "my-network"
}

resource "gcore_cloud_network_subnet" "private" {
  project_id = 1
  region_id  = 1

  network_id = gcore_cloud_network.private.id
  name       = "my-subnet"
  cidr       = "192.168.10.0/24"
}

# Connect the subnet to a router with an external gateway.
# A floating IP needs this to reach the private subnet.
resource "gcore_cloud_network_router" "router" {
  project_id = 1
  region_id  = 1
  name       = "my-router"

  # Without network_id, the platform picks the external network
  external_gateway_info = { enable_snat = true }

  interfaces = [{ subnet_id = gcore_cloud_network_subnet.private.id }]
}

resource "gcore_cloud_port" "private" {
  project_id = 1
  region_id  = 1

  network_id     = gcore_cloud_network.private.id
  ip_assignments = [{ subnet_id = gcore_cloud_network_subnet.private.id }]
}

resource "gcore_cloud_floating_ip" "public" {
  project_id = 1
  region_id  = 1

  port_id          = gcore_cloud_port.private.id
  fixed_ip_address = gcore_cloud_port.private.ip_assignments[0].ip_address

  depends_on = [gcore_cloud_network_router.router]
}

resource "gcore_cloud_instance" "with_floating_ip" {
  project_id = 1
  region_id  = 1

  name           = "my-instance"
  flavor_name    = "g1-standard-2-4"
  boot_volume_id = gcore_cloud_volume.boot.id
  ssh_key_id     = gcore_cloud_ssh_key.my_key.id
  interfaces     = [{ port_id = gcore_cloud_port.private.id }]
}

output "floating_ip" {
  value = gcore_cloud_floating_ip.public.floating_ip_address
}
