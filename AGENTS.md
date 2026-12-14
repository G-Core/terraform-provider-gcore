# AGENTS.md

Guidelines for AI agents working with this Stainless-generated Terraform provider.

## Project Overview

This is a **Stainless-generated** Terraform provider for Gcore cloud services. The code is
automatically generated from an OpenAPI specification via Stainless codegen.

**Important**: Custom changes should be kept to a minimum. Prefer modifying the OpenAPI spec
(`api-schemas`) or the codegen config (`stlc-config`) to have changes generated rather than
maintaining custom code. Durable custom code is tracked as a sealed base→integrated diff in
`stlc-config` (`stainless/custom-code/terraform`) and re-applied on every regeneration;
ad-hoc edits merged here are absorbed into that seal by CI. Keep custom code isolated in
separate files so the seal stays reviewable.

## Build Commands

```bash
./scripts/bootstrap          # install dependencies (Go modules, Homebrew on macOS)
./scripts/build              # build provider binary -> terraform-provider-gcore
./scripts/format             # format code with gofmt + generate terraform docs
./scripts/lint               # run go build to check for compilation errors
./scripts/generate-docs      # generate terraform provider documentation
```

## Testing

### Quick Reference

```bash
./scripts/test       # run unit tests (fast, safe, no API calls)
./scripts/acctest    # run acceptance tests (slow, creates real resources)
./scripts/sweep      # clean up leaked test resources
```

### Unit Tests (Schema Parity)

**Fast, safe, no API calls** - These are Stainless-generated tests that validate schema-model consistency:

```bash
# run all unit and schema tests
./scripts/test

# run a single test file
go test ./internal/services/cloud_load_balancer/... -v

# run a specific test by name
go test ./internal/services/cloud_load_balancer/... -run TestCloudLoadBalancerModelSchemaParity -v
```

### Acceptance Tests

**Slow, creates real infrastructure, requires credentials** - These test against actual Gcore APIs:

```bash
# run all acceptance tests (creates real cloud resources, may incur costs)
./scripts/acctest

# run acceptance tests for specific service
./scripts/acctest ./internal/services/cloud_load_balancer/...

# run specific acceptance test
./scripts/acctest -run TestAccCloudLoadBalancer_basic

# pass any go test flags
./scripts/acctest -v -parallel 8 -timeout 60m
```

**Direct usage (without script):**
```bash
# same as ./scripts/acctest but with explicit TF_ACC=1
TF_ACC=1 go test -parallel=4 -timeout=120m ./internal/services/cloud_load_balancer/... -v
```

**AI Agent Support:**
For generating, running, and debugging acceptance tests, use the `acctest` skill. This skill provides patterns for planning test strategies, generating complete test files, creating sweeper implementations, and diagnosing test failures.

### Test File Naming Convention

Following HashiCorp's official pattern from terraform-provider-aws, terraform-provider-google, and terraform-provider-azurerm:

| File Pattern | Type | Purpose | Who Writes |
|--------------|------|---------|------------|
| `*_schema_test.go` | Unit | Schema parity validation | Stainless (auto-generated, DO NOT modify) |
| `resource_test.go` | Acceptance | Resource CRUD tests | Custom (developer-written) |
| `data_source_test.go` | Acceptance | Data source tests | Custom (developer-written) |

**Key differences:**
- Unit tests run by default with `go test`
- Acceptance tests only run when `TF_ACC=1` is set
- Acceptance test functions start with `TestAcc` (e.g., `TestAccCloudVolume_basic`)
- Unit test functions do NOT start with `TestAcc`

### Shared Test Infrastructure

**Location:** `internal/acctest/`

Contains shared utilities used across all acceptance tests (following the AWS provider pattern):

**Files:**
- `provider.go` - Provider factories and PreCheck functions
- `helpers.go` - Test utility functions (RandomName, ProjectID, RegionID)

**Usage in acceptance tests:**
```go
import "github.com/G-Core/terraform-provider-gcore/internal/acctest"

resource.ParallelTest(t, resource.TestCase{
    PreCheck:                 func() { acctest.PreCheck(t) },
    ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
    // ...
})

// Use helper functions
rName := acctest.RandomName()
projectID := acctest.ProjectID()
regionID := acctest.RegionID()
```

### Sweepers (Resource Cleanup)

**Test sweepers automatically clean up leaked test resources** that weren't properly destroyed during acceptance tests.

**Location:** 
- `internal/sweep/sweep_test.go` - TestMain (enables sweeper CLI)
- `internal/sweep/sweep.go` - Shared utilities & validation
- `internal/sweep/framework.go` - Name filtering helpers
- `internal/services/*/sweep.go` - Per-resource sweeper implementations

**What sweepers delete:**
- ✅ Resources with `tf-test-*` or `tf_test_*` name prefixes
- ❌ **NOT** production resources or resources without test prefixes

**Run sweepers:**
```bash
# Clean up all test resources (WARNING: destroys infrastructure!)
go test ./internal/sweep -v -sweep=all -timeout 30m

# Clean up specific resource type only
go test ./internal/sweep -v -sweep=all -sweep-run=gcore_cloud_inference_deployment

# Allow failures (continue even if some deletions fail)
go test ./internal/sweep -v -sweep=all -sweep-allow-failures
```

**Important:**
- ⚠️ **Always use separate test accounts** - never run sweepers in production!
- ✅ **All test resources MUST use `acctest.RandomName()`** for sweepability
- 🤖 **Run sweepers periodically** (e.g., nightly in CI/CD) to prevent cost accumulation
- 📝 **Implement sweepers for any resource that creates infrastructure**

See the `acctest` skill for detailed sweeper implementation guide.

## Code Style Guidelines

### Generated Code Header

All generated files include this header - do not remove it:
```go
// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.
```

### Import Organization

Group imports in three blocks separated by blank lines:
1. Standard library packages
2. External packages (third-party)
3. Internal packages (this module)

```go
import (
    "context"
    "fmt"
    "net/http"

    "github.com/G-Core/gcore-go"
    "github.com/hashicorp/terraform-plugin-framework/resource"

    "github.com/G-Core/terraform-provider-gcore/internal/apijson"
    "github.com/G-Core/terraform-provider-gcore/internal/logging"
)
```

### Naming Conventions

- **Packages**: snake_case matching resource names (e.g., `cloud_load_balancer`)
- **Types**: PascalCase (e.g., `CloudLoadBalancerModel`, `CloudLoadBalancerResource`)
- **Terraform resource names**: `gcore_<service_name>` (e.g., `gcore_cloud_load_balancer`)
- **Files per service**:
  - `resource.go` - CRUD operations
  - `data_source.go` - data source read operations
  - `schema.go` - Terraform schema definitions
  - `model.go` - data models and JSON transformations
  - `*_schema_test.go` - schema parity tests (Stainless-generated)
  - `resource_test.go` - acceptance tests (custom code)
  - `data_source_test.go` - data source acceptance tests (custom code)

### Struct Tags

Models use multiple struct tags for Terraform and JSON binding:
```go
type CloudLoadBalancerModel struct {
    ID        types.String `tfsdk:"id" json:"id,computed"`
    ProjectID types.Int64  `tfsdk:"project_id" path:"project_id,optional"`
    Name      types.String `tfsdk:"name" json:"name,optional"`
    CreatedAt timetypes.RFC3339 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
}
```

Tag modifiers: `required`, `optional`, `computed`, `computed_optional`, `no_refresh`

### Error Handling

Use Terraform diagnostics for error reporting:
```go
if err != nil {
    resp.Diagnostics.AddError("failed to make http request", err.Error())
    return
}

// for warnings
resp.Diagnostics.AddWarning("Resource not found", "removing from state")
```

### Resource Interface Compliance

Declare interface compliance explicitly:
```go
var _ resource.ResourceWithConfigure = (*CloudLoadBalancerResource)(nil)
var _ resource.ResourceWithModifyPlan = (*CloudLoadBalancerResource)(nil)
var _ resource.ResourceWithImportState = (*CloudLoadBalancerResource)(nil)
```

### Testing Patterns

Tests use `t.Parallel()` and validate schema-model parity:
```go
func TestCloudLoadBalancerModelSchemaParity(t *testing.T) {
    t.Parallel()
    model := (*cloud_load_balancer.CloudLoadBalancerModel)(nil)
    schema := cloud_load_balancer.ResourceSchema(context.TODO())
    errs := test_helpers.ValidateResourceModelSchemaIntegrity(model, schema)
    errs.Report(t)
}
```

## Architecture

```
internal/
├── provider.go              # main provider, resource/datasource registration
├── services/                # service implementations
│   └── cloud_*/             # one directory per terraform resource
│       ├── resource.go
│       ├── data_source.go
│       ├── schema.go
│       ├── model.go
│       ├── sweep.go          # sweeper implementation (custom code)
│       ├── *_schema_test.go  # schema parity tests (Stainless-generated)
│       ├── resource_test.go  # acceptance tests (custom code)
│       └── data_source_test.go  # data source acceptance tests (custom code)
├── acctest/                 # shared acceptance test infrastructure
│   ├── provider.go          # provider factories and PreCheck
│   └── helpers.go           # test utility functions
├── sweep/                   # sweeper infrastructure
│   ├── sweep_test.go        # TestMain for sweeper CLI
│   ├── sweep.go             # shared utilities & validation
│   └── framework.go         # name filtering helpers
├── apijson/                 # JSON encoding/decoding utilities
├── apiform/                 # form encoding utilities
├── customfield/             # custom Terraform field types
├── customvalidator/         # custom Terraform validators
├── importpath/              # import ID parsing
├── logging/                 # logging middleware
└── test_helpers/            # test utilities
```

## Environment Variables

```bash
GCORE_API_KEY              # required - API authentication key
GCORE_CLOUD_PROJECT_ID     # acceptance tests and sweepers only - project to test in
GCORE_CLOUD_REGION_ID      # acceptance tests and sweepers only - region to test in
GCORE_BASE_URL             # optional - override API base URL
```

## Git Policy

**Do NOT commit changes to git.** The user will handle all git operations themselves including:
- Staging files (`git add`)
- Creating commits (`git commit`)
- Pushing to remote (`git push`)
- Creating branches (`git checkout -b`)

Agents should only make code changes and leave version control to the user.

When git operations are explicitly requested, follow these rules:

- **Always branch from fresh `origin/main`, never local `main`.** Regeneration CI rewrites
  this repo's `main` history (non-fast-forward), so a branch cut from a stale local `main`
  drags in old generated commits and bloats the PR. Use
  `git fetch origin && git checkout -B <branch> origin/main`, and re-check open PRs after a
  regeneration (`gh pr view <n> --json changedFiles`).
- **No internal ticket keys or PR numbers in commit messages or PR titles.** Commits on this
  trunk are promoted verbatim to the public production repository, and squash merge is
  configured as `COMMIT_OR_PR_TITLE`, so the PR title can land in that history too. PR
  *descriptions* are not promoted — put the ticket link there, opening with a `Fixes <ticket>`
  line, and link any follow-up tickets you file. Branch names may carry the ticket key as
  well. Do not write internal ticket URLs into files tracked in this repo.
- **Regenerate docs before requesting review.** Run `./scripts/generate-docs` on the branch,
  commit any resulting `docs/` changes (stage exact paths), then run it again and confirm the
  tree is clean. The CI doc-sealing step misbehaves when it has to create the doc commit
  itself; a branch that already carries final docs passes cleanly.

## Working with Stainless-Generated Code

### Do

- Run `./scripts/format` after any changes
- Write acceptance tests for new resources
- Use `internal/custom/` directory for truly custom code
- Report OpenAPI spec issues to have them fixed at the source
- Keep custom code isolated in separate files when possible

### Do Not

- Modify generated files extensively - changes may be overwritten
- Remove the "File generated from our OpenAPI spec" header
- Change import organization style in generated files
- Rename generated types or packages
- Force push to the integrated branch (`main`)

### Custom Code Guidelines

If custom code is absolutely necessary:
1. Prefer creating new files over modifying generated ones
2. Use conventional commit messages (e.g., `feat(client): add helper method`)
3. Document why custom code was needed vs fixing the OpenAPI spec
4. Merged custom code is resealed into `stlc-config` by CI and re-applied on regeneration

## Agent Skills

This repository holds two kinds of skills. Keep them apart.

- **Maintainer skills** in `.agents/skills/` (`.claude/skills` links to it). They load for anyone working in this
  repository: `acctest`, `plan-modifiers`, `release`, `schema-behaviors`.
- **User skills** in `plugins/gcore-terraform/skills/`. Users install them as a plugin from
  `.claude-plugin/marketplace.json` and run them in their own Terraform repositories. They ship with each release
  and must not mention internal projects, people, tickets or tools.

Evals and fixtures for user skills live in `tests/skills/<skill>/`, outside the plugin.

The `gcore-terraform-migration` mapping names the release it ships with, and release-please writes that version.
The `migration-mapping` workflow (`scripts/check-migration-mapping`) warns on every push to `main` and on pull
requests when a mapped type changed since the mapping was last re-verified. Re-verify the affected rows before
promote and commit the result, so one promote is enough for a release. A commit to the mapping or to
`tests/skills/gcore-terraform-migration/mapped-types.txt` counts as a re-verification. If you add a v2 type to the
mapping, add it to `mapped-types.txt`.

## Plan Modifiers

See the `plan-modifiers` skill (`.agents/skills/plan-modifiers/SKILL.md`) for conventions on creating and organizing custom Terraform plan modifiers.

## Local Development

1. Build: `./scripts/build`
2. Configure `~/.terraformrc`:
   ```hcl
   provider_installation {
     dev_overrides {
       "registry.terraform.io/G-Core/gcore" = "/path/to/this/repo"
     }
     direct {}
   }
   ```
   The override key must match the `source` used in your `.tf` files (`G-Core/gcore`) — with
   a mismatched key terraform silently falls back to the registry provider.
3. Test with your `.tf` files using `terraform apply`
