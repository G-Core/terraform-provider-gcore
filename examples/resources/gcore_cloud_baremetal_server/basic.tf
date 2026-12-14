# Create a port with one public IPv4 address for the server.
# A bare metal server without a DPU does not accept a port with security groups.
resource "gcore_cloud_port" "public" {
  project_id = 1
  region_id  = 1

  security_group_ids = []
}

resource "gcore_cloud_ssh_key" "my_key" {
  project_id = 1
  name       = "my-key"
  public_key = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIHC+LRoxnS/E4cvSzW3hJwRxMCTbhtz+o+9iNl6oOnDS my-key"
}

# Create a bare metal server with one public interface.
resource "gcore_cloud_baremetal_server" "server" {
  project_id = 1
  region_id  = 1

  name        = "my-bare-metal"
  flavor_name = "bm1-hf-medium"
  image_id    = "0f25a566-91a4-4507-aa42-bdd732fb998d"
  ssh_key_id  = gcore_cloud_ssh_key.my_key.id

  interfaces = [
    { port_id = gcore_cloud_port.public.id },
  ]

  tags = {
    environment = "production"
  }
}

output "public_ip" {
  value = gcore_cloud_port.public.ip_assignments[0].ip_address
}
