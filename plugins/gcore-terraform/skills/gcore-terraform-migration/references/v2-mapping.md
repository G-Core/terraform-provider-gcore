# v0 → v2 Mapping

**Verified against:** `G-Core/gcore` `2.0.0-rc.3` <!-- x-release-please-version -->

This is the release this copy of the skill ships with. Each release writes its version here, and maintainers
re-check the rows before a release whenever it changes a mapped type. The rows were checked against the
provider source and, where marked, by rehearsal.
"Rehearsed" means a v0 object was adopted under v2 on disposable infrastructure: the plan showed imports only,
the apply created and destroyed nothing, and the objects kept their IDs.
"Source-read" means checked in the schema only. Recheck every row for any other target release.
"Rehearsed on rc.2" means the rehearsal ran on `2.0.0-rc.2`, and the `2.0.0-rc.3` changes to that type were
checked in the source only.

Both majors use the same source address, `registry.terraform.io/g-core/gcore`. The v2 binary has no schema for
v0 types, and no state upgraders or move support for them. So adoption means removing the v0 entry from state and
importing the object under its v2 type. See [the adoption procedure](adoption-procedure.md).

Import IDs change separator. v0 used `<project>:<region>:<id>`, and v2 uses `<project>/<region>/<id>`.
CDN and WAAP objects belong to the account, so their import IDs have no project or region.

**The CDN and WAAP rows need a release later than `2.0.0-rc.3`.** That release shows diffs and errors on these
types that later releases fix. Their status says "after rc.3" for this reason.
The bare metal row needs a release later than `2.0.0-rc.3` too: in `rc.3` the bare metal server still uses the
region API.
"Rehearsed from 0.34.0, after rc.3" means the rehearsal ran on a build of the provider's main branch that is later
than `2.0.0-rc.3`. It covered origin groups with host sources, CDN resources and rules with the options listed in
[CDN options](#cdn-options), WAAP domains, policies, and advanced rules with the `allow` action.

## Provider

| v0 | v2 |
| --- | --- |
| `permanent_api_token`, env `GCORE_PERMANENT_TOKEN` | `api_key`, env `GCORE_API_KEY` |
| `api_endpoint`, env `GCORE_API_ENDPOINT` | `base_url`, env `GCORE_BASE_URL` |
| per-resource `project_id` / `region_id` | same, and required wherever the resource or data source has them. v2 has no provider-level default, and `GCORE_CLOUD_PROJECT_ID` / `GCORE_CLOUD_REGION_ID` do not fill in a missing argument |

`import` blocks need Terraform 1.5 or later; `for_each` on an `import` block needs 1.7. Raise `required_version`
accordingly: v0-era roots often say `>= 0.13.0`.

## Resources

| v0 | v2 | Import ID | Status |
| --- | --- | --- | --- |
| `gcore_network` | `gcore_cloud_network` | `p/r/<network_id>` | Rehearsed |
| `gcore_subnet` | `gcore_cloud_network_subnet` | `p/r/<subnet_id>` | Rehearsed |
| `gcore_router` | `gcore_cloud_network_router` | `p/r/<router_id>` | Rehearsed, with a workaround |
| `gcore_k8sv2` | `gcore_cloud_k8s_cluster` | `p/r/<cluster_name>` | Rehearsed, with a workaround |
| `gcore_k8sv2.security_group_rules` | `gcore_cloud_security_group_rule` | `p/r/<sg_id>/<rule_id>` | Rehearsed |
| `gcore_reservedfixedip` | `gcore_cloud_port` | `p/<port_id>` (no region) | Rehearsed from `2.0.0-rc.3` state; same port ID as v0 |
| `gcore_floatingip` | `gcore_cloud_floating_ip` | `p/r/<floating_ip_id>` | Rehearsed, with a workaround |
| `gcore_instancev2` | `gcore_cloud_instance` plus `gcore_cloud_port` | instance `p/<instance_id>` (no region), port `p/<port_id>` | Source-read; global API live-tested from v2 state, not rehearsed from v0 |
| `gcore_baremetal` | `gcore_cloud_baremetal_server` plus one `gcore_cloud_port` per interface | server `p/<server_id>`, port `p/<port_id>` (no region) | Rehearsed from 0.37.3, after rc.3 |
| `gcore_volume` | `gcore_cloud_volume` | `p/r/<volume_id>` | Rehearsed on rc.2 |
| `gcore_securitygroup` | `gcore_cloud_security_group` plus `gcore_cloud_security_group_rule` | group `p/r/<id>`, rule `p/r/<group_id>/<rule_id>` | Source-read |
| `gcore_keypair` | `gcore_cloud_ssh_key` | `p/<ssh_key_id>` (no region) | Rehearsed from 0.8.3 and 0.34.0 |
| `gcore_loadbalancerv2` | `gcore_cloud_load_balancer` | `p/r/<lb_id>` | Rehearsed from 0.8.3 on rc.2 |
| `gcore_lblistener` | `gcore_cloud_load_balancer_listener` | `p/r/<listener_id>` | Rehearsed from 0.8.3 on rc.2, with a workaround |
| `gcore_lbpool` | `gcore_cloud_load_balancer_pool` | `p/r/<pool_id>` | Rehearsed from 0.8.3 on rc.2, with workarounds |
| `gcore_lbpool.health_monitor` | `gcore_cloud_load_balancer_pool_health_monitor` | `p/r/<pool_id>` | Source-read |
| `gcore_lbmember` | `gcore_cloud_load_balancer_pool_member` | `p/r/<pool_id>/<member_id>` | Rehearsed from 0.8.3 |
| `gcore_dns_zone` | `gcore_dns_zone` | `<zone_name>` | Source-read |
| `gcore_dns_zone.dnssec` | `gcore_dns_zone_dnssec` | `<zone_name>` | Source-read |
| `gcore_cdn_origingroup` | `gcore_cdn_origin_group` | `<origin_group_id>` | Rehearsed from 0.34.0, after rc.3 |
| `gcore_cdn_resource` | `gcore_cdn_resource` | `<resource_id>` | Rehearsed from 0.34.0, after rc.3 |
| `gcore_cdn_rule` | `gcore_cdn_resource_rule` | `<resource_id>/<rule_id>` | Rehearsed from 0.34.0, after rc.3 |
| `gcore_cdn_sslcert` | `gcore_cdn_certificate` | `<ssl_id>` | Source-read |
| `gcore_waap_domain` | `gcore_waap_domain` | `<domain_id>` | Rehearsed from 0.34.0, after rc.3 |
| `gcore_waap_domain.settings` | `gcore_waap_domain_settings` | `<domain_id>` | Rehearsed from 0.34.0, after rc.3 |
| `gcore_waap_policy` | one `gcore_waap_domain_policy` per policy | `<domain_id>/<policy_id>` | Rehearsed from 0.34.0, after rc.3 |
| `gcore_waap_advanced_rule` | `gcore_waap_domain_advanced_rule` | `<domain_id>/<rule_id>` | Rehearsed from 0.34.0, after rc.3 |
| `gcore_waap_custom_rule` | `gcore_waap_domain_custom_rule` | `<domain_id>/<rule_id>` | Rehearsed from 0.34.0, after rc.3 |

## Data Sources

| v0 | v2 | Status |
| --- | --- | --- |
| `gcore_k8sv2_kubeconfig` | `gcore_cloud_k8s_cluster_kubeconfig` | Rehearsed. Same inputs, same base64 `client_certificate`, `client_key`, `cluster_ca_certificate`, `host` |
| `gcore_network` | `gcore_cloud_network` | Rehearsed. `name = "…"` becomes `find_one_by = { name = "…" }`; `.id` and `.subnets` (subnet IDs) are exported |
| `gcore_securitygroup` | `gcore_cloud_security_group` | Rehearsed. `name = "…"` becomes `find_one_by = { name = "…" }` |
| `gcore_cdn_client_config` (a v0 resource) | `gcore_cdn_client_config` (a data source) | Source-read. See [CDN client config](#cdn-client-config) |
| `gcore_waap_domain_policy` | `gcore_waap_domain_policies` | Rehearsed from 0.34.0, after rc.3. v0 found one policy by `name` and `group`. v2 lists the policies of a domain in `items`: filter by `group` and `name`. The v2 data source with the v0 name reads one policy by `policy_id` |

A v0 data source left in state does not break the v2 plan, even when v2 has a data source with the same type name
and another schema. A refresh-only apply replaces the entry. An apply also drops entries whose data source is no
longer in the configuration.

## Per-Type Changes And Hazards

### Network and subnet

A type rename only. The v0 subnet argument `connect_to_network_router` does not exist in v2. Remove it if the
configuration sets it. A v2 subnet never connects to a router on create. To connect a subnet, list it in the
`interfaces` of a `gcore_cloud_network_router`. An adopted subnet keeps the router connections it already has.

### Router

Blocks become attributes: `external_gateway_info = { ... }` and `interfaces = [{ ... }]`. v2 interfaces take
only `subnet_id`. Drop the v0 interface `type`.

v2 does not read `interfaces` back from the API. `subnet_id` is `no_refresh`, so an imported router has
`interfaces = [{}]`. Without a workaround the plan re-attaches a subnet that is already attached.
Add `lifecycle { ignore_changes = [interfaces] }`.

If the imported router has an external gateway, add `external_gateway_info` to keep it. Copy `enable_snat`
from the imported state. The v0 provider could create a gateway even when the block was missing. For those
routers, the value is usually `external_gateway_info = { enable_snat = false }`.

If you omit `external_gateway_info` for a router with a gateway, the plan removes the gateway in place.
This can break outbound traffic and floating IP connectivity. Review the plan before applying.

### Kubernetes cluster

`pool { ... }` blocks become one `pools = [{ ... }]` list. There is no separate v2 pool resource.
The import ID is the cluster **name**, not a UUID.

Pools are compared by list position in the plan. Import returns them in API order, which need not match the
configuration. A mismatch shows as flavor, node-count, name, taint and label swaps between pools.
The provider updates pools by name, so apply would not change them, but the plan cannot pass review.
Order `pools` in configuration to match the imported order, and confirm the plan shows no pool changes.

v2 has no cluster-level `security_group_rules`. See the next section.

`authentication { oidc { ... } }` becomes `authentication = { oidc = { ... } }` with the same field names. Rehearsed
from 0.34.0: it imports without a diff, and the unset OIDC fields are Computed. v0 before about 0.30 has no
`authentication` block.

**`keypair` holds whatever the cluster was created with, and it is RequiresReplace.** Configurations often pass
`gcore_keypair.x.sshkey_id`, the key's UUID, where v0 documents a name. The API stores and returns that UUID. Keep
it: `keypair = gcore_cloud_ssh_key.x.id`. Switching to `.name` plans a **cluster replacement**. Check the value
with `GET /cloud/v2/k8s/clusters/<p>/<r>/<name>` → `keypair`.

### Cluster security-group rules

v0 `gcore_k8sv2.security_group_rules` managed rules on the platform-created worker security group
`<cluster_name>-<region_id>-<project_id>-worker`. The v0 state holds its ID as `security_group_id`, and each
rule's `id`.

In v2, declare one `gcore_cloud_security_group_rule` per rule. Resolve `group_id` with
`data "gcore_cloud_security_group"` and `find_one_by = { name = "..." }`. Build the name from literals and variables.
Do not add `depends_on` to that data source, and do not reference cluster attributes in it: every rule attribute forces
replacement, and an unknown `group_id` turns the imports into
destroy-and-recreate.

Before adoption, check that the rules exist. v0 adds them only after the cluster is ready, and it only logs
failures. An interrupted create leaves the cluster without them, and v0 then plans `+ security_group_rules`.

### Reserved fixed IP

v2 has no reserved fixed IP type. A reserved fixed IP is a port, so adopt it as `gcore_cloud_port`. The import ID
is `<project_id>/<port_id>`, without a region. The port ID is the v0 resource ID. A reserved fixed IP in a v2
`2.0.0-rc` state uses the same steps: `state rm`, then import as `gcore_cloud_port`.
A reserved fixed IP that is a load balancer `vip_port_id` moves the same way. Point `vip_port_id` at
`gcore_cloud_port.<name>.id`. The port keeps its UUID, so the load balancer is not replaced.
The provider docs of `gcore_cloud_port` have the full table in their migration section.

| v0 `gcore_reservedfixedip` | v2 `gcore_cloud_port` |
| --- | --- |
| `type = "external"` | Omit `network_id` and `ip_assignments` |
| `type = "subnet"`, `network_id`, `subnet_id` | `network_id`, `ip_assignments = [{ subnet_id = ... }]` |
| `type = "any_subnet"`, `network_id` | `network_id` only |
| `type = "ip_address"`, `subnet_id`, `fixed_ip_address` | `network_id`, `ip_assignments = [{ subnet_id = ..., ip_address = ... }]` |
| `ip_family = "dual"` | One `ip_assignments` entry for an IPv4 subnet and one for an IPv6 subnet |
| `type = "port"`, `port_id` | Import that port. If its `managed_by` is set, read it with `data "gcore_cloud_port"` instead |
| `is_vip`, `allowed_address_pairs { ip_address, mac_address }` | `allowed_address_pairs = [{ ip_address = ... }]` on each port that may use the address. v2 has no `mac_address` |
| `project_name`, `region_name` | Not supported. Use `project_id` and `region_id` |
| `project_id`, `region_id` | Same, but required. v2 does not take them from the provider `cloud_project_id` and `cloud_region_id`, so write the values of the port |

Outputs change. `fixed_ip_address` becomes the IPv4 entry of `ip_assignments`, and `port_id` becomes `id`.
Rewrite outputs and downstream `terraform_remote_state` consumers, for example
`one([for a in gcore_cloud_port.x.ip_assignments : a.ip_address if !strcontains(a.ip_address, ":")])`.

The `ip_assignments` order after import is the API order. If the plan only reorders entries, write the config in
the plan's order. A reorder applies in place and keeps the addresses, but it is still a PATCH: avoid it during
adoption.

**VIP flag.** The API does not delete a port whose old VIP flag is on. It returns `resource-in-use` with an empty
`blocking_resources`. Before adoption, check `GET /cloud/v1/reserved_fixed_ips/<p>/<r>/<port_id>` for
`is_vip`. If it is `true`, plan `is_vip = false` with the old provider, and confirm the shared address on the
ports that use it.

### Floating IP

In v2, an omitted `port_id` means **detach**, because it uses null-for-removal. v0 ignored attachments made
outside Terraform. If the IP is attached by hand, by a script or by a controller, the v2 plan detaches it.
Either set `port_id` explicitly or add `lifecycle { ignore_changes = [port_id, fixed_ip_address] }`.
Always ask whether floating IPs are attached outside Terraform before proposing a plan, and confirm the
answer with an API read. v0 state does not record such attachments.

### Instance

The v2 instance uses the global instance API. It references its volumes and ports by ID and does not create them.
The earlier rehearsal from `0.31.3` used the region API schema with inline volumes and interfaces, so it no longer
applies. Rehearse again before a live adoption.

| v0 | v2 |
| --- | --- |
| `flavor_id` | `flavor_name` |
| `keypair_name` | `ssh_key_id`, the UUID of the key. Forces replacement, so use the key the VM was created with |
| `volume { volume_id, boot_index = 0 }` | `boot_volume_id`. Import the volume as `gcore_cloud_volume` |
| other `volume { volume_id }` | `data_volume_ids`, in place. Import each volume as `gcore_cloud_volume` |
| `interface { ... }` | `interfaces = [{ port_id }]`. Import each port as `gcore_cloud_port` with `p/<port_id>` |
| `interface { security_groups = [id] }` | `security_group_ids` on the port |
| `interface { existing_fip_id }` | Not on the instance. Set `port_id` on a `gcore_cloud_floating_ip` (see below) |
| `interface { type = "reserved_fixed_ip", port_id }` | `interfaces = [{ port_id }]` with the same port. Import the reserved fixed IP as `gcore_cloud_port` with `p/<port_id>` |
| `server_group` | `placement_group_id`, in place |
| `metadata_map` | `tags`. The API's system tags (`os_*`, `image_*`, `task_id`) are in `system_tags`, so a user map imports clean |
| `name_template` | Not supported. Render `name` in HCL |
| `user_data`, `password` | `user_data`, `password_wo`. Not read on import, see below |
| `project_id`, `region_id` | Same, but required. v2 does not take them from the provider `cloud_project_id` and `cloud_region_id`, so write the values of the instance |

**Ports.** v0 created a port for each interface. Read the port IDs and IPs per VM from the data source
`gcore_cloud_instance` (`interfaces[].port_id`) or `GET /cloud/v1/instances/<p>/<r>/<id>/interfaces`, and import each
one. Declare each port with its live network, subnet and IP, and check that the port plans no change.

**Interface order.** `interfaces` is the NIC order. The API keeps the create order and rejects a reorder with a 400
("The interfaces keep the order of the create"). Order `interfaces` to match the API order, or the plan shows an
update that fails at apply. With `for_each`, a per-entry flag works, for example `fe_first = true` choosing
`concat(fe, be)` over `concat(be, fe)`. Don't assume one rule for every VM.

**Floating IP.** The v2 instance does not attach, detach or read floating IPs. For each v0 `existing_fip_id`, set
`port_id` and `fixed_ip_address` on the matching `gcore_cloud_floating_ip` to the interface's port, for example
`gcore_cloud_port.x.id` and `gcore_cloud_port.x.ip_assignments[0].ip_address`.
Without `port_id` the plan detaches the IP (see the floating IP section).

**`name`.** `name` is Optional and Computed: omitting it keeps the live name. v2 has no `name_template`. Render the
name instead, for example `name = replace(var.template, "{instance_role}", each.key)`.

**Not read on import.** No API response returns `user_data` or the password. After an import, a configured
`user_data` or `password_wo_version` plans a replacement. Add them to `lifecycle { ignore_changes = [...] }`.
The instance has no import adoption.

**v0 import workarounds.** VMs created outside Terraform and imported into v0 often needed `keypair_name = ""` or
`name_template = ""`. In v2, omit `ssh_key_id`; there is no `name_template`.

### Bare metal server

Rehearsed from `0.37.3` with a public interface and a private subnet interface, together with the SSH key,
network and subnet of the server. The plan showed imports only, and the next plan was empty.

v2 has no interface blocks. Every interface of the server is a port, so import each one as `gcore_cloud_port`
and list them in `interfaces`. Read the port IDs from `data "gcore_cloud_baremetal_server"` (`interfaces[].port_id`)
or from `GET /cloud/v1/projects/<p>/baremetal/servers/<server_id>`. Both return the ports in API order.
In the rehearsed layout, one trunk, the first port is the trunk parent and the other ports are its subports.
Other layouts differ: a DPU or SmartNIC server has no trunk (`trunk` and `port_group` are `null`). Check
`interfaces[].trunk` and `interfaces[].port_group` in the data source before you write the configuration.

| v0 `gcore_baremetal` | v2 `gcore_cloud_baremetal_server` |
| --- | --- |
| `flavor_id` | `flavor_name` |
| `image_id` | Same. Required in v2 |
| `keypair_name` | `ssh_key_id`, the ID of a `gcore_cloud_ssh_key`. Import reads the key ID, so it matches without adoption |
| `metadata_map` | `tags`. The API's system tags (`image_*` and others) are filtered out, so a user map imports clean |
| `interface { type = "external" }`, `interface { type = "subnet" or "any_subnet", network_id, subnet_id }` | `interfaces = [{ port_id = gcore_cloud_port.<name>.id }]`, one entry per port. The `gcore_cloud_port` needs only `project_id` and `region_id` to import clean |
| `interface { type = "reserved_fixed_ip", port_id }` | Import the reserved fixed IP as `gcore_cloud_port` (see [Reserved fixed IP](#reserved-fixed-ip)) and use it in `interfaces`. Source-read |
| `interface { fip_source, existing_fip_id }` | Not on the server. Set `port_id` on a `gcore_cloud_floating_ip` (see [Floating IP](#floating-ip)). Source-read |
| `interface { order, is_parent }` | Not supported. The order of `interfaces` decides (see below) |
| `apptemplate_id` | Not supported. Set `image_id` to the server's current image, read from the data source or the GET above. A different image rebuilds the server and erases its disk. Source-read |
| `name_template`, `name_templates`, `username`, `app_config` | Not supported. Remove them |
| `password` | Leave `password_wo` and `password_wo_version` unset. A new `password_wo_version` rebuilds the server |
| `user_data` | Same, but never read back. After the import, a configured `user_data` plans a rebuild: add `lifecycle { ignore_changes = [user_data] }` |
| `project_name`, `region_name` | Not supported. Use `project_id` and `region_id` |
| `project_id`, `region_id` | Same, but required. v2 does not take them from the provider `cloud_project_id` and `cloud_region_id` |

**Rebuilds erase the disk.** A change of `name`, `tags` or `interfaces` updates the server in place. A change of
`image_id`, `ssh_key_id`, `user_data` or `password_wo_version` rebuilds the server in place, which writes the image
to the local disk again. Removing `ssh_key_id` or `user_data`, or changing `project_id`, `region_id` or
`flavor_name`, replaces the server. During adoption, accept no plan that rebuilds or replaces the server.

**Interface order.** Write `interfaces` in API order (with a trunk, the parent comes first). With the entries swapped, the plan
updates `interfaces` in place, swapping `port_id` between the entries. Fix the order in the configuration instead
of applying that plan.

### Volume

Add `source = "image"` (or `snapshot` / `new-volume`), then keep `image_id`, `size`, `name` and `type_name`.

**`type_name` is read on import.** It comes from the API's `volume_type`. A matching value plans nothing, and an
omitted one keeps the imported type. A different value is an API change. Between `standard` and `ssd_hiiops`, the
volume is retyped in place. Any other pair plans a replacement. Reject both, and set `type_name` to the live type.

**Import adoption.** Import doesn't read `source`, `image_id`, `snapshot_id`, `instance_id_to_attach_to` or
`attachment_tag`. They are create-only, and they adopt after import: the plan warns "Adopting create-only attributes into state after import", and the values
are written to state, not sent to the API. The apply fails if `image_id` contradicts the volume's image metadata,
or `instance_id_to_attach_to` its attachments. `source`, `snapshot_id` and `attachment_tag` are trusted as
configured. Do not put `source` in `ignore_changes`: the plan then refuses the adoption.

### SSH key

`sshkey_name` becomes `name`; `public_key` and `project_id` stay. v0 `sshkey_id` is the key's UUID and becomes
`.id`. `name` and `public_key` force replacement, so copy them exactly. `shared_in_project` defaults to `true`;
keys created by v0 are already shared, so it imports without a diff. Check `GET /cloud/v1/ssh_keys/<p>` for keys
created another way.

### Load balancer, listener, pool, member

Rehearsed from 0.8.3 with an LB on a reserved external IP (`vip_port_id`), an HTTP and a TCP listener, two PROXY
pools with TCP health monitors, and members as separate resources. The LB and members import without a diff.

**Pool `members` is wiped unless ignored.** The v2 pool's `members` is Optional and Computed, with a plan modifier
that turns an omitted value into `[]` once state exists. An imported pool whose config omits `members` plans
`members = []`, and the PATCH removes every member. With members managed as `gcore_cloud_load_balancer_pool_member`
resources, add `lifecycle { ignore_changes = [members] }` to the pool. This is permanent, not part of the
temporary `migration.tf`. Do not declare members both inline and as separate resources.

**Pool parents.** v0 `loadbalancer_id` becomes `load_balancer_id`. Import fills `listener_id` and
`load_balancer_id` from the pool's listener and load balancer lists. A configured value from those lists plans
nothing. Any other value plans a replacement.

**VIP network.** Import fills `vip_network_id`, `vip_subnet_id` and `vip_port_id`. Keep v0 `vip_network_id` and
`vip_subnet_id`, or leave them unset. A value that differs from the imported one plans a replacement.

**VIP port.** A v0 `vip_port_id` that names a `gcore_reservedfixedip` becomes `gcore_cloud_port.<name>.id`. Omit
`security_group_ids` on that port: the load balancer added its own group, and a configured value plans a change.

**Listener create-only attributes.** Import reads `insert_x_forwarded` and `default_pool_id`. Set them to the
listener's live values or omit them. Another value plans a replacement.

**Optional-only fields that import fills.** Listener `admin_state_up` and `user_list`, and pool
`timeout_member_connect` and `timeout_member_data`, have no default and aren't Computed. Import reads the live
values (`true`, `[]`, `0`, `0`), so leaving them unset plans `-> null`, and the PATCH sends `null`. Set them to the
live values. See the `value -> null` rule in [the adoption procedure](adoption-procedure.md).

**Health monitor.** Since `2.0.0-rc.3` the pool has no `healthmonitor` attribute. The v0 `health_monitor { ... }`
block becomes a `gcore_cloud_load_balancer_pool_health_monitor` resource with `pool_id` and the same fields,
imported by pool ID. A pool without that resource keeps its monitor, unmanaged. `type` forces replacement, so copy
it exactly. `admin_state_up` defaults to `true` and `max_retries_down` to `3`: set them when the live values differ.
`domain_name` and `http_version` are Optional-only, so set them to the live values (the `value -> null` rule).

The LB `flavor` is `no_refresh`, but import fills it from the API's flavor name, so a matching `flavor` doesn't plan
a resize.

**Members from external discovery.** `for_each` over a `data "external"` script that lists node IPs is common.
A script that uses `curl -s` without error checks returns `{}` on a connection reset, and the plan then destroys
every member. That happens on v0 too. Recommend `set -euo pipefail`, `curl -fsS --retry 3`, and an exit code of 1
when the list is empty. The keys of the member `import` map must equal the script's output at migration time.

### DNS zone

v2 keeps the type name, so remove the v0 entry from state and import the zone by its name like any other type.
`enabled`, `contact`, `expiry`, `meta`, `nx_ttl`, `primary_server`, `refresh` and `retry` keep their names: copy
them as they are. Leaving out `enabled = false` plans to turn a disabled zone back on. Remove `serial`: it is
read-only in v2, so the plan rejects it. In v2 the zone's `dnssec_enabled` is read-only too.

Import doesn't read `meta` back, so a zone with `meta` plans an update that adds it. The update writes the configured
values, so check that they match the live ones before you apply.

**DNSSEC moves to its own resource.** For a v0 zone with `dnssec = true`, add a `gcore_dns_zone_dnssec` with
`name` set to the zone name and `enabled = true`, and import it by the zone name. It imports without a diff and
exposes the DS record (`ds`, `key_tag`, `digest`, `public_key` and more) to pass to the registrar. Destroying it
turns DNSSEC off on the zone. For a v0 zone with `dnssec` unset or `false`, no DNSSEC resource is needed.

### CDN options

This section applies to `gcore_cdn_resource` and `gcore_cdn_resource_rule`.

`options { ... }` and every option block inside it become attributes: `options = { gzip_on = { ... } }`.
A v0 `dynamic` block becomes a conditional value, for example
`ip_address_acl = var.ip_acl != null ? { enabled = true, policy_type = "allow", excepted_values = var.ip_acl } : null`.
A `null` option is the same as an option left out. Option names and their fields keep their v0 names.
In v2, `enabled` and the value field are required in nearly every option. A module that passes
`lookup(x, "enabled", null)` still works while the caller sets both. An option without one of them fails at plan.
v0 let some options leave a field out, for example `waap { value = true }`. Add the missing field with the live
value from `GET /cdn/resources/<id>`: here `waap = { enabled = true, value = true }`.

**An option left out of the configuration is not managed.** v2 does not turn it off and does not read it into the
plan: the object keeps the option's live setting, and the plan shows nothing. v0 turned off an option that was
removed. So after adoption, an option that is live but not in the configuration stays as it is. This is the
documented v2 behaviour, not a migration diff. To turn an option off, keep it with `enabled = false`.
Do not copy live options into the configuration only to make it complete.

The rehearsal covered `allowed_http_methods`, `cors`, `edge_cache_settings`, `fastedge`, `force_return`, `gzip_on`,
`host_header`, `http3_enabled`, `ignore_query_string`, `ip_address_acl`, `proxy_read_timeout`,
`redirect_http_to_https`, `response_headers_hiding_policy`, `rewrite`, `sni`, `stale`, `static_request_headers`,
`static_response_headers`, `tls_versions`, `waap` and `websockets`.
The other options follow the same conversion rule but are source-read.

Value changes inside options:

| v0 | v2 |
| --- | --- |
| `fastedge { on_request_headers { ... } }` | `fastedge = { enabled = true, on_request_headers = { ... } }`. `app_id` is a string: use `tostring()` on a number |
| `static_response_headers { value { name, value, always } }` | `static_response_headers = { enabled, value = [{ name, value, always }] }` |
| `sni { sni_type = "dynamic" }` | The same fields. `custom_hostname` is needed only for `sni_type = "custom"` |
| `edge_cache_settings { default = "…" }` | The same fields. Leave `value` out when v0 set only `default` |

`proxy_next_upstream`, `response_headers_hiding_policy.excepted` and the other value lists of names compare
without order, and header names without case. Copy them as they are in v0.

**v0 baseline.** v0 plans a case-only update of `response_headers_hiding_policy.excepted` on every run, for
example `"x-robots-tag"` to `"X-Robots-Tag"`: the API returns header names in lower case. Accept this one diff in
the v0 baseline plan and do not apply it. v2 compares the names without case, so the diff is gone after adoption.

### CDN origin group

`origin { source, enabled, backup }` blocks become one `sources = [{ source, enabled, backup }]` list, in the same
order. `name`, `use_next` and `proxy_next_upstream` keep their names. `proxy_next_upstream` is a set, so its order
does not matter.

The v0 `auth { s3_* }` block becomes an S3 entry in `sources` with `origin_type = "s3"` and a `config` object.
The S3 keys are write-only in v2 and import cannot read them. This case is untested.

A group that leaves `proxy_next_upstream` out, and a source that leaves `backup` out, import without a diff.

Other resources reference the group by `.id`, as in v0.

### CDN resource

The type keeps its name, so remove the v0 entry from state and import the resource by its ID like any other type.
`cname`, `description`, `origin_group`, `origin_protocol`, `secondary_hostnames`, `ssl_enabled`, `ssl_data`,
`active`, `primary_resource` and the `proxy_ssl_*` arguments keep their names. Convert `options` as described in
[CDN options](#cdn-options).

v2 has no `origin` argument. A v0 resource that set `origin` in place of `origin_group` needs the ID of the
origin group that v0 created for it, from v0 state. This case is untested.

The resource does not list its rules. Rules are `gcore_cdn_resource_rule` resources.

`gcore_cdn_sslcert` becomes `gcore_cdn_certificate`, with the same `name`, `automated` and `validate_root_ca`
arguments, and `ssl_data` references its `.id` as before. The adoption of a certificate is untested.

An uploaded certificate needs more than the rename. v0 `cert` becomes `ssl_certificate_wo` and `private_key`
becomes `ssl_private_key_wo`. Both are write-only: v2 sends them to the API and never stores them in state, and
they need Terraform 1.11. Leave `ssl_certificate_wo_version` unset for the adoption. Imported state has no value
for it, so setting it is expected to plan an update that sends the certificate again. Set it later, when you
rotate the certificate.

`waap_domain_id` is the ID of the WAAP domain that the CDN creates when `options.waap` is on. Use it for
`gcore_waap_domain` (see below).

### CDN rule

`gcore_cdn_rule` becomes `gcore_cdn_resource_rule`. `origin_protocol` becomes `override_origin_protocol`: in v2,
`origin_protocol` is read-only and shows the protocol in effect. `resource_id`, `name`, `rule`, `rule_type`,
`weight`, `active` and `origin_group` keep their names. Convert `options` as described in
[CDN options](#cdn-options).

The import ID needs the CDN resource ID and the rule ID. v0 state holds them as `resource_id` and `id`.
For rules made with `for_each`, build one map from the `for_each` key to the rule ID per CDN resource, and use one
`import` block with `for_each`.

### CDN client config

The v0 `gcore_cdn_client_config` is a resource. v2 has only a data source with the same type name, so there is
nothing to import. Remove the v0 entry with `terraform state rm`, and read the account with a `data` block.
The v0 delete only clears the state entry and never calls the API, so removing it changes nothing in the account.

`utilization_level` is read-only in v2: Terraform can no longer set it. v0 set it on create and update.
The account keeps the value v0 last set, and the v2 data source reports it.

`service` is a nested object in v2, not a list: `service[0].status` becomes `service.status`.
`service.enabled` does not exist in v2. The API deprecated it: it is always `true`. Read `service.status` instead.
`cname`, `created`, `updated`, `use_balancer`, `auto_suspend_enabled` and `cdn_resources_rules_max_count` keep their names.

### WAAP domain

v0 found the domain by `name`. v2 takes `domain_id` and has no `name` argument:

```hcl
resource "gcore_waap_domain" "site" {
  domain_id = gcore_cdn_resource.site.waap_domain_id
  status    = "active"
}
```

The ID is the v0 resource's `id`. If the configuration also manages the CDN resource of the domain, reference
its `waap_domain_id` as above and remove the v0 `depends_on`. Otherwise set the number.
If the CDN resource is in a child module, add a module output for `waap_domain_id`. It is a string and `domain_id`
is a number: Terraform converts it, and the plan stays clean.

v2 exports both `id` and `domain_id` with the same value, so references to `.id` can stay.

**The v0 `settings` block moves to its own resource.** `gcore_waap_domain` in v2 has no `settings`. Declare a
`gcore_waap_domain_settings` with the same `ddos` and `api` fields as attributes, and import it by the domain ID:

```hcl
resource "gcore_waap_domain_settings" "site" {
  domain_id = gcore_waap_domain.site.domain_id
  api = {
    is_api = true
  }
}
```

So a v0 domain with a `settings` block becomes two imports with the same ID. v0 state has no separate entry for the
settings: add this import by hand. Settings left out of the configuration keep their live values, and the import
shows no diff for them. Without this resource the settings stay as they are, unmanaged.

The resource creates and deletes nothing: it takes over the domain and sets `status`. Destroy leaves the domain
in place. Manage each domain from one configuration only.

### WAAP policies

v0 managed all policies of a domain in one `gcore_waap_policy` with a `policies` map from policy ID to `true` or
`false`. v2 has one `gcore_waap_domain_policy` per policy, with `domain_id`, `policy_id` and `mode`.
The policy IDs are the same, and v0 state holds them as the keys of `policies`.

`for_each` keys must be known at plan time, so key the resources by a static name, not by a looked-up ID.
A configuration that looked IDs up by name and group can keep doing so:

```hcl
data "gcore_waap_domain_policies" "all" {
  domain_id = gcore_waap_domain.site.domain_id
}

resource "gcore_waap_domain_policy" "common" {
  for_each  = local.policies # "<group>::<name>" => { group, name, enabled }
  domain_id = gcore_waap_domain.site.domain_id
  policy_id = one([
    for p in data.gcore_waap_domain_policies.all.items : p.id
    if lower(p.group) == lower(each.value.group) && lower(p.name) == lower(each.value.name)
  ])
  mode = each.value.enabled
}
```

Policy names repeat across groups, so match on both. v0 ignored case in both, and `lower()` keeps that.
Import each policy with `<domain_id>/<policy_id>`, using a map with the same keys as the resource. A domain has dozens of policies, so the import list is long: generate it
from v0 state, do not type it. [The adoption procedure](adoption-procedure.md) has the command.
One `gcore_waap_policy` becomes one import per policy, so the import count is much higher than the v0 address count.

Policies are built in. Terraform never creates or deletes them, and a policy without a resource keeps its mode.

### WAAP advanced rule

`gcore_waap_advanced_rule` becomes `gcore_waap_domain_advanced_rule`. `domain_id`, `name`, `enabled`, `source`,
`description` and `phase` keep their names. The `action` block becomes an attribute, and an action without
settings is an empty map:

| v0 | v2 |
| --- | --- |
| `action { allow = true }` | `action = { allow = {} }` |
| `action { block { status_code, action_duration } }` | `action = { block = { status_code, action_duration } }` |

`captcha`, `handshake` and `monitor` follow `allow`. `tag` follows `block`. Only the `allow` action is checked.

### WAAP custom rule

`gcore_waap_custom_rule` becomes `gcore_waap_domain_custom_rule`. `domain_id`, `name`, `enabled` and `description`
keep their names, and the rule IDs are the same. `action` converts as for the advanced rule.

v0 grouped all conditions in one `conditions` block. In v2, `conditions` is a list with one condition per entry.
The fields inside each condition keep their names:

| v0 | v2 |
| --- | --- |
| `conditions { url { url, match_type, negation } }` | `conditions = [{ url = { url, match_type, negation } }]` |
| `conditions { url { ... } ip { ... } }` | `conditions = [{ url = { ... } }, { ip = { ... } }]` |

**Take the order of the list from the API, not from the v0 block.** v0 sent the conditions of a rule in no fixed
order, and v2 imports them as an ordered list. For a rule with more than one condition, read
`GET /waap/v1/domains/<domain_id>/custom-rules/<rule_id>` and write the list in the order of its `conditions`.
A different order plans an update.

**Stop on `response_header` and `response_header_exists` conditions.** v0 accepts them, but the API no longer
accepts them on create or update, and v2 has no attribute for them. v2 imports such a condition as an empty one,
with the warning "Condition cannot be managed by Terraform", and the next apply that changes the rule removes it.
Search the v0 configuration for both names before you remove any state entry. Do not adopt an affected rule, and
do not drop the condition to get a clean plan. Tell the user, and let them choose: replace the condition first, or
leave the rule outside Terraform.

The rehearsal covered single-condition rules with the `url` and `organization` conditions and the `allow` action.
The other conditions and actions, and rules with several conditions, are source-read.
