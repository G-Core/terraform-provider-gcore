# The port keeps its public address after the load balancer is destroyed.
# You can then use the port for another load balancer.
resource "gcore_cloud_port" "public_lb_vip" {
  project_id = 1
  region_id  = 1

  # The load balancer rejects a VIP port with security groups, and then adds its own group to the port.
  security_group_ids = []
  lifecycle {
    ignore_changes = [security_group_ids]
  }
}

resource "gcore_cloud_load_balancer" "public_lb_with_port" {
  project_id = 1
  region_id  = 1

  name        = "My first public load balancer with its own port"
  flavor      = "lb1-1-2"
  vip_port_id = gcore_cloud_port.public_lb_vip.id
}

output "public_lb_with_port" {
  value = gcore_cloud_load_balancer.public_lb_with_port.vip_address
}
