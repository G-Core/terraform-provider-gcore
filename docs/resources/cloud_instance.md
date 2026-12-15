---
page_title: "gcore_cloud_instance Resource - Gcore"
subcategory: ""
description: |-
  Instances are cloud virtual machines that boot from a volume and connect to networks through ports, in any region of the project.
---

# gcore_cloud_instance (Resource)

Instances are cloud virtual machines that boot from a volume and connect to networks through ports, in any region of the project.

An instance belongs to a project and has a UUID. All instance requests use the project route
`/cloud/v1/projects/{project_id}/instances`, without a region. Set `region_id` to choose the region where the
instance is created.

`project_id` and `region_id` are required. The instance does not use the `cloud_project_id` and
`cloud_region_id` of the provider, or the `GCORE_CLOUD_PROJECT_ID` and `GCORE_CLOUD_REGION_ID` environment
variables.

The instance boots from a `gcore_cloud_volume` that you create first, set in `boot_volume_id`. It connects to
networks through `gcore_cloud_port` resources, set in `interfaces`. Security groups and port security belong
to the port. The volumes and ports must be in the region of the instance. The delete of the instance keeps its
volumes, ports and floating IPs.

A change of `name`, `tags`, `flavor_name`, `interfaces`, `data_volume_ids` or `placement_group_id` updates the
instance in place. A change of `flavor_name` resizes the instance. A change of any other argument replaces the
instance.

## Example Usage

The examples use this boot volume and SSH key:

```terraform
# Create the SSH key and the boot volume for the instance examples
resource "gcore_cloud_ssh_key" "my_key" {
  project_id = 1
  name       = "my-keypair"
  public_key = "ssh-ed25519 ...your public key... user@example.com"
}

resource "gcore_cloud_volume" "boot" {
  project_id = 1
  region_id  = 1

  name      = "my-boot-volume"
  source    = "image"
  image_id  = "6dc4e521-0c72-462f-b2d4-306bcf15e227"
  size      = 20
  type_name = "ssd_hiiops"
}
```

### Instance with one public interface

A port without `network_id` is a port in the external network, with a public IPv4 address.

```terraform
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
```

### Instance with two interfaces

The order of `interfaces` is the NIC order. Add a new interface at the end of the list, and remove any
interface. The API does not reorder interfaces.

```terraform
# Create an instance with a public port and a port in a private subnet.
# The order of interfaces is the NIC order.
resource "gcore_cloud_network" "private" {
  project_id = 1
  region_id  = 1

  name = "my-network"
}

resource "gcore_cloud_network_subnet" "private" {
  project_id = 1
  region_id  = 1

  network_id = gcore_cloud_network.private.id
  name       = "my-subnet"
  cidr       = "192.168.10.0/24"
}

resource "gcore_cloud_port" "public" {
  project_id = 1
  region_id  = 1
}

resource "gcore_cloud_port" "private" {
  project_id = 1
  region_id  = 1

  network_id     = gcore_cloud_network.private.id
  ip_assignments = [{ subnet_id = gcore_cloud_network_subnet.private.id }]
}

resource "gcore_cloud_instance" "two_interfaces" {
  project_id = 1
  region_id  = 1

  name           = "my-instance"
  flavor_name    = "g1-standard-2-4"
  boot_volume_id = gcore_cloud_volume.boot.id
  ssh_key_id     = gcore_cloud_ssh_key.my_key.id
  interfaces = [
    { port_id = gcore_cloud_port.public.id },
    { port_id = gcore_cloud_port.private.id },
  ]
}
```

### Dual-stack public interface

The port gets a public IPv4 and a public IPv6 address, one from each subnet of the external network.
Choose an IPv4 subnet with free addresses. A port without `ip_assignments` gets only an IPv4 address.

```terraform
# Create an instance with a public IPv4 address and a public IPv6 address on one port.
# The external network is shared, so the data sources list it with owned_by = "any".
data "gcore_cloud_networks" "external" {
  project_id = 1
  region_id  = 1

  external = true
  owned_by = "any"
}

data "gcore_cloud_network_subnets" "external" {
  project_id = 1
  region_id  = 1

  network_id = data.gcore_cloud_networks.external.items[0].id
  owned_by   = "any"
}

locals {
  external_subnets = data.gcore_cloud_network_subnets.external.items
  ipv4_subnet_id   = [for s in local.external_subnets : s.id if s.ip_version == 4 && s.available_ips > 0][0]
  ipv6_subnet_id   = [for s in local.external_subnets : s.id if s.ip_version == 6][0]
}

resource "gcore_cloud_port" "dual_stack" {
  project_id = 1
  region_id  = 1

  network_id = data.gcore_cloud_networks.external.items[0].id
  ip_assignments = [
    { subnet_id = local.ipv4_subnet_id },
    { subnet_id = local.ipv6_subnet_id },
  ]

  lifecycle {
    # The first IPv4 subnet with free addresses can change later. Keep the addresses of the port.
    ignore_changes = [ip_assignments]
  }
}

resource "gcore_cloud_instance" "dual_stack" {
  project_id = 1
  region_id  = 1

  name           = "my-instance"
  flavor_name    = "g1-standard-2-4"
  boot_volume_id = gcore_cloud_volume.boot.id
  ssh_key_id     = gcore_cloud_ssh_key.my_key.id
  interfaces     = [{ port_id = gcore_cloud_port.dual_stack.id }]
}

output "addresses" {
  value = [for a in gcore_cloud_port.dual_stack.ip_assignments : a.ip_address]
}
```

### Instance with floating IP

The floating IP belongs to the port, so it stays attached when the instance is replaced or deleted.

```terraform
# Create an instance on a private port, and make it reachable through a floating IP.
# The floating IP belongs to the port, so it stays when the instance is replaced.
resource "gcore_cloud_network" "private" {
  project_id = 1
  region_id  = 1

  name = "my-network"
}

resource "gcore_cloud_network_subnet" "private" {
  project_id = 1
  region_id  = 1

  network_id = gcore_cloud_network.private.id
  name       = "my-subnet"
  cidr       = "192.168.10.0/24"
}

# Connect the subnet to a router with an external gateway.
# A floating IP needs this to reach the private subnet.
resource "gcore_cloud_network_router" "router" {
  project_id = 1
  region_id  = 1
  name       = "my-router"

  # Without network_id, the platform picks the external network
  external_gateway_info = { enable_snat = true }

  interfaces = [{ subnet_id = gcore_cloud_network_subnet.private.id }]
}

resource "gcore_cloud_port" "private" {
  project_id = 1
  region_id  = 1

  network_id     = gcore_cloud_network.private.id
  ip_assignments = [{ subnet_id = gcore_cloud_network_subnet.private.id }]
}

resource "gcore_cloud_floating_ip" "public" {
  project_id = 1
  region_id  = 1

  port_id          = gcore_cloud_port.private.id
  fixed_ip_address = gcore_cloud_port.private.ip_assignments[0].ip_address

  depends_on = [gcore_cloud_network_router.router]
}

resource "gcore_cloud_instance" "with_floating_ip" {
  project_id = 1
  region_id  = 1

  name           = "my-instance"
  flavor_name    = "g1-standard-2-4"
  boot_volume_id = gcore_cloud_volume.boot.id
  ssh_key_id     = gcore_cloud_ssh_key.my_key.id
  interfaces     = [{ port_id = gcore_cloud_port.private.id }]
}

output "floating_ip" {
  value = gcore_cloud_floating_ip.public.floating_ip_address
}
```

### Instance with custom security group

The port sets the security group of the interface.

```terraform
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
```

### Instance with data volumes and a placement group

A change of `data_volume_ids` attaches and detaches volumes in place. Set `data_volume_ids = []` to detach all
data volumes. Do not also set `instance_id_to_attach_to` on these volumes: the volume and the instance would
both manage the attachment.

```terraform
# Create an instance with two data volumes in an anti-affinity placement group.
# A change of data_volume_ids attaches and detaches volumes in place.
resource "gcore_cloud_volume" "data" {
  count = 2

  project_id = 1
  region_id  = 1

  name      = "my-data-volume-${count.index}"
  source    = "new-volume"
  size      = 50
  type_name = "standard"
}

resource "gcore_cloud_placement_group" "spread" {
  project_id = 1
  region_id  = 1

  name   = "my-placement-group"
  policy = "anti-affinity"
}

resource "gcore_cloud_port" "public" {
  project_id = 1
  region_id  = 1
}

resource "gcore_cloud_instance" "with_data" {
  project_id = 1
  region_id  = 1

  name               = "my-instance"
  flavor_name        = "g1-standard-2-4"
  boot_volume_id     = gcore_cloud_volume.boot.id
  ssh_key_id         = gcore_cloud_ssh_key.my_key.id
  interfaces         = [{ port_id = gcore_cloud_port.public.id }]
  data_volume_ids    = gcore_cloud_volume.data[*].id
  placement_group_id = gcore_cloud_placement_group.spread.id
}
```

### Windows instance

Terraform does not store the write-only `password_wo`. To replace the instance with a new password, change the
password and increment `password_wo_version`.

```terraform
# Create a Windows instance. A Windows image needs a password.
# Terraform does not store password_wo. To set a new password, change it and increment
# password_wo_version. The instance is replaced.
variable "windows_password" {
  type      = string
  sensitive = true
}

resource "gcore_cloud_volume" "windows_boot" {
  project_id = 1
  region_id  = 1

  name      = "my-windows-boot-volume"
  source    = "image"
  image_id  = "a2c1681c-94e0-4aab-8fa3-09a8e662d4c0"
  size      = 50
  type_name = "ssd_hiiops"
}

resource "gcore_cloud_port" "windows" {
  project_id = 1
  region_id  = 1
}

resource "gcore_cloud_instance" "windows" {
  project_id = 1
  region_id  = 1

  name                = "my-windows-instance"
  flavor_name         = "g1w-standard-4-8"
  boot_volume_id      = gcore_cloud_volume.windows_boot.id
  password_wo         = var.windows_password
  password_wo_version = 1
  interfaces          = [{ port_id = gcore_cloud_port.windows.id }]
}
```

### Windows instance with two users

The `user_data` script adds a second user during provisioning.

```terraform
# Create a Windows instance and add a second user with a PowerShell script in user_data.
# The password sets the Admin user. Keep passwords out of the configuration in production.
variable "windows_password" {
  type      = string
  sensitive = true
}

variable "second_user_password" {
  type      = string
  sensitive = true
}

resource "gcore_cloud_volume" "windows_boot" {
  project_id = 1
  region_id  = 1

  name      = "my-windows-boot-volume"
  source    = "image"
  image_id  = "a2c1681c-94e0-4aab-8fa3-09a8e662d4c0"
  size      = 50
  type_name = "ssd_hiiops"
}

resource "gcore_cloud_port" "windows" {
  project_id = 1
  region_id  = 1
}

resource "gcore_cloud_instance" "windows_with_user_data" {
  project_id = 1
  region_id  = 1

  name                = "my-windows-instance"
  flavor_name         = "g1w-standard-4-8"
  boot_volume_id      = gcore_cloud_volume.windows_boot.id
  password_wo         = var.windows_password
  password_wo_version = 1
  interfaces          = [{ port_id = gcore_cloud_port.windows.id }]
  user_data = base64encode(<<-EOT
    <powershell>
    $Password = ConvertTo-SecureString "${var.second_user_password}" -AsPlainText -Force
    New-LocalUser "SecondUser" -Password $Password
    Add-LocalGroupMember -Group "Remote Desktop Users" -Member "SecondUser"
    </powershell>
  EOT
  )
}
```

## Migrate from the region API

Earlier `2.0.0` pre-releases created the instance through the region API, with inline volumes and interfaces.
The resource keeps its name and the instance keeps its UUID. Update the configuration:

- Set `project_id` and `region_id`. The instance no longer takes them from the provider.
- Rename `flavor` to `flavor_name`, and `servergroup_id` to `placement_group_id`.
- Replace `ssh_key_name` with `ssh_key_id`, the ID of a `gcore_cloud_ssh_key`.
- Remove `username`, `name_template`, `allow_app_ports`, `configuration` and `vm_state`.
- Replace `volumes` with `boot_volume_id` and `data_volume_ids`. Import each volume of the instance as a
  `gcore_cloud_volume`.
- Replace each `interfaces` entry with `{ port_id = ... }`, in the same order. Import each port of the instance
  as a `gcore_cloud_port`, and move `security_groups` to `security_group_ids` on the port. The data source
  `gcore_cloud_instance` lists the port IDs in `interfaces`.
- A floating IP stays attached to its port. To manage it, import it as a `gcore_cloud_floating_ip`.

```terraform
import {
  to = gcore_cloud_volume.boot
  id = "<project_id>/<region_id>/<volume_id>"
}

import {
  to = gcore_cloud_port.public
  id = "<project_id>/<port_id>"
}

resource "gcore_cloud_volume" "boot" {
  project_id = 1
  region_id  = 1
  name       = "my-boot-volume"
  source     = "image"
  image_id   = "0f25a566-91a4-4507-aa42-bdd732fb998d"
  size       = 10
}

resource "gcore_cloud_port" "public" {
  project_id = 1
  region_id  = 1
}

resource "gcore_cloud_instance" "instance" {
  project_id     = 1
  region_id      = 1
  name           = "my-instance"
  flavor_name    = "g1-standard-2-4"
  boot_volume_id = gcore_cloud_volume.boot.id
  interfaces     = [{ port_id = gcore_cloud_port.public.id }]
}
```

Run `terraform plan`. The plan imports the volumes and ports and changes nothing on the instance. An instance
that was created with `user_data` or `password_wo` needs `ignore_changes`, see the import section.

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `boot_volume_id` (String) Pre-created boot volume UUID.
- `flavor_name` (String) Name of an instance flavor with no GPU. Use `GET /v1/projects/{project_id}/instances/flavors` to list them.
- `interfaces` (Attributes List) Pre-created ports to attach, in NIC/boot order. (see [below for nested schema](#nestedatt--interfaces))
- `project_id` (Number) Project ID.
- `region_id` (Number) Region to provision the instance in.

### Optional

> **NOTE**: [Write-only arguments](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments) are supported in Terraform 1.11 and later.

- `data_volume_ids` (List of String) Pre-created data volume UUIDs to attach.
- `name` (String) Instance name. If you omit it, the name template of the account gives the name. Without a template, the name is generated. The account can forbid custom names. Then the name must be equal to the name that the template gives.
- `password_wo` (String, Sensitive, [Write-only](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments)) Password of the default user. No response returns it. A Windows image needs a password. For a Windows image, the create checks these rules: the password has a minimum of 6 characters, it contains no word 'admin', and it contains 3 of these character types: digits, lowercase letters, uppercase letters, other characters. For a Linux image, the password enables SSH login with a password. Send `password` or `user_data`, not both.
- `password_wo_version` (Number) Instance password write-only version. Used to trigger updates of the write-only password field.
- `placement_group_id` (String) Pre-created placement group UUID for affinity/anti-affinity.
- `ssh_key_id` (String) ID of the SSH key to add to the default user.
- `tags` (Map of String) Customer-owned key-value tags.
- `user_data` (String, Sensitive) cloud-init user data, raw or base64. Up to 65535 bytes once decoded.

### Read-Only

- `created_at` (String) Datetime when the instance was created.
- `id` (String) The ID of this resource.
- `managed_by` (Attributes) Service managing this instance, or null if customer-operated. (see [below for nested schema](#nestedatt--managed_by))
- `status` (String) Canonical lifecycle status.
Available values: "active", "deleted", "deleting", "error", "provisioning", "rebooting", "rebuilding", "resizing", "stopped", "unknown", "updating".
- `system_tags` (Map of String) Read-only key-value tags set by the platform.
- `updated_at` (String) Datetime when the instance was last updated.

<a id="nestedatt--interfaces"></a>
### Nested Schema for `interfaces`

Required:

- `port_id` (String) Existing port to attach. Array order is the NIC/boot order.


<a id="nestedatt--managed_by"></a>
### Nested Schema for `managed_by`

Read-Only:

- `resource_id` (String) ID of the managing resource. Null when it is not known.
- `resource_name` (String) Name of the managing resource.
- `type` (String) Type of the managing service.
Available values: "k8s_cluster".


## Import

Import is supported using the following syntax:

```shell
$ terraform import gcore_cloud_instance.example '<project_id>/<instance_id>'
```

The import reads the instance and changes nothing. The import ID must hold the project: a bare `<instance_id>`
fails.

No API response returns `user_data` or the password. After an import, a configuration that sets `user_data` or
`password_wo_version` plans a replacement of the instance. To keep the instance, add the arguments to
`ignore_changes`:

```terraform
resource "gcore_cloud_instance" "example" {
  # ...
  lifecycle {
    ignore_changes = [user_data, password_wo_version]
  }
}
```

