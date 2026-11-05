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
     ((.values.security_group_rules // []) | map(.id) | join(","))]
  | @tsv' > v0-identities.tsv
```

To match security-group rules to their v2 resources, the user reads the rule fields locally with
`terraform state show`. Rule descriptions are free text, so they stay out of the shared output.

Add the project and region from configuration to build the v2 IDs in [the mapping](v2-mapping.md).

State is not evidence for two facts, so read them from the API (GET only):

- **Floating IP attachment.** v0 does not record attachments made outside Terraform, so its state can show
  `port_id = ""` for an attached IP. Check `GET /cloud/v1/floatingips/<p>/<r>/<id>` for `port_id`.
- **Pool order.** v0 state keeps configuration order, but the v2 import returns API order. Take the order from
  `GET /cloud/v2/k8s/clusters/<p>/<r>/<name>`, under `pools[].name`.
- **Instance interface order.** v0 state doesn't record the attach order. Take it from
  `GET /cloud/v1/instances/<p>/<r>/<id>/interfaces` for every VM with more than one interface, along with its
  `port_id`s and IPs.
- **Cluster keypair.** Take `keypair` from `GET /cloud/v2/k8s/clusters/<p>/<r>/<name>`. It is often an SSH key
  UUID, not a name, and the v2 attribute forces replacement.

Record a no-recreate baseline too: node and instance IDs with `created_at`, port IDs and IPs per instance,
floating IP to port attachments, security-group rule IDs, and router interface subnets.

## 2. Rewrite Configuration

Work on a branch. Keep the v0 configuration and lockfile recoverable.

- Change the constraint to the exact target, for example `version = "2.0.0"`, and commit the new lockfile.
- Rename types and convert blocks to attributes as the mapping describes. Update every reference, including
  `depends_on`, outputs, and data sources in other roots.
- Apply the per-type workarounds: router `ignore_changes = [interfaces]`, pool order, standalone cluster rules,
  and floating IP attachment handling.
- Leave unrelated providers at their recorded versions. `terraform init -upgrade` would upgrade them too.
  Instead, delete only the `g-core/gcore` block from `.terraform.lock.hcl` and run plain `terraform init`.
- Keep the credential variable and pass it to `api_key`: a v0 permanent API token is accepted as a v2 API key.

Add a temporary `migration.tf` with one `import` block per object:

```hcl
import {
  to = gcore_cloud_network.k8s
  id = "<project>/<region>/<network_id>"
}
```

For a `for_each` resource, generate a map from the step 1 output and use one block per type
(needs Terraform 1.7). This scales to hundreds of objects unchanged:

```hcl
locals {
  v0_ids = {
    "vm-a" = { instance = "<instance_id>", volume = "<volume_id>" }
  }
}

import {
  for_each = local.v0_ids
  to       = gcore_cloud_instance.vm[each.key]
  id       = "<project>/<region>/${each.value.instance}"
}
```

## 3. Remove v0 Entries From State (state write)

Back up the state first and confirm the copy can be restored. Then:

```sh
terraform init            # after removing only the gcore lock entry; installs the pinned v2 release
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
- a documented default, such as the router `type`;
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
store them like state.

Don't run `-refresh-only` between the import plan and the adopting apply. It closes the instance
create-only adoption window (see the mapping).

## 5. Apply The Reviewed Plan (state write, API calls)

```sh
terraform apply migrate.plan
terraform plan -detailed-exitcode   # must exit 0
```

On a rehearsal, run the apply with `TF_LOG_PROVIDER=DEBUG TF_LOG_PATH=…` and check that it sent only GET requests.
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
