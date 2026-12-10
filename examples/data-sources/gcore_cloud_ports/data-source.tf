# List the standalone ports of a project in all regions.
# Without region_ids the list covers every region, even if the provider has a default region.
data "gcore_cloud_ports" "standalone" {
  project_id = 1
  attached   = false
}

# List the ports with the tag env=prod in two regions.
data "gcore_cloud_ports" "prod" {
  project_id = 1
  region_ids = [1, 4]
  tags = {
    env = ["prod"]
  }
}

output "standalone_port_ids" {
  value = [for port in data.gcore_cloud_ports.standalone.items : port.id]
}
