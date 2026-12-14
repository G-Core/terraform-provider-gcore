---
page_title: "gcore_cloud_baremetal_server Resource - Gcore"
subcategory: ""
description: |-
  Bare metal servers are dedicated physical machines that boot an OS image from a local disk and connect to networks through ports, in any region of the project.
---

# gcore_cloud_baremetal_server (Resource)

Bare metal servers are dedicated physical machines that boot an OS image from a local disk and connect to networks through ports, in any region of the project.

A bare metal server belongs to a project and has a UUID. All server requests use the project route
`/cloud/v1/projects/{project_id}/baremetal/servers`, without a region. `region_id` chooses the region
where the server is created. Set both: the server does not take `cloud_project_id` or `cloud_region_id`
of the provider.

The server connects to networks through `gcore_cloud_port` resources that you create first, in the
region of the server. The delete of the server keeps its ports and floating IPs.

A change of `name`, `tags` or `interfaces` updates the server in place.

A change of `image_id`, `ssh_key_id`, `user_data` or `password_wo_version` rebuilds the server in place.
The rebuild writes the OS image to the local disk again, so all data on the disk is lost. The server keeps
its ID, flavor, ports and floating IPs. The plan shows a warning before a rebuild. To stop an accidental
rebuild, add these arguments to `ignore_changes`.

A change of any other argument replaces the server. Removing `ssh_key_id` or `user_data` also replaces it.

## Example Usage

### Bare metal server with one public interface

A bare metal server without a DPU does not accept a port with security groups, so the port sets
`security_group_ids = []`.

```terraform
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
```

### Bare metal server with two interfaces

A private network for bare metal has the type `vlan`. The order of `interfaces` is the NIC order.
The first interface stays for the whole life of the server. Add a new interface at the end of the list,
and remove any interface except the first. The API does not reorder interfaces, and it does not move
an attached port to another `port_group`.

```terraform
# A bare metal server connects only to private networks of the type `vlan`.
resource "gcore_cloud_network" "private" {
  project_id = 1
  region_id  = 1

  name = "my-bare-metal-network"
  type = "vlan"
}

resource "gcore_cloud_network_subnet" "private" {
  project_id = 1
  region_id  = 1

  network_id = gcore_cloud_network.private.id
  name       = "my-bare-metal-subnet"
  cidr       = "192.168.10.0/24"
}

resource "gcore_cloud_port" "public" {
  project_id = 1
  region_id  = 1

  security_group_ids = []
}

resource "gcore_cloud_port" "private" {
  project_id = 1
  region_id  = 1

  network_id         = gcore_cloud_network.private.id
  ip_assignments     = [{ subnet_id = gcore_cloud_network_subnet.private.id }]
  security_group_ids = []
}

# Create a bare metal server with a public interface and a private interface.
# The first interface is the physical interface of the server and stays for its whole life.
# To add an interface later, add its port at the end of the list.
resource "gcore_cloud_baremetal_server" "server" {
  project_id = 1
  region_id  = 1

  name        = "my-bare-metal"
  flavor_name = "bm1-hf-medium"
  image_id    = "0f25a566-91a4-4507-aa42-bdd732fb998d"

  interfaces = [
    { port_id = gcore_cloud_port.public.id },
    { port_id = gcore_cloud_port.private.id },
  ]
}
```

### Windows bare metal server

Terraform does not store the write-only `password_wo`. To rebuild the server with a new password,
change the password and increment `password_wo_version`.

```terraform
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
```

## Migrate from the region API

Earlier `2.0.0` pre-releases created the server through the region API. The resource keeps its name and
the server keeps its UUID, so the state needs no change. Update the configuration:

- Rename `flavor` to `flavor_name`.
- Replace `ssh_key_name` with `ssh_key_id`, the ID of a `gcore_cloud_ssh_key`.
- Remove `username`, `name_template`, `apptemplate_id` and `app_config`.
- Replace each `interfaces` entry with `{ port_id = ... }`. Import each port of the server as a
  `gcore_cloud_port`. The data source `gcore_cloud_baremetal_server` lists the port IDs in `interfaces`.

```terraform
import {
  to = gcore_cloud_port.public
  id = "<project_id>/<port_id>"
}

resource "gcore_cloud_port" "public" {
  project_id         = 1
  region_id          = 1
  security_group_ids = []
}

resource "gcore_cloud_baremetal_server" "server" {
  project_id  = 1
  region_id   = 1
  name        = "my-bare-metal"
  flavor_name = "bm1-hf-medium"
  image_id    = "0f25a566-91a4-4507-aa42-bdd732fb998d"
  interfaces  = [{ port_id = gcore_cloud_port.public.id }]
}
```

Run `terraform plan`. The plan imports the ports and changes nothing. A server that was created with
`user_data` needs `ignore_changes = [user_data]`, see the import section. A new `image_id` or `user_data`
rebuilds the server in place, as before.

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `flavor_name` (String) Name of a bare metal flavor. The flavor sets the CPU, the memory, the disks and the network cards of the server. `GET /v1/projects/{project_id}/baremetal/flavors` lists the flavors.
- `image_id` (String) OS image to write to the server's local disk. A change rebuilds the server in place, which erases the local disk.
- `interfaces` (Attributes List) Pre-created ports to attach, in NIC/boot order. (see [below for nested schema](#nestedatt--interfaces))
- `project_id` (Number) Project ID.
- `region_id` (Number) Region to provision the server in.

### Optional

> **NOTE**: [Write-only arguments](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments) are supported in Terraform 1.11 and later.

- `name` (String) Server name. Auto-generated if omitted.
- `password_wo` (String, Sensitive, [Write-only](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments)) Password of the default user. No response returns it. A Windows image needs a password. For a Windows image, the create checks these rules: the password has a minimum of 6 characters, it contains no word 'admin', and it contains 3 of these character types: digits, lowercase letters, uppercase letters, other characters. For a Linux image, the password enables SSH login with a password. Send `password` or `user_data`, not both.
- `password_wo_version` (Number) Version of the write-only password. Terraform does not store `password_wo`, so a new password alone plans no change. Increment this value to rebuild the server with the new password, which erases the local disk.
- `ssh_key_id` (String) ID of the SSH key to add to the default user. A change rebuilds the server in place, which erases the local disk. Removing the value replaces the server.
- `tags` (Map of String) Key-value tags to associate with the resource. A tag is a key-value pair that can be associated with a resource, enabling efficient filtering and grouping for better organization and management. Both tag keys and values have a maximum length of 255 characters. Tag keys and values cannot contain characters from U+0080 to U+00FF. Some tags are read-only and cannot be modified by the user. Tags are also integrated with cost reports, allowing cost data to be filtered based on tag keys or values.
- `user_data` (String, Sensitive) cloud-init user data (raw or base64). Windows: may be combined with password (password sets the Administrator account). Linux: mutually exclusive with password. A change rebuilds the server in place, which erases the local disk. Removing the value replaces the server.

### Read-Only

- `created_at` (String) Datetime when the server was created.
- `id` (String) The ID of this resource.
- `managed_by` (Attributes) Service managing this server, or null if customer-operated. (see [below for nested schema](#nestedatt--managed_by))
- `status` (String) Canonical lifecycle status.
Available values: "active", "deleted", "deleting", "error", "provisioning", "rebooting", "rebuilding", "resizing", "stopped", "unknown", "updating".
- `system_tags` (Map of String) Read-only key-value tags set by the platform.
- `updated_at` (String) Datetime when the server was last updated.

<a id="nestedatt--interfaces"></a>
### Nested Schema for `interfaces`

Required:

- `port_id` (String) Existing port to attach. Array order is the NIC/boot order.

Optional:

- `port_group` (Number) 0-based bond/trunk group, dense across all interfaces. Omitted defaults to group 0. Must be omitted on DPU/SmartNIC flavors.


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
$ terraform import gcore_cloud_baremetal_server.example '<project_id>/<server_id>'
```

No API response returns `user_data`. After an import, a configuration that sets `user_data` plans a
rebuild of the server, which erases its local disk. The same applies to `password_wo_version`. To keep the
disk, add the arguments to `ignore_changes`:

```terraform
resource "gcore_cloud_baremetal_server" "example" {
  # ...
  lifecycle {
    ignore_changes = [user_data, password_wo_version]
  }
}
```

