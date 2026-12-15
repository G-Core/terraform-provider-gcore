# Read a port by its UUID. The port can be in any region of the project.
data "gcore_cloud_port" "example_cloud_port" {
  project_id = 1
  port_id    = "1f0ca628-a73b-42c0-bdac-7b10d023e097"
}

output "port_region_id" {
  value = data.gcore_cloud_port.example_cloud_port.region_id
}
