# Create an instance with a public port and a port in a private subnet.
# The order of interfaces is the NIC order.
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

resource "gcore_cloud_port" "public" {
  project_id = 1
  region_id  = 1
}

resource "gcore_cloud_port" "private" {
  project_id = 1
  region_id  = 1

  network_id     = gcore_cloud_network.private.id
  ip_assignments = [{ subnet_id = gcore_cloud_network_subnet.private.id }]
}

resource "gcore_cloud_instance" "two_interfaces" {
  project_id = 1
  region_id  = 1

  name           = "my-instance"
  flavor_name    = "g1-standard-2-4"
  boot_volume_id = gcore_cloud_volume.boot.id
  ssh_key_id     = gcore_cloud_ssh_key.my_key.id
  interfaces = [
    { port_id = gcore_cloud_port.public.id },
    { port_id = gcore_cloud_port.private.id },
  ]
}
