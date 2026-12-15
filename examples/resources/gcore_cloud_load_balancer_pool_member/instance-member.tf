resource "gcore_cloud_network" "instance_member_private_network" {
  project_id = 1
  region_id  = 1

  name = "my-private-network"
}

resource "gcore_cloud_network_subnet" "instance_member_private_subnet" {
  project_id = 1
  region_id  = 1

  cidr       = "10.0.0.0/24"
  name       = "my-private-network-subnet"
  network_id = gcore_cloud_network.instance_member_private_network.id
}

resource "gcore_cloud_port" "instance_member" {
  project_id = 1
  region_id  = 1

  network_id = gcore_cloud_network.instance_member_private_network.id
  ip_assignments = [{
    subnet_id  = gcore_cloud_network_subnet.instance_member_private_subnet.id
    ip_address = "10.0.0.11"
  }]
  security_group_ids = ["your-security-group-id"]
}

resource "gcore_cloud_volume" "instance_member_volume" {
  project_id = 1
  region_id  = 1

  name      = "boot volume"
  source    = "image"
  type_name = "ssd_hiiops"
  size      = 10
  image_id  = "your-ubuntu-image-id"
}

resource "gcore_cloud_instance" "instance_member" {
  project_id = 1
  region_id  = 1

  name           = "my-backend"
  flavor_name    = "g1-standard-1-2"
  boot_volume_id = gcore_cloud_volume.instance_member_volume.id
  interfaces     = [{ port_id = gcore_cloud_port.instance_member.id }]
}

resource "gcore_cloud_load_balancer_pool_member" "instance_member" {
  project_id = 1
  region_id  = 1

  pool_id = gcore_cloud_load_balancer_pool.http.id

  address       = gcore_cloud_port.instance_member.ip_assignments[0].ip_address
  subnet_id     = gcore_cloud_network_subnet.instance_member_private_subnet.id
  protocol_port = 80
  weight        = 1

  # The member is bound to the port's address, not to the instance. This keeps the
  # member from being created before the instance is attached to that port.
  depends_on = [gcore_cloud_instance.instance_member]
}
