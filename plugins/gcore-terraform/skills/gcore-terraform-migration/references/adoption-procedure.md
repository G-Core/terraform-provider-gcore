# Adoption Procedure

Use this only after the [handover gates](handover.md) pass for the root being migrated:
known state authority, frozen writers, a tested backup, and a clean v0 plan.
Rehearse it on disposable resources first. Each numbered step that writes state or calls the API needs its own
approval.

## Why Not `moved` Or `removed`

v0 and v2 share one provider source address, and the v2 binary has no schema for any v0 type.

- A `moved` block across types fails: v2 has no state upgraders or move support for v0 types.
- A `removed { lifecycle { destroy = false } }` block also fails. The plan cannot read the v0 entry:
  `no schema available for gcore_network.k8s while reading state`.
- `terraform state rm` works, because it edits state without a provider schema.

So the v0 entries are removed from state before the first v2 plan, and `import` blocks then adopt the objects.
Between those two steps, state no longer tracks the resources. The backup is the only way back.

## 1. Collect Identities (user-run, read-only)

Ask the user to run this in the initialized v0 root and share `v0-identities.tsv`. It holds only addresses and IDs,
not attribute values. It covers resources inside modules too, and the first column is the list of addresses that
step 3 removes:

```sh
terraform show -json | jq -r '
  [.. | objects | select(.mode? == "managed" and ((.type? // "") | startswith("gcore_")))][]
  | [.address, .values.id,
     (.values.security_group_id // ""),
     ((.values.security_group_rules // []) | map(.id) | join(",")),
     ((.values.resource_id // .values.domain_id // "") | tostring),
     ((.values.policies // {}) | keys | join(","))]
  | @tsv' > v0-identities.tsv
```

The fifth column is the parent ID of a CDN rule (`resource_id`) or of a WAAP rule or policy set (`domain_id`).
The sixth lists the policy IDs of a `gcore_waap_policy`. Both are parts of v2 import IDs.
A `gcore_waap_domain` with a `settings` block has one row, but it needs two imports (see the mapping).
Columns can be empty. Read the file with `cut -f` or `awk -F'\t'`, not with `IFS=$'\t' read`, which merges empty
columns.

If the configuration looks policy IDs up with `data "gcore_waap_domain_policy"`, also collect the lookup-to-ID
pairs. The columns are the data source address, its `for_each` key or `count` index (empty without one), the policy
ID and the domain ID. Build the policy import map from this file, not from the sixth column above, which has the
IDs but not the keys. The import map then uses the same keys as the resource:

```sh
terraform show -json | jq -r '
  [.. | objects | select(.mode? == "data" and .type? == "gcore_waap_domain_policy")][]
  | [.address, (.index // "" | tostring), .values.id, (.values.domain_id | tostring)]
  | @tsv' > v0-policy-ids.tsv
```

Without that data source, read `GET /waap/v1/domains/<domain_id>/rule-sets` and match the group and name of each
rule.

To match security-group rules to their v2 resources, the user reads the rule fields locally with
`terraform state show`. Rule descriptions are free text, so they stay out of the shared output.

Add the project and region from configuration to build the v2 IDs in [the mapping](v2-mapping.md).
CDN and WAAP IDs have no project or region.

State is not evidence for two facts, so read them from the API (GET only):

- **Floating IP attachment.** v0 does not record attachments made outside Terraform, so its state can show
  `port_id = ""` for an attached IP. Check `GET /cloud/v1/floatingips/<p>/<r>/<id>` for `port_id`.
- **Pool order.** v0 state keeps configuration order, but the v2 import returns API order. Take the order from
  `GET /cloud/v2/k8s/clusters/<p>/<r>/<name>`, under `pools[].name`.
- **Instance interfaces.** v0 state doesn't record the attach order or the ports. Take them from
  `GET /cloud/v1/instances/<p>/<r>/<id>/interfaces` for every VM: the order, the `port_id`s and the IPs. Each port
  becomes a `gcore_cloud_port` import.
- **Cluster keypair.** Take `keypair` from `GET /cloud/v2/k8s/clusters/<p>/<r>/<name>`. It is often an SSH key
  UUID, not a name, and the v2 attribute forces replacement.

Record a no-recreate baseline too: node and instance IDs with `created_at`, port IDs and IPs per instance,
floating IP to port attachments, security-group rule IDs, and router interface subnets.

## 2. Rewrite Configuration

Work on a branch. Keep the v0 configuration and lockfile recoverable.

- Change the constraint to the exact target, for example `version = "2.0.0"`, and commit the new lockfile.
  Child modules often repeat the constraint. Update each one, so that no module still states a v0 range.
- Rename types and convert blocks to attributes as the mapping describes. Update every reference, including
  `depends_on`, outputs, and data sources in other roots.
- Apply the per-type workarounds: router `ignore_changes = [interfaces]`, pool order, standalone cluster rules,
  and floating IP attachment handling.
- Leave unrelated providers at their recorded versions. `terraform init -upgrade` would upgrade them too.
  Instead, delete only the `g-core/gcore` block from `.terraform.lock.hcl` and run plain `terraform init`.
- Keep the credential variable and pass it to `api_key`: a v0 permanent API token is accepted as a v2 API key.

**A local build as the target.** A rehearsal can use a build that is not published, served through `dev_overrides`
in the CLI configuration. Terraform then ignores the version constraint and the lockfile for that provider.
Remove the gcore lock entry and skip `terraform init`: it would look for the constraint in the registry.
`validate`, `state rm`, `plan` and `apply` run without it. Pin the exact version and commit the lockfile once the
release is published. A local build is a rehearsal target only.

Add a temporary `migration.tf` with one `import` block per object:

```hcl
import {
  to = gcore_cloud_network.k8s
  id = "<project>/<region>/<network_id>"
}
```

For a `for_each` resource, generate a map from the step 1 output and use one block per type
(needs Terraform 1.7). This scales to hundreds of objects unchanged. `import` blocks go in the root module only:
address a resource in a child module as `module.<name>.<type>.<name>`.

```hcl
locals {
  v0_ids = {
    "vm-a" = { instance = "<instance_id>", volume = "<volume_id>" }
  }
}

import {
  for_each = local.v0_ids
  to       = gcore_cloud_instance.vm[each.key]
  id       = "<project>/${each.value.instance}"
}
```

## 3. Remove v0 Entries From State (state write)

Back up the state first and confirm the copy can be restored. With local state, `state rm` also leaves
`terraform.tfstate.<unix-seconds>.backup` files, one per second of activity. These are full copies of the v0 state:
store or delete them like state.
Then:

`state rm` needs no provider, so it also works before `init`. `init` is there for the plan in step 4.

```sh
terraform init            # after removing only the gcore lock entry; skip it for a local build (dev_overrides)
cut -f1 v0-identities.tsv | while IFS= read -r a; do terraform state rm "$a"; done
```

The list comes from step 1, after review. It includes addresses inside modules, such as
`module.cluster.gcore_network.k8s`, and leaves data sources out. Quote each address. `for_each` addresses such as
`gcore_lbmember.m["10.0.0.5"]` are dropped by `xargs` and by unquoted shell expansion, and the next plan fails with
"no schema available for gcore_lbmember…". Run `terraform state list` again and confirm that no managed `gcore_*`
address is left, at the root or in a module. Do not remove data sources. A refresh replaces them.

Run every terraform command in the root with the same CLI configuration and environment, including
`show -json`. A command without the provider override or `TF_CLI_CONFIG_FILE` fails to load the provider.

## 4. Plan And Review

```sh
terraform plan -out=migrate.plan
```

Accept only imports, plus diffs you can explain from the mapping. An explainable diff is one of these:
- a default that the mapping documents;
- a `null -> value` fill on a field that import doesn't read back, where the target release's `Update` has no API
  path for that field. Check the provider source for the exact release, and use an API read to confirm the value
  is already true. For example, a per-interface security group the port already has.

**A `value -> null` diff is an API write, not a state-only change.** In the verified release the update encoder sends an
explicit JSON `null` for any attribute that has a state value but is null in the plan. Import reads Optional-only
fields from the API, so leaving them unset plans `-> null`. Set them in configuration to the live values instead.
Examples are in [the mapping](v2-mapping.md) under the load balancer section. Prefer removing a diff to
explaining it.

Reject any create, destroy, replace, IP or port change, interface or pool reordering, interface count change,
rename, tag change, or a security group the object doesn't already have. Fix the configuration and plan again.
Review the saved plan with `terraform show -json`, not only the text output. Plans can contain secrets, so
store them like state. The JSON holds input variables in clear under `.variables`, including a provider token
passed as a variable, and the binary plan holds them too. Drop them with `jq 'del(.variables)'` before you keep
the JSON, and delete the binary plan after the apply.

Work out the expected number of imports before the plan. It is not always the number of v0 addresses: each
`gcore_waap_policy` becomes one import per policy, and each `gcore_waap_domain` with a `settings` block becomes two.

Don't run `-refresh-only` between the import plan and the adopting apply. It closes the volume
create-only adoption window (see the mapping).

## 5. Apply The Reviewed Plan (state write, API calls)

```sh
terraform apply migrate.plan
terraform plan -detailed-exitcode   # must exit 0
```

On a rehearsal, set `TF_LOG_PROVIDER=DEBUG TF_LOG_PATH=…` on the `terraform plan -out=migrate.plan` run and on the
apply, and check that they sent only GET requests. Import reads happen during the plan, and the apply of a saved
plan that only imports can send no request at all. Count request lines only:

```sh
grep -oE '(GET|POST|PUT|PATCH|DELETE) /[^ ]* HTTP/' tf.log | cut -d' ' -f1 | sort | uniq -c
```

For CDN and WAAP types, expect two GETs per import: the import, then a refresh. Cloud imports read more. An
instance import, for example, also reads its interfaces and its SSH key, so instances that share a key repeat the
same URL. A request is an SDK retry only when it carries an `x-stainless-retry-count` header above 0.
A search for bare method names also matches `allow:` response headers and option values.
The log does not show the requests of list data sources, such as `gcore_waap_domain_policies`. They only read.
The log contains the `Authorization` header, so redact or delete it.

Delete `migration.tf` and plan again. It must still exit 0. Keep the per-type `lifecycle` workarounds, such as
router `ignore_changes = [interfaces]` and pool `ignore_changes = [members]`. They are permanent.

For roots that only read Gcore data sources: swap the type, plan (no changes), then run
`terraform plan -refresh-only -out=refresh.plan` and apply it so state holds the v2 entry.
The refresh-only plan can show drift that other providers record in state, for example `labels = {}` on a
Kubernetes namespace. Explain it before applying. A refresh-only apply changes no remote object.

**Across roots,** migrate producers before consumers. `state rm` keeps root outputs in state, so a
`terraform_remote_state` consumer keeps working between the steps. Re-plan the consumer after the producer
applies instead of applying a plan made earlier.

## 6. Verify Identity

Compare the step 1 baseline with the API. Node and instance IDs, `created_at`, port IDs and IPs must be unchanged,
floating IPs still attached, rule IDs unchanged, and router interfaces still on the subnet.
A clean plan is necessary, but it does not prove this on its own.

For CDN and WAAP objects, save the API's JSON for each object before step 3 and compare it after step 5.
IDs, `cname`, origin group sources, rule order and every option must be the same. Fields that the API updates by
itself, such as `updated`, can differ. The endpoints are `/cdn/origin_groups/<id>`, `/cdn/resources/<id>`,
`/cdn/resources/<resource_id>/rules/<id>`, `/waap/v1/domains/<id>`, `/waap/v1/domains/<id>/rule-sets` for the
policy modes, `/waap/v1/domains/<id>/settings`, `/waap/v1/domains/<id>/advanced-rules/<id>` and
`/waap/v1/domains/<id>/custom-rules/<id>`.

## Recovery

- **Before step 5 applies:** restore the backed-up state, restore the v0 configuration and lockfile, run
  `terraform init`, and confirm the v0 plan is clean.
- **After step 5:** v2 state is authoritative. Do not restore the v0 snapshot unless you have confirmed
  that no API changes happened.
- **A failed apply or a dropped connection** can leave an object created but not recorded. List the objects by
  name through the API before any retry, and import what exists rather than re-creating it.
- **The v0 provider ignores the first interrupt while polling a task.** A second one exits. Resources already
  created remain in state.
- **Rehearsal teardown.** After a delete, the list endpoints for networks and volumes can keep returning the
  object for minutes, even as `in-use`. Before treating it as a leak, check `GET` or `DELETE` by ID.
  A 404 means it's gone.
