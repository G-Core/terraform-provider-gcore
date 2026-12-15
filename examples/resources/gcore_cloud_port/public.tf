# Create a port with one public IPv4 address.
# Without network_id the port goes to the public network of the region.
resource "gcore_cloud_port" "public" {
  project_id = 1
  region_id  = 1
}

output "public_ip" {
  value = gcore_cloud_port.public.ip_assignments[0].ip_address
}
