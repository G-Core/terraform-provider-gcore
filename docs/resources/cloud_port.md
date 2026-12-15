---
page_title: "gcore_cloud_port Resource - Gcore"
subcategory: ""
description: |-
  Ports reserve IP addresses on a network and act as network interfaces of compute resources, with their own security groups and allowed address pairs.
---

# gcore_cloud_port (Resource)

Ports reserve IP addresses on a network and act as network interfaces of compute resources, with their own security groups and allowed address pairs.

A port belongs to a project and has a UUID. All port requests use the project route
`/cloud/v1/projects/{project_id}/ports`, without a region. Set `region_id` to choose the region where
the port is created. A change of `project_id`, `region_id` or `network_id` replaces the port.
A change of the other arguments updates the port in place and keeps its UUID and its other addresses.

`project_id` and `region_id` are required. The port does not use the `cloud_project_id` and `cloud_region_id`
of the provider, or the `GCORE_CLOUD_PROJECT_ID` and `GCORE_CLOUD_REGION_ID` environment variables.

## Example Usage

### Port with one public address

Without `network_id` and `ip_assignments`, the port gets one IPv4 address from the public network of the region.

```terraform
# Create a port with one public IPv4 address.
# Without network_id the port goes to the public network of the region.
resource "gcore_cloud_port" "public" {
  project_id = 1
  region_id  = 1
}

output "public_ip" {
  value = gcore_cloud_port.public.ip_assignments[0].ip_address
}
```

### Port in a private subnet

The examples below use this network and these subnets.

```terraform
# Create a private network with an IPv4 subnet and an IPv6 subnet for the port examples
resource "gcore_cloud_network" "private" {
  project_id = 1
  region_id  = 1

  name = "my-private-network"
}

resource "gcore_cloud_network_subnet" "ipv4" {
  project_id = 1
  region_id  = 1

  network_id = gcore_cloud_network.private.id
  name       = "my-private-network-ipv4"
  cidr       = "172.16.0.0/24"
}

resource "gcore_cloud_network_subnet" "ipv6" {
  project_id = 1
  region_id  = 1

  network_id = gcore_cloud_network.private.id
  name       = "my-private-network-ipv6"
  cidr       = "fd00::/120"
}
```

Name the network and the subnet. The API picks a free address of the subnet.

```terraform
# Create a port in a private subnet. The API picks a free address.
resource "gcore_cloud_port" "private" {
  project_id = 1
  region_id  = 1

  network_id = gcore_cloud_network.private.id
  ip_assignments = [
    { subnet_id = gcore_cloud_network_subnet.ipv4.id },
  ]
}

output "private_ip" {
  value = gcore_cloud_port.private.ip_assignments[0].ip_address
}
```

### Several addresses from one subnet

Each entry of `ip_assignments` gives one address. Repeat a subnet to get more addresses from it.
Add an entry to allocate an address, and remove an entry to release one. A port must keep at least one entry.
When you remove an entry without `ip_address`, the port releases the last address of that subnet.

```terraform
# Get two addresses from one subnet. Each entry gives one address.
resource "gcore_cloud_port" "two_addresses" {
  project_id = 1
  region_id  = 1

  network_id = gcore_cloud_network.private.id
  ip_assignments = [
    { subnet_id = gcore_cloud_network_subnet.ipv4.id },
    { subnet_id = gcore_cloud_network_subnet.ipv4.id },
  ]
}

output "two_addresses" {
  value = [for a in gcore_cloud_port.two_addresses.ip_assignments : a.ip_address]
}
```

### Chosen IPv4 and IPv6 addresses

Set `ip_address` to choose a free address of the subnet. The port keeps the chosen addresses.

```terraform
# Create a port with a chosen IPv4 address and a chosen IPv6 address of one network.
resource "gcore_cloud_port" "dual_stack" {
  project_id = 1
  region_id  = 1

  network_id = gcore_cloud_network.private.id
  ip_assignments = [
    { subnet_id = gcore_cloud_network_subnet.ipv4.id, ip_address = "172.16.0.20" },
    { subnet_id = gcore_cloud_network_subnet.ipv6.id, ip_address = "fd00::20" },
  ]
}
```

### Security groups and port security

Security groups apply to this port only. A change replaces the whole list. A port in the public network
of a region always has port security, and it does not accept `port_security_enabled` or `allowed_address_pairs`.

```terraform
# Apply a security group to the port.
resource "gcore_cloud_security_group" "web" {
  project_id = 1
  region_id  = 1

  name = "web"
}

resource "gcore_cloud_port" "web" {
  project_id = 1
  region_id  = 1

  network_id         = gcore_cloud_network.private.id
  ip_assignments     = [{ subnet_id = gcore_cloud_network_subnet.ipv4.id }]
  security_group_ids = [gcore_cloud_security_group.web.id]
}

# Turn off port security for a router or NAT appliance.
# Clear the security groups and the address pairs in the same change.
resource "gcore_cloud_port" "router" {
  project_id = 1
  region_id  = 1

  network_id            = gcore_cloud_network.private.id
  ip_assignments        = [{ subnet_id = gcore_cloud_network_subnet.ipv4.id }]
  port_security_enabled = false
  security_group_ids    = []
  allowed_address_pairs = []
}
```

### Shared virtual IP

A virtual IP (VIP) is an address of one port that other ports may also use. Put the address in
`allowed_address_pairs` of each port that may use it. To stop sharing the address with one port, remove
the entry from that port and keep the other entries. The API rejects the delete of a port while its
address is in the address pairs of another port, so remove the pairs first. References between the
resources, as in this example, make Terraform do this in the right order.

```terraform
# Share a virtual IP (VIP) between two ports, for example for keepalived.
# The VIP port owns the address. Each target port lists it in allowed_address_pairs.
# The references make Terraform create the VIP port first and delete it last.
resource "gcore_cloud_port" "vip" {
  project_id = 1
  region_id  = 1

  network_id     = gcore_cloud_network.private.id
  ip_assignments = [{ subnet_id = gcore_cloud_network_subnet.ipv4.id, ip_address = "172.16.0.100" }]
}

resource "gcore_cloud_port" "node" {
  count = 2

  project_id = 1
  region_id  = 1

  network_id     = gcore_cloud_network.private.id
  ip_assignments = [{ subnet_id = gcore_cloud_network_subnet.ipv4.id }]
  allowed_address_pairs = [
    { ip_address = gcore_cloud_port.vip.ip_assignments[0].ip_address },
  ]
}
```

## Omitted and empty arguments

`network_id`, `ip_assignments`, `security_group_ids`, `allowed_address_pairs`, `port_security_enabled`
and `tags` are optional. An omitted argument takes the value of the API. For example, a new port gets the
default security group of the project, and an imported port keeps its current settings. When you remove
an argument from the configuration later, the port keeps its current value.

To clear a setting, set it to an empty value:

```terraform
resource "gcore_cloud_port" "example" {
  # ...
  security_group_ids    = [] # removes all security groups
  allowed_address_pairs = [] # removes all address pairs
  tags                  = {} # removes all user tags
}
```

`tags` holds the user tags. A change replaces the whole map: Terraform removes the tags that are not in the
map. `system_tags` holds the read-only tags of the platform, and Terraform never changes them.

## Ports that the platform manages

Routers, load balancers and DHCP manage some ports. You can read such a port with the `gcore_cloud_port`
data source, but the API rejects a change or a delete of the port. Do not manage it with this resource.

## Migrate from gcore_cloud_reserved_fixed_ip

`gcore_cloud_port` replaces the `gcore_cloud_reserved_fixed_ip` resource and data sources, which this release
removes. A reserved fixed IP is a port, and it keeps its UUID. You do not need to delete or create anything.
Terraform cannot move state between the two types, so you remove the old entry from state and import the port.

1. Write down the port UUID and the addresses of each reserved fixed IP. The UUID is the `id` of the old resource.
   Save a state backup: `terraform state pull > backup.tfstate`.
2. Replace each `gcore_cloud_reserved_fixed_ip` block with a `gcore_cloud_port` block, as in the table below.
   Update the references to the old resource. Do not apply yet.
3. With the old provider version, remove the old entries from state. This does not delete the ports:
   `terraform state rm 'gcore_cloud_reserved_fixed_ip.app'`.
4. Change the provider version and run `terraform init -upgrade`.
5. Import each port with the same UUID: `terraform import 'gcore_cloud_port.app' '<project_id>/<port_id>'`.
   You can also add an `import` block with the same ID.
6. Run `terraform plan`. It must not create, destroy or replace a port, and it must not change an address.
   If it only reorders `ip_assignments`, write the entries in the order of the plan.

### Arguments

| `gcore_cloud_reserved_fixed_ip` | `gcore_cloud_port` |
| --- | --- |
| `type = "external"` | Omit `network_id` and `ip_assignments`. |
| `type = "subnet"`, `network_id`, `subnet_id` | `network_id`, `ip_assignments = [{ subnet_id = ... }]` |
| `type = "any_subnet"`, `network_id` | `network_id`. Omit `ip_assignments`. |
| `type = "ip_address"`, `subnet_id`, `ip_address` | `network_id`, `ip_assignments = [{ subnet_id = ..., ip_address = ... }]` |
| `ip_family = "dual"` | One `ip_assignments` entry for an IPv4 subnet and one for an IPv6 subnet |
| `type = "port"`, `port_id` | No create. Import the port by its UUID, or read it with the `gcore_cloud_port` data source. |
| `is_vip` | Removed. See [VIP sharing](#vip-sharing). |
| `project_id`, `region_id` | Same, but required. Set them even if the old resource took them from the provider. |

`gcore_cloud_port` has no `type` or `ip_family`. Optional arguments that you omit take the values of the imported port.

### Attributes

| `gcore_cloud_reserved_fixed_ip` | `gcore_cloud_port` |
| --- | --- |
| `id`, `port_id` | `id` |
| `fixed_ip_address` | The IPv4 entry of `ip_assignments`, for example `ip_assignments[0].ip_address` |
| `fixed_ipv6_address`, `subnet_v6_id` | The IPv6 entry of `ip_assignments` |
| `network_id` | `network_id` |
| `allowed_address_pairs` | `allowed_address_pairs`. You can now set it. |
| `attachments` | `attached_to` |
| `is_external` | Read the network with `gcore_cloud_network`, or filter `gcore_cloud_ports` with `public = true`. |
| `name`, `status`, `region`, `creator_task_id` | Removed |

To pick an address by IP version, use an expression:

```terraform
output "ipv4" {
  value = one([for a in gcore_cloud_port.app.ip_assignments : a.ip_address if !strcontains(a.ip_address, ":")])
}
```

### VIP sharing

A reserved fixed IP with `is_vip = true` shared its address through API calls that are now removed. With ports,
put the address in `allowed_address_pairs` of each port that may use it. See the
[shared virtual IP example](#shared-virtual-ip). Import the address owner and the target ports first. Then add the
`allowed_address_pairs` entries that the API already reports, so the plan is empty.

The API does not delete a port while its old VIP flag is on. It returns `resource-in-use` and lists no blocking
resource. If a reserved fixed IP has `is_vip = true`, set `is_vip = false` and apply with the old provider before
step 3. Then check the `allowed_address_pairs` of the ports that shared the address.

### Data sources

Replace `data "gcore_cloud_reserved_fixed_ip"` with `data "gcore_cloud_port"` and its `port_id`. Replace
`data "gcore_cloud_reserved_fixed_ips"` with `data "gcore_cloud_ports"`. The list covers all regions of the project.
Set `region_ids` to keep the old scope of one region.

### Load balancer VIP ports

A reserved fixed IP that is the `vip_port_id` of a load balancer moves like any other reserved fixed IP. The port
keeps its UUID, so the load balancer keeps its `vip_port_id` and Terraform does not replace it. In step 2, set
`vip_port_id = gcore_cloud_port.<name>.id` in the load balancer. The load balancer has added its own security group to
the port, so omit `security_group_ids` and the port keeps the value of the API.

A new VIP port must have no security groups: set `security_group_ids = []`. The load balancer then adds its own
group to the port, so also set `lifecycle { ignore_changes = [security_group_ids] }`. A private load balancer needs no
port at all: `vip_network_id` and `vip_subnet_id` place the VIP. Use a port when the address must outlive the load
balancer.

A reserved fixed IP of `type = "port"` can be a port that a load balancer created. If the import works but
`managed_by` is set, the API rejects every change and delete. Keep such a port out of `gcore_cloud_port` resources.
Read it with the data source instead.

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `project_id` (Number) Project ID
- `region_id` (Number) Region ID where the port is created

### Optional

- `allowed_address_pairs` (Attributes Set) A set of zero or more allowed port address pair and/or subnet masks. (see [below for nested schema](#nestedatt--allowed_address_pairs))
- `ip_assignments` (Attributes List) IP addresses to assign. All subnets must belong to the same network. Repeat a subnet to get several addresses from it. Omit the field to get one address from an IPv4 subnet. (see [below for nested schema](#nestedatt--ip_assignments))
- `network_id` (String) Network to create the port in. When omitted, it is the network of the subnets in `ip_assignments`, or the region's public network if `ip_assignments` is omitted. Every subnet in `ip_assignments` must belong to it.
- `port_security_enabled` (Boolean) When true, the network driver enforces port security on this port (anti-spoofing checks and security-group filtering apply). Defaults to the network's setting.
- `security_group_ids` (Set of String) List of security group IDs to attach to the port.
- `tags` (Map of String) Key-value tags to associate with the resource. A tag is a key-value pair that can be associated with a resource, enabling efficient filtering and grouping for better organization and management. Both tag keys and values have a maximum length of 255 characters. Tag keys and values cannot contain characters from U+0080 to U+00FF or above U+FFFF. Some tags are read-only and cannot be modified by the user. Tags are also integrated with cost reports, allowing cost data to be filtered based on tag keys or values.

### Read-Only

- `attached_to` (Attributes) The compute resource this port is attached to, including trunk role for trunk parents and sub-ports. null when the port is standalone (unattached). (see [below for nested schema](#nestedatt--attached_to))
- `capabilities` (Attributes) What the driver enforces. null when the port is unattached or managed, or when the project sees the port only because it owns the network of the port. null also when this API version does not know the manager type. Such a port is read-only: a change or a delete returns permission-denied. (see [below for nested schema](#nestedatt--capabilities))
- `created_at` (String) Datetime when the port was created.
- `id` (String) The ID of this resource.
- `mac_address` (String) MAC address of the port
- `managed_by` (Attributes) Service managing this port. null if customer-operated. null also when this API version does not know the manager type. Such a port is read-only: a change or a delete returns permission-denied. (see [below for nested schema](#nestedatt--managed_by))
- `system_tags` (Map of String) Read-only key-value tags on the port, set by the platform and not modifiable by the user
- `updated_at` (String) Datetime when the port was last updated.

<a id="nestedatt--allowed_address_pairs"></a>
### Nested Schema for `allowed_address_pairs`

Optional:

- `ip_address` (String) IP address or subnet of the allowed address pair. Required in each entry.


<a id="nestedatt--ip_assignments"></a>
### Nested Schema for `ip_assignments`

Optional:

- `ip_address` (String) IP address to assign. Omit it to get any free address of the subnet, which is the only option when the subnet's free addresses are not known to the caller.
- `subnet_id` (String) ID of the subnet. Required in each entry.


<a id="nestedatt--attached_to"></a>
### Nested Schema for `attached_to`

Read-Only:

- `resource_id` (String) ID of the compute resource the port is attached to. null for DHCP attachments.
- `resource_type` (String) Type of resource the port is attached to. null when the compute resource's type is not yet known.
Available values: "baremetal_server", "basic_vm", "dhcp", "gpu_baremetal_server", "gpu_virtual_server", "instance", "load_balancer", "router".
- `trunk` (Attributes) Trunk info: present when port is a trunk parent or `sub_port`. null otherwise. (see [below for nested schema](#nestedatt--attached_to--trunk))

<a id="nestedatt--attached_to--trunk"></a>
### Nested Schema for `attached_to.trunk`

Read-Only:

- `parent_port_id` (String) ID of the trunk parent port this sub-port belongs to.
- `role` (String) Trunk role. 'parent' means this port is a trunk parent.
Available values: "parent", "sub_port".



<a id="nestedatt--capabilities"></a>
### Nested Schema for `capabilities`

Read-Only:

- `allowed_address_pairs` (Boolean) Whether the driver enforces allowed address pairs on this port
- `port_security` (Boolean) Whether the driver enforces port security on this port
- `security_groups` (Boolean) Whether the driver enforces security groups on this port


<a id="nestedatt--managed_by"></a>
### Nested Schema for `managed_by`

Read-Only:

- `resource_id` (String) ID of the managing resource. Null for system.
- `resource_name` (String) Name of the managing resource. Null for system.
- `type` (String) Type of the managing service.
Available values: "file_share", "gpu_baremetal_cluster", "gpu_virtual_cluster", "k8s_cluster", "load_balancer", "network", "router", "system".


## Import

Import is supported using the following syntax:

```shell
$ terraform import gcore_cloud_port.example '<project_id>/<port_id>'
```

The import reads the port and changes nothing. It sets `project_id`, `region_id`, `network_id` and every
setting of the port in state. The import ID must hold the project: a bare `<port_id>` fails.

An import has no configuration to take the order of `ip_assignments` from, so the entries follow the order
of the API. Run `terraform plan` after the import. If it only reorders `ip_assignments`, write the entries in
the order of the plan. An apply that only changes the order keeps every address.

