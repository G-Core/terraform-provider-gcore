# Create a private network with an IPv4 subnet and an IPv6 subnet for the port examples
resource "gcore_cloud_network" "private" {
  project_id = 1
  region_id  = 1

  name = "my-private-network"
}

resource "gcore_cloud_network_subnet" "ipv4" {
  project_id = 1
  region_id  = 1

  network_id = gcore_cloud_network.private.id
  name       = "my-private-network-ipv4"
  cidr       = "172.16.0.0/24"
}

resource "gcore_cloud_network_subnet" "ipv6" {
  project_id = 1
  region_id  = 1

  network_id = gcore_cloud_network.private.id
  name       = "my-private-network-ipv6"
  cidr       = "fd00::/120"
}
