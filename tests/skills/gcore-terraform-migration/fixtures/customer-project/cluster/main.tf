resource "gcore_network" "sample" {
  project_id = var.project_id
  region_id  = var.region_id
  name       = "${var.cluster_name}-network"
}

resource "gcore_subnet" "sample" {
  project_id      = var.project_id
  region_id       = var.region_id
  name            = "${var.cluster_name}-subnet"
  network_id      = gcore_network.sample.id
  cidr            = "192.0.2.0/24"
  dns_nameservers = ["192.0.2.53"]
}

resource "gcore_router" "sample" {
  project_id = var.project_id
  region_id  = var.region_id
  name       = "${var.cluster_name}-router"

  external_gateway_info {
    enable_snat = true
  }

  interfaces {
    type      = "subnet"
    subnet_id = gcore_subnet.sample.id
  }
}

resource "gcore_k8sv2" "sample" {
  project_id    = var.project_id
  region_id     = var.region_id
  name          = var.cluster_name
  fixed_network = gcore_network.sample.id
  fixed_subnet  = gcore_subnet.sample.id
  version       = var.k8s_version

  depends_on = [gcore_router.sample]

  pool {
    name                 = "fixture-workers"
    flavor_id            = var.worker_flavor
    min_node_count       = 1
    max_node_count       = 2
    boot_volume_size     = 20
    boot_volume_type     = "standard"
    auto_healing_enabled = true
    servergroup_policy   = "soft-anti-affinity"
  }
}

resource "gcore_reservedfixedip" "sample" {
  project_id = var.project_id
  region_id  = var.region_id
  is_vip     = false
  type       = "external"
}

resource "gcore_floatingip" "sample" {
  project_id = var.project_id
  region_id  = var.region_id
}

output "cluster_id" {
  value = gcore_k8sv2.sample.id
}

output "network_id" {
  value = gcore_network.sample.id
}

output "subnet_id" {
  value = gcore_subnet.sample.id
}

output "ingress_public_ip" {
  value = gcore_reservedfixedip.sample.fixed_ip_address
}

output "sample_floating_ip" {
  value = gcore_floatingip.sample.floating_ip_address
}
