resource "gcore_cloud_port" "public" {
  project_id = 1
  region_id  = 1

  security_group_ids = []
}

variable "admin_password" {
  type      = string
  sensitive = true
}

# Create a Windows bare metal server. A Windows image needs a Windows flavor and a password.
resource "gcore_cloud_baremetal_server" "windows" {
  project_id = 1
  region_id  = 1

  name        = "my-windows-bare-metal"
  flavor_name = "bm1w-hf-medium"
  image_id    = "408a0e4d-6a28-4bae-93fa-f738d964f555"
  password_wo         = var.admin_password
  password_wo_version = 1

  interfaces = [
    { port_id = gcore_cloud_port.public.id },
  ]
}
