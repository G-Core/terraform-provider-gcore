# Create a private network and subnet
resource "gcore_cloud_network" "network" {
  project_id = 1
  region_id  = 1
  name       = "my-network"
  type       = "vlan"
}

resource "gcore_cloud_network_subnet" "subnet" {
  project_id      = 1
  region_id       = 1
  name            = "my-subnet"
  cidr            = "192.168.10.0/24"
  network_id      = gcore_cloud_network.network.id
  dns_nameservers = ["8.8.4.4", "1.1.1.1"]
}

# Connect the subnet to a router with an external gateway.
# A floating IP needs this to reach the private subnet.
resource "gcore_cloud_network_router" "router" {
  project_id = 1
  region_id  = 1
  name       = "my-router"

  # Without network_id, the platform picks the external network
  external_gateway_info = { enable_snat = true }

  interfaces = [{ subnet_id = gcore_cloud_network_subnet.subnet.id }]
}

# Create an SSH key for baremetal server access
resource "gcore_cloud_ssh_key" "my_key" {
  project_id = 1
  name       = "my-keypair"
  public_key = "ssh-ed25519 ...your public key... user@example.com"
}

# Create a baremetal server on the private subnet with a new floating IP for external access
resource "gcore_cloud_baremetal_server" "server_with_floating_ip" {
  project_id   = 1
  region_id    = 1
  flavor       = "bm1-infrastructure-small"
  name         = "my-bare-metal"
  image_id     = "0f25a566-91a4-4507-aa42-bdd732fb998d"
  ssh_key_name = gcore_cloud_ssh_key.my_key.name

  interfaces = [{
    type       = "subnet"
    network_id = gcore_cloud_network.network.id
    subnet_id  = gcore_cloud_network_subnet.subnet.id

    floating_ip = { source = "new" }
  }]

  # The floating IP needs the router to reach the subnet
  depends_on = [gcore_cloud_network_router.router]
}
