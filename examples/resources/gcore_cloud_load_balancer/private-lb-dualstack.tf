resource "gcore_cloud_network" "private_network_dualstack" {
  project_id = 1
  region_id  = 1

  name = "my-private-network-dualstack"
}

resource "gcore_cloud_network_subnet" "private_subnet_ipv4" {
  project_id = 1
  region_id  = 1

  cidr       = "10.0.0.0/24"
  name       = "my-private-network-subnet-ipv4"
  network_id = gcore_cloud_network.private_network_dualstack.id
}

resource "gcore_cloud_network_subnet" "private_subnet_ipv6" {
  project_id = 1
  region_id  = 1

  cidr       = "fd00::/120"
  name       = "my-private-network-subnet-ipv6"
  network_id = gcore_cloud_network.private_network_dualstack.id
}

# A dual-stack port takes one IPv4 and one IPv6 address from the
# network's subnets; the load balancer uses the port as the VIP.
resource "gcore_cloud_port" "private_lb_dualstack_vip" {
  project_id = 1
  region_id  = 1

  network_id = gcore_cloud_network.private_network_dualstack.id
  ip_assignments = [
    { subnet_id = gcore_cloud_network_subnet.private_subnet_ipv4.id },
    { subnet_id = gcore_cloud_network_subnet.private_subnet_ipv6.id },
  ]

  # The load balancer rejects a VIP port with security groups, and then adds its own group to the port.
  security_group_ids = []
  lifecycle {
    ignore_changes = [security_group_ids]
  }
}

resource "gcore_cloud_load_balancer" "private_lb_dualstack" {
  project_id = 1
  region_id  = 1

  name        = "My first private dual stack load balancer"
  flavor      = "lb1-1-2"
  vip_port_id = gcore_cloud_port.private_lb_dualstack_vip.id
}
