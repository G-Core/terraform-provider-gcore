# A bare metal server connects only to private networks of the type `vlan`.
resource "gcore_cloud_network" "private" {
  project_id = 1
  region_id  = 1

  name = "my-bare-metal-network"
  type = "vlan"
}

resource "gcore_cloud_network_subnet" "private" {
  project_id = 1
  region_id  = 1

  network_id = gcore_cloud_network.private.id
  name       = "my-bare-metal-subnet"
  cidr       = "192.168.10.0/24"
}

resource "gcore_cloud_port" "public" {
  project_id = 1
  region_id  = 1

  security_group_ids = []
}

resource "gcore_cloud_port" "private" {
  project_id = 1
  region_id  = 1

  network_id         = gcore_cloud_network.private.id
  ip_assignments     = [{ subnet_id = gcore_cloud_network_subnet.private.id }]
  security_group_ids = []
}

# Create a bare metal server with a public interface and a private interface.
# The first interface is the physical interface of the server and stays for its whole life.
# To add an interface later, add its port at the end of the list.
resource "gcore_cloud_baremetal_server" "server" {
  project_id = 1
  region_id  = 1

  name        = "my-bare-metal"
  flavor_name = "bm1-hf-medium"
  image_id    = "0f25a566-91a4-4507-aa42-bdd732fb998d"

  interfaces = [
    { port_id = gcore_cloud_port.public.id },
    { port_id = gcore_cloud_port.private.id },
  ]
}
