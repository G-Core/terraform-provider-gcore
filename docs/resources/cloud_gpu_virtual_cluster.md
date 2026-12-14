---
page_title: "gcore_cloud_gpu_virtual_cluster Resource - Gcore"
subcategory: ""
description: |-
  GPU virtual clusters provide managed virtual GPU servers with auto-scaling for parallel computation workloads.
---

# gcore_cloud_gpu_virtual_cluster (Resource)

GPU virtual clusters provide managed virtual GPU servers with auto-scaling for parallel computation workloads.

## Example Usage

### Basic GPU cluster with public networking

Create a GPU virtual cluster with external IPv4 networking and a boot volume from an image.

```terraform
# Create a GPU virtual cluster with public networking
resource "gcore_cloud_gpu_virtual_cluster" "example" {
  project_id    = 1
  region_id     = 1
  name          = "my-gpu-cluster"
  flavor        = "g3-ai-192-1536-12000-l40s-48-8"
  servers_count = 2

  servers_settings = {
    interfaces = [{
      type      = "external"
      ip_family = "ipv4"
    }]
    volumes = [{
      name       = "root-volume"
      size       = 120
      type       = "ssd_hiiops"
      source     = "image"
      image_id   = "4536337d-17c7-48f4-8ac5-01a41dc06f58"
      boot_index = 0
    }]
    credentials = {
      ssh_key_name = "my-ssh-key"
    }
  }

  tags = {
    environment = "ml-training"
  }
}
```

## User data

User data is plain text: write the cloud-init document directly, with a heredoc or
`yamlencode()`, and the provider base64-encodes it for the API.

```terraform
servers_settings = {
  # ...
  user_data = <<-EOT
    #cloud-config
    runcmd:
      - echo hello > /tmp/hello
  EOT
}
```

```terraform
servers_settings = {
  # ...
  user_data = join("\n", ["#cloud-config", yamlencode({
    packages = ["nfs-common"]
    runcmd   = ["mkdir -p /mnt/data"]
  })])
}
```

~> **Breaking change:** earlier versions took a base64-encoded value. Remove `base64encode()` from
the configuration. A base64-encoded value still works: it is decoded, sent as before, and
switching between the two forms plans no change, but every plan shows a deprecation warning
until it is removed. State written by an earlier version keeps the base64 form until the value
changes. `user_data` is sensitive, so plan output shows `(sensitive value)`, but state holds it as
readable text; base64 never protected it.
A `user_data` value that is unknown until apply (computed from another resource) now plans a
replacement, since a `user_data` change replaces the cluster.

### Passwords in user data

The API returns user data with the value of each line that starts (after indentation) with
`passwd:` or `password:` replaced by `******`. After an import, state holds that masked text, and Terraform cannot tell whether the
hidden values in your configuration match. When the configuration differs from state only in
those lines, the plan keeps the imported value and shows a warning instead of replacing the
cluster: changes to those lines are not detected on that cluster. To rebuild with the configured
values on purpose, change another part of `user_data`.

While state holds the masked text, a replacement for another reason sends the configured
`user_data` to the new cluster, also under
`lifecycle { ignore_changes = [servers_settings.user_data] }`. If the configured value itself
still has a `******` password, the plan fails rather than set that as the password.

The provider also warns at plan time when `user_data` has a `passwd:` or `password:` line. Prefer
SSH keys with `lock_passwd: true`, or `hashed_passwd`, which the API does not mask, so it imports
cleanly. `servers_settings.credentials.password_wo` also works, in place of `user_data`: the two
are mutually exclusive.

## File shares

```terraform
# Create a GPU virtual cluster with a VAST file share mounted on every server
resource "gcore_cloud_file_share" "vast" {
  project_id = 1
  region_id  = 1
  name       = "my-vast-share"
  size       = 100
  type_name  = "vast"
  protocol   = "NFS"
}

resource "gcore_cloud_gpu_virtual_cluster" "with_file_share" {
  project_id    = 1
  region_id     = 1
  name          = "my-gpu-cluster"
  flavor        = "g3-ai-192-1536-12000-l40s-48-8"
  servers_count = 2

  servers_settings = {
    interfaces = [
      {
        type      = "external"
        ip_family = "ipv4"
      },
      {
        # Connects the servers to the file share network.
        type       = "subnet"
        network_id = gcore_cloud_file_share.vast.network.network_id
        subnet_id  = gcore_cloud_file_share.vast.network.subnet_id
      },
    ]
    volumes = [{
      name       = "root-volume"
      size       = 120
      type       = "ssd_hiiops"
      source     = "image"
      image_id   = "4536337d-17c7-48f4-8ac5-01a41dc06f58"
      boot_index = 0
    }]
    credentials = {
      ssh_key_name = "my-ssh-key"
    }
    file_shares = [{
      id         = gcore_cloud_file_share.vast.id
      mount_path = "/mnt/vast"
    }]
    # The API does not mount the share: mount it at boot.
    user_data = <<-EOT
      #cloud-config
      packages:
        - nfs-common
      runcmd:
        - mkdir -p /mnt/vast
        - mount -t nfs ${gcore_cloud_file_share.vast.connection_point} /mnt/vast
    EOT
  }
}
```

A file share needs two more settings next to `servers_settings.file_shares`:

* A `subnet` interface on the file share network, as in the example. Without it, the API adds an
  interface on that network itself, Terraform reads it back, and the next plan replaces the
  cluster even though the configuration has not changed.
* A mount command in `user_data`. The API does not mount the share on the servers.

The API cannot change the file shares of an existing cluster, so any change to `file_shares`
replaces the cluster:

* adding, removing or changing an entry;
* reordering the entries: the list order counts;
* `file_shares = []` on a cluster that has file shares.

Leaving `file_shares` out of the configuration does not detach the file shares: Terraform keeps
the value from state and plans no changes. To build the cluster again without file shares, set
`file_shares = []`.

`mount_path` takes an absolute path, such as `/mnt/vast`. The API stores it as written, so
`/mnt/vast` and `/mnt/vast/` are different values: changing one to the other replaces the cluster.

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `flavor` (String) Cluster flavor ID
- `name` (String) Cluster name
- `project_id` (Number) Project ID
- `region_id` (Number) Region ID
- `servers_count` (Number) Number of servers in the cluster
- `servers_settings` (Attributes) Configuration settings for the servers in the cluster (see [below for nested schema](#nestedatt--servers_settings))

### Optional

- `tags` (Map of String) Key-value tags to associate with the resource. A tag is a key-value pair that can be associated with a resource, enabling efficient filtering and grouping for better organization and management. Both tag keys and values have a maximum length of 255 characters. Tag keys and values cannot contain characters from U+0080 to U+00FF or above U+FFFF. Some tags are read-only and cannot be modified by the user. Tags are also integrated with cost reports, allowing cost data to be filtered based on tag keys or values.

### Read-Only

- `created_at` (String) Cluster creation date time
- `has_pending_changes` (Boolean) True if any server in the cluster has pending (not yet applied) settings changes
- `id` (String) The ID of this resource.
- `managed_by` (String) User type managing the resource
Available values: "k8s", "user".
- `servers_ids` (List of String) List of cluster nodes
- `status` (String) Cluster status
Available values: "active", "creating", "degraded", "deleting", "error", "rebooting", "rebuilding", "resizing", "shutoff".
- `updated_at` (String) Cluster update date time. The value is null if the cluster was never updated.

<a id="nestedatt--servers_settings"></a>
### Nested Schema for `servers_settings`

Required:

- `interfaces` (Attributes List) Subnet IPs and floating IPs (see [below for nested schema](#nestedatt--servers_settings--interfaces))
- `volumes` (Attributes List) List of volumes (see [below for nested schema](#nestedatt--servers_settings--volumes))

Optional:

- `credentials` (Attributes) Optional server access credentials (see [below for nested schema](#nestedatt--servers_settings--credentials))
- `file_shares` (Attributes List) List of file shares to be mounted across the cluster. (see [below for nested schema](#nestedatt--servers_settings--file_shares))
- `security_groups` (Attributes List, Deprecated) Deprecated. Use per-interface `security_groups` inside `interfaces[]` instead. Cannot be combined with per-interface `security_groups`. If omitted everywhere, the project's default security group is applied. (see [below for nested schema](#nestedatt--servers_settings--security_groups))
- `user_data` (String, Sensitive) Cloud-init user data as plain text; the provider base64-encodes it for the API. A base64-encoded value is still accepted but deprecated.

<a id="nestedatt--servers_settings--interfaces"></a>
### Nested Schema for `servers_settings.interfaces`

Required:

- `type` (String) Available values: "external", "subnet", "any_subnet".

Optional:

- `floating_ip` (Attributes) Floating IP config for this subnet attachment. Only applies when `type` is "subnet" or "any_subnet". (see [below for nested schema](#nestedatt--servers_settings--interfaces--floating_ip))
- `ip_family` (String) Which subnets should be selected: IPv4, IPv6, or use dual stack.
Only applies when `type` is "external" or "any_subnet". Must not be set when `type` is "subnet", where the IP family is determined by the referenced subnet.
Available values: "dual", "ipv4", "ipv6".
- `network_id` (String) Network ID the subnet belongs to. Port will be plugged in this network. Required when `type` is "subnet" or "any_subnet"; must not be set when `type` is "external".
- `port_security_enabled` (Boolean) Controls port security for this interface. When omitted, the default applies (port security enabled, default security group attached). When false, the port is created with port security off and no security group attached; `security_groups` must not be set in that case. Not allowed for interfaces on a public network, nor for bare metal servers without a DPU (their ports cannot enforce port security). `false` is also not allowed on a network of another project that other clients share.
- `security_groups` (Attributes List) Security group UUIDs applied to this interface. If omitted (or empty), the top-level `security_groups` value applies; if both are omitted, the project's default security group is applied. (see [below for nested schema](#nestedatt--servers_settings--interfaces--security_groups))
- `subnet_id` (String) Port is assigned an IP address from this subnet. Required when `type` is "subnet"; must not be set for any other interface type.

Read-Only:

- `name` (String) Interface name

<a id="nestedatt--servers_settings--interfaces--floating_ip"></a>
### Nested Schema for `servers_settings.interfaces.floating_ip`

Required:

- `source` (String) Available values: "new".


<a id="nestedatt--servers_settings--interfaces--security_groups"></a>
### Nested Schema for `servers_settings.interfaces.security_groups`

Required:

- `id` (String) Resource ID



<a id="nestedatt--servers_settings--volumes"></a>
### Nested Schema for `servers_settings.volumes`

Required:

- `boot_index` (Number) Boot index of the volume
- `name` (String) Volume name
- `size` (Number) Volume size in GiB
- `source` (String) Available values: "new", "image".
- `type` (String) Volume type
Available values: "cold", "ssd_hiiops", "ssd_local", "ssd_lowlatency", "standard", "ultra".

Optional:

- `delete_on_termination` (Boolean) Flag indicating whether the volume is deleted on instance termination
- `image_id` (String) Image ID for the volume (required if source is 'image')
- `tags` (Map of String) Tags associated with the volume. Tag keys and values cannot contain characters from U+0080 to U+00FF or above U+FFFF.


<a id="nestedatt--servers_settings--credentials"></a>
### Nested Schema for `servers_settings.credentials`

Optional:

- `password_wo` (String, [Write-only](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments)) Used to set the password for the specified 'username' on Linux instances. If 'username' is not provided, the password is applied to the default user of the image. Mutually exclusive with '`user_data`' - only one can be specified.
- `password_wo_version` (Number) Version of the password write-only field. Increment this value to trigger an update when changing the password.
- `ssh_key_name` (String) Specifies the name of the SSH keypair, created via the
[/v1/`ssh_keys` endpoint](/docs/api-reference/cloud/ssh-keys/add-or-generate-ssh-key).
- `username` (String) The 'username' and 'password' fields create a new user on the system


<a id="nestedatt--servers_settings--file_shares"></a>
### Nested Schema for `servers_settings.file_shares`

Required:

- `id` (String) Unique identifier of the file share in UUID format.
- `mount_path` (String) Absolute mount path inside the system where the file share will be mounted.


<a id="nestedatt--servers_settings--security_groups"></a>
### Nested Schema for `servers_settings.security_groups`

Required:

- `id` (String) Resource ID


## Import

Import is supported using the following syntax:

```shell
$ terraform import gcore_cloud_gpu_virtual_cluster.example '<project_id>/<region_id>/<cluster_id>'
```

~> **Clusters created with `username` and `password_wo`.** The API never returns the password or
`password_wo_version`, so after an import (with `terraform import` or an `import` block) the
configured `password_wo_version` differs from state and the next plan **replaces the cluster**,
deleting all of its volumes. Before planning, write the credentials the cluster was created with
and add this `lifecycle` block, and keep it for as long as the cluster exists:

```terraform
resource "gcore_cloud_gpu_virtual_cluster" "example" {
  # ...
  servers_settings = {
    # ...
    credentials = {
      username            = "ubuntu"
      password_wo         = var.cluster_password
      password_wo_version = 1
    }
  }

  lifecycle {
    ignore_changes = [servers_settings.credentials]
  }
}
```

While the block is present, all changes to `credentials` are ignored: bumping `password_wo_version`
does **not** change the password, and nothing reports that. A replacement (for example a `flavor`
change) still builds the new cluster with the configured credentials, so they must be real, never
placeholders. A cluster that uses `ssh_key_name` imports without this block.

Volume `tags` are imported too: keep each volume's existing tags in the configuration. Changing
the value of a configured tag, or adding one, replaces the cluster. Removing a tag, `tags = {}`,
or leaving `tags` out does not replace the cluster either: Terraform stops managing the removed
tags, and the volumes keep them. On a volume without tags, `tags = {}` plans one in-place update
after an import; applying it sends no request.

