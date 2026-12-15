# Evals for the `gcore-terraform-migration` skill

These evals test how the user skill in `plugins/gcore-terraform/skills/gcore-terraform-migration/` behaves.
They are for maintainers and are not part of the plugin.

## Contents

- `evals.json`: five prompts with pass criteria.
  They check intake questions, safe handling of unknown versions and state, and the adoption runbook.
- `fixtures/customer-project/`: a synthetic two-root project (cluster and deployment) that every prompt uses.
  Its README lists what it keeps and what it leaves out.
- `mapped-types.txt`: the v2 types in the mapping, used by `scripts/check-migration-mapping`.

## How to run

1. Start a fresh agent for each prompt. Give it the fixture's Terraform files and `inventory.txt`.
   An eval with `continues_eval_id` is the exception: send its prompt as the next turn of that eval's conversation.
2. Run each prompt twice: once with the skill and once without it, under the same tool limits. For a continued eval,
   repeat the whole conversation in each run.
3. Grade each answer against the `expectations` of that eval.

Do not give the agent this README, the expectations, other results or live infrastructure.

## Re-verify the mapping for a new release

The `migration-mapping` workflow runs `scripts/check-migration-mapping` on every push to `main` and on pull
requests. It lists the mapped types whose import, plan or update code changed since the mapping was last
re-verified, and the shared code they use. It warns but never fails on changes. Run it locally with
`./scripts/check-migration-mapping`.

A commit that changes `references/v2-mapping.md` or `mapped-types.txt` records a re-verification, and the check
compares against the last one. Release commits don't count. Change these files only after checking the rows.

When it reports changes, re-verify the rows before promote:

1. For each type in `references/v2-mapping.md`, diff `internal/services/<type>/` between the last verified tag and
   the new one. Diff the shared packages too: `internal/apijson/`, `internal/importpath/`, `internal/planmodifiers/`
   and `internal/importadoption/`.
2. For each changed type, re-read the import, plan modifiers and Update path that the row depends on. For a change
   in a shared package, re-read every mapped type that uses the changed code, even if its own files did not change.
3. If a change affects adoption, run a rehearsal for that type: build a v0 object on disposable infrastructure,
   adopt it under the new release, and check that the apply sends only GET requests.
4. Remove workarounds that the new release no longer needs, and update the rows.
5. Commit the updated rows. If no row changed, add a dated comment to `mapped-types.txt` and commit that.
   Leave the `**Verified against:**` line alone: release-please writes the version on release.
6. Update eval `adoption-runbook-rc3` when its target release changes.

## Limits

These are conversation tests. They do not prove that a migration works.
The real check is a rehearsal: build a v0 stack on disposable infrastructure, adopt it under v2, and check that the
apply sends only GET requests.

Eval `adoption-runbook-rc3` names `2.0.0-rc.3` as the target. Update its prompt and expectations when the mapping
moves to a new release.
