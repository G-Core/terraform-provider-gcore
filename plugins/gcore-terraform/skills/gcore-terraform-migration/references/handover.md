# Migration Handover Gates

This is a review checklist, not a universal state command sequence.
Choose a procedure supported by the exact Terraform/provider versions and test it on disposable resources first.

## Before Adoption

- Confirm the authoritative state, workspace, current/target versions, ownership, and service constraints.
- Verify every resource mapping and import identifier against the target's public contract.
- Securely back up state, configuration, lockfiles, and persistent service data where needed.
- Freeze other Terraform writers and schedule any required maintenance.
- Establish a clean v0 plan, or document and resolve pre-existing drift before attributing changes to migration.

Use separate working directories for v0 and v2 when rehearsing versions of the same provider.
Do not assume `state mv`, a `moved` block, `replace-provider`, or a version bump converts incompatible state.
Import into a separate rehearsal state only with approval. It creates another ownership record for the same objects.
Keep both execution paths frozen until a single authoritative state is designated before any apply.

## Plan Review

Reject unexpected creation, deletion, replacement, IP detachment, security changes, and output-contract changes.
Explain every remaining change. A no-change plan is necessary evidence, not a guarantee of service health.
Check downstream roots with unchanged unrelated providers and verify workload, network, authentication,
persistence, and access behavior. Avoid printing credentials or raw plans in reports.

Apply only the reviewed saved plan through the approved execution path, with protected plan storage.
Plans can contain secrets. If state or configuration changes after review, generate and review a new plan.
Use supported state-only or import-only procedures where applicable; avoid unnecessary infrastructure changes.

## Recovery And Completion

Rehearse recovery both before infrastructure changes and after a small reversible disposable-resource update.
Restoring state does not undo API changes. Do not resume v0 with a stale snapshot after v2 changes infrastructure.
Reconcile real objects with the chosen configuration/state before allowing another writer.

Record resource identity, repeatable plans, service checks, deviations, and recovery results without sensitive payloads.
Stop at the first failed gate. Report the result as partial rather than claiming a completed migration.
