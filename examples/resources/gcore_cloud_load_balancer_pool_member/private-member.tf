resource "gcore_cloud_network" "private_network" {
  project_id = 1
  region_id  = 1

  name = "my-private-network"
}

resource "gcore_cloud_network_subnet" "private_subnet" {
  project_id = 1
  region_id  = 1

  cidr       = "10.0.0.0/24"
  name       = "my-private-network-subnet"
  network_id = gcore_cloud_network.private_network.id
}

resource "gcore_cloud_port" "member" {
  project_id = 1
  region_id  = 1

  network_id = gcore_cloud_network.private_network.id
  ip_assignments = [
    { subnet_id = gcore_cloud_network_subnet.private_subnet.id, ip_address = "10.0.0.10" },
  ]
}

resource "gcore_cloud_load_balancer_pool_member" "private_member" {
  project_id = 1
  region_id  = 1

  pool_id = gcore_cloud_load_balancer_pool.http.id

  address   = gcore_cloud_port.member.ip_assignments[0].ip_address
  subnet_id = gcore_cloud_port.member.ip_assignments[0].subnet_id

  protocol_port = 80
  weight        = 1
}
