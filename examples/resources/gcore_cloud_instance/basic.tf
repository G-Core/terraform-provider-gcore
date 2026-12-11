# Create a port with a public IPv4 address, then an instance on it.
# The port keeps its address when the instance is replaced or deleted.
resource "gcore_cloud_port" "public" {
  project_id = 1
  region_id  = 1
}

resource "gcore_cloud_instance" "basic" {
  project_id = 1
  region_id  = 1

  name           = "my-instance"
  flavor_name    = "g1-standard-2-4"
  boot_volume_id = gcore_cloud_volume.boot.id
  ssh_key_id     = gcore_cloud_ssh_key.my_key.id
  interfaces     = [{ port_id = gcore_cloud_port.public.id }]
}

output "public_ip" {
  value = gcore_cloud_port.public.ip_assignments[0].ip_address
}
