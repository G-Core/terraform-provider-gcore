# Create a security group that allows SSH, HTTP and HTTPS, and apply it to the port of the instance.
# Security groups belong to the port, not to the instance.
resource "gcore_cloud_security_group" "web_server" {
  project_id = 1
  region_id  = 1

  name = "web-server"
}

resource "gcore_cloud_security_group_rule" "ingress" {
  for_each = { ssh = 22, http = 80, https = 443 }

  project_id        = 1
  region_id         = 1
  security_group_id = gcore_cloud_security_group.web_server.id
  direction         = "ingress"
  ethertype         = "IPv4"
  protocol          = "tcp"
  port_range_min    = each.value
  port_range_max    = each.value
  description       = "Allow ${each.key}"
}

resource "gcore_cloud_port" "web" {
  project_id = 1
  region_id  = 1

  security_group_ids = [gcore_cloud_security_group.web_server.id]
}

resource "gcore_cloud_instance" "web" {
  project_id = 1
  region_id  = 1

  name           = "my-web-server"
  flavor_name    = "g1-standard-2-4"
  boot_volume_id = gcore_cloud_volume.boot.id
  ssh_key_id     = gcore_cloud_ssh_key.my_key.id
  interfaces     = [{ port_id = gcore_cloud_port.web.id }]
}
