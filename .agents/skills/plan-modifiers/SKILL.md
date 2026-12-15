---
name: plan-modifiers
description: Conventions for creating and organizing custom Terraform plan modifiers in this provider. Use when creating, modifying, or reviewing plan modifiers, or when deciding where to place a new plan modifier (shared vs resource-specific).
---

# Plan Modifiers

## Placement

- **Shared** (`internal/planmodifiers/{type}_{behavior}.go`): Generic, reusable modifiers with no resource-specific references.
- **Resource-specific** (`internal/services/{resource}/plan_modifiers.go`): Modifiers referencing specific attribute names, model types, or business logic.
- **Exception**: `NormalizeDynamicPlanModifier` in `internal/customfield/dynamic.go` (coupled to custom type).

## Naming

- File: `{type}_{behavior}.go` where `{type}` is `string`, `int64`, `bool`, `list`, `set`, `map`, `object`, or `dynamic`
- Constructor: PascalCase (e.g., `UseNullForRemoval()`)
- Struct: camelCase + Modifier suffix (e.g., `useNullForRemovalModifier`)

## Documentation

Every constructor must have a doc comment explaining what it does and when to use it.

## Testing

Unit tests required for shared modifiers in `internal/planmodifiers/{type}_{behavior}_test.go`.

Cover at minimum:
- Null config value
- Unknown config/plan value
- Explicit config value
- With and without prior state
- Null state (resource creation)

## Shared Modifier Inventory

| Modifier | Type | Description |
|----------|------|-------------|
| `UseNullForRemoval()` | String | Uses null when config removed; state when unknown with prior state; unknown when unknown without prior state (Create) |
| `ObjectUseNullForRemoval()` | Object | Plans null for omitted or null config; leaves configured objects and unknown values alone |
| `RequiresReplaceIfConfiguredPreservingState()` | Int64 | Requires replace only when user explicitly sets a different value; preserves state when config is null |
| `UseEmptyListWhenConfigNull()` | List | Sets empty list when config null (for clearing lists) |
| `UseEmptyStateWhenConfigNull()` | String | For an optional string the API stores as `""` when sent empty. Keeps `""` from state when config leaves the attribute out; plans null when state holds a real value, so removal still clears it. Skips when the parent object is not in config. Needs `Optional` + `Computed` |
| `UseStateForUnknownIncludingNullString()` | String | Preserves state (including null) when plan unknown |
| `UseStateForUnknownIncludingNullObject()` | Object | Preserves state (including null) when plan unknown |
| `{Bool,Int64,String,Set,Object}UseStateForUnknownInclNull()` | Various | Generic variants preserving state (including null) when plan unknown and config known (in `use_state_for_unknown_incl_null.go`) |
| `ObjectPreserveNullState()` | Object | Preserves null state when plan unknown; does not compute when neither config nor state specifies the object |
| `StringRequiresReplaceIfConfiguredPreservingState()` | String | Import-safe replacement: requires replace only when both config and state have known values that differ. Skips replacement when state is null (e.g., after importing a resource with a create-only field that the API doesn't return in GET responses). Also skips it when the config value is **removed or unknown** — only use it where the Update API can honour those cases in place |
| `RequiresReplaceIfPriorValueKnown()` | String | Import-safe replacement: skips replacement only when the **prior state** is null/unknown (create or post-import for a `no_refresh` field); replaces on any other change, including removal from config and an unknown planned value. **Safe only for `Required` attributes** — see the note below (`string_requires_replace_if_prior_value_known.go`) |
| `SetSuppressServerAdditions()` | Set | Suppresses drift when the API enriches a user-provided set with server-managed elements. If every config element exists in state and state has more, uses state value. It also hides the removal of an element from config, so prefer the variant below |
| `SetSuppressServerAdditionsIgnoreCase(serverAdded...)` | Set | For a set of strings where the API changes the case, trims the space around the elements and may add the elements named in `serverAdded`, such as HTTP header names. Keeps state when config and state match without regard to case and surrounding space, apart from those elements. Removing an element from config still plans an update. Chain `.UnlessSiblingChanges(name)` when the API adds the elements only for some values of a sibling string attribute, so a change of that attribute plans the config value |
| `UseStateUnlessCountChanges(countAttr)` | List | Preserves list state unless resource replaced or specified count attr changes |
| `RequiresReplaceOnConfigChange()` | Object | Requires replace only when user-specified config fields change (ignores computed) |
| `ListRequiresReplaceIfNotNull()` | List | Import-safe replacement: requires replace when the value changes, but skips it when prior state is null (post-import for a `no_refresh` field) |
| `{String,Bool,Int64,Map,Object}RequiresReplaceUnlessAdopting(key)` | Various | Import-safe replacement for create-only fields, keyed on an **explicit private-state marker** rather than on prior state being null. Skips replacement only for a null prior value during the one-time adoption that follows `terraform import`, whether the planned value is known or unknown; every other transition keeps built-in semantics, including removal and an unknown planned value over a known prior value. The owning resource sets `key` in `ImportState` and clears it in `Update`. All five typed variants are thin wrappers over one shared decision, so their behaviour cannot drift apart (`requires_replace_unless_adopting.go`) |

### Import-safe replacement: prefer the marker

A create-only attribute the API cannot return (`no_refresh`) is null in state after
`terraform import`, so an unconditional `RequiresReplace()` plans a destroy+recreate of live
infrastructure. The tempting fix is to skip replacement whenever prior state is null — but
**prior state is equally null for a resource created with the attribute omitted**. Adopting
silently there records a value the infrastructure does not have, turning a loud, destructive
behaviour into a silent, wrong one.

`{String,Bool,Int64,Map,Object}RequiresReplaceUnlessAdopting()` avoids that by keying on a
marker written at import time.
`RequiresReplaceIfPriorValueKnown()` and `ListRequiresReplaceIfNotNull()` implement the older
null-prior-state heuristic and carry that caveat; prefer the marker for new work.

### Using the null-prior-state heuristic safely

`RequiresReplaceIfPriorValueKnown()` fixes the post-import destroy+recreate by skipping
replacement when the prior state is null.

That heuristic needs the attribute to be **`Required`**: a required attribute cannot be omitted at
create, Create persists it, and refresh skips `no_refresh` fields. For an **`Optional`** create-only
attribute, null prior state also means "created without it", and adopting there would silently
record a value the infrastructure does not have. Do not use this modifier for optional attributes.

`Required` narrows the causes of a null prior state but does not reduce them to one. State is also
null for a resource whose value was **never persisted in the first place** — most importantly after
migrating an attribute away from `WriteOnly`, since write-only values are never stored. On the first
plan after such a migration the modifier adopts whatever the config now says instead of forcing
replacement, so a user who renames the attribute *and* changes its value in the same step gets a
silent adoption. Adoption is the right outcome for the ordinary migration (same value, new name);
call the edge out in the changelog, and reach for the private-state marker instead if silently
accepting a changed value would be unsafe for that resource.

Two companion changes are usually required, and are easy to miss:

- **The resource needs a real `Update`.** The framework pre-populates `UpdateResponse.State` with the
  *prior* state, so a no-op `Update` stub returns null for the adopted attribute and every
  post-import apply fails with "Provider produced inconsistent result after apply". The adopting
  `Update` should seed from the plan and refresh computed attributes from a GET — the planner marks
  computed nulls as *unknown*, and state cannot hold unknowns.
- **Check the update request body.** If `Update` hand-builds its body from a plan/state diff, the
  create-only attribute lands in it on the adopting apply (prior state null ≠ plan value). Verify the
  API tolerates it; strip it from the body if not.

Test it with `ImportStateKind: resource.ImportBlockWithID` — plain `ImportState` + `ImportStateVerify`
never plans after importing, so it cannot see a forced replacement.

## Computed fields inside an optional object

Use `UseNonNullStateForUnknown()` for a computed attribute inside an optional object that users can
remove and add back. When the object is null in state, `UseStateForUnknown()` copies that null into
the plan instead of leaving the value unknown. The apply then fills the value from the API, and
Terraform fails with "Provider produced inconsistent result after apply". Example: router
`external_gateway_info.network_id`.

## Resource-Specific Modifier Inventory

| Modifier | Type | Location |
|----------|------|----------|
| `UnknownOnPortChange` | String | `cloud_floating_ip/plan_modifiers.go` |
| `ComputedIfPortSet` | String | `cloud_floating_ip/plan_modifiers.go` |
| `authenticationRemovalPlanModifier` | Object | `cloud_k8s_cluster/plan_modifiers.go` |
| `poolsNormalizeOrderPlanModifier` | List | `cloud_k8s_cluster/plan_modifiers.go` |
| `NormalizeDynamicPlanModifier` | Dynamic | `internal/customfield/dynamic.go` (exception) |
