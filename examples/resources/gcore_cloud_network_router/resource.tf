resource "gcore_cloud_network_router" "example_cloud_network_router" {
  project_id = 1
  region_id = 1
  name = "my_wonderful_router"
  external_gateway_info = {
    enable_snat = true
    network_id = "3d1e9779-b8ad-4c8e-a1a4-0a03671f07f7"
  }
  interfaces = [{
    subnet_id = "3ed9e2ce-f906-47fb-ba32-c25a3f63df4f"
  }]
  routes = [{
    destination = "10.0.3.0/24"
    nexthop = "10.0.0.13"
  }]
}
