# Customer Intake

## Starting Version

Read supplied lockfiles and constraints first. If the installed version remains unknown, ask the user to run
`terraform version` in the existing initialized directory used by their last successful run, for each root.
Request only Terraform and provider version lines. These are local checks, not instructions to initialize or upgrade.
If output does not establish the selection, ask for the provider/version summary from a successful CI run.
Do not guess from the minimum constraint, file dates, or resource names.

Confirm the exact target v2 release separately. A moving branch is not a reproducible migration target.

## State Authority

Ask where Terraform actually runs and how that run selects its backend and workspace.
Do not assume a local backend because the source has no backend block: runtime configuration may differ.
If the user confirms the initialized directory, `terraform workspace show` can help identify the selected workspace.
Workspace names and backend locations may be private; a reviewed description is enough.

Multiple files or backups are not a reason to select the newest timestamp.
Ask the user to establish which state their last successful run used, whether concurrent writers exist,
and whether a secure backup and restore process is available. If unclear, block import, state mutation, and apply.
Do not ask for `terraform state pull` output or inspect raw state automatically.

## Operational Constraints

Ask whether the environment is disposable, which services/data must survive, and whether downtime is allowed.
Do not equate staging with disposable. Persistent volumes, external DNS, IP attachments, and downstream roots
can make apparently small configurations operationally important.

After basic discovery, ask only about dependencies relevant to the proposed change.
Examples include out-of-band IP attachment, unmanaged security rules, externally supplied certificates,
or output values consumed by another root. Avoid a generic full infrastructure questionnaire.

## Information Unavailable

Continue with configuration-only analysis when access or answers are unavailable.
Describe blockers precisely: unknown state authority blocks handover, not a resource inventory.
Keep proposed mappings conditional until verified for the target release.
Do not contact internal owners or use privileged company tools to fill gaps for an external customer.
