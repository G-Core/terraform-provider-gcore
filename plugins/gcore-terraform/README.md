# Gcore Terraform agent skills

Skills for users of the Gcore Terraform provider. Install them in the repository that holds your Terraform
configuration, not in this one.

| Skill | Use it to |
| --- | --- |
| `gcore-terraform-migration` | Move a project from provider v0 (`0.x`) to v2 by adopting the existing objects, with no infrastructure change |

Each skill matches the provider release it ships with.
The migration skill names that release at the top of `references/v2-mapping.md`.
Install the skills from the same tag as the provider version you migrate to.

<!-- x-release-please-start-version -->

## Install in Claude Code

Add this repository as a plugin marketplace at the tag of your target provider release, then install the
plugin:

```text
/plugin marketplace add G-Core/terraform-provider-gcore#v2.0.0-rc.4
/plugin install gcore-terraform@gcore-terraform
```

The `#v2` branch has the skills' unreleased changes. The default branch holds provider v0 and has no plugin.

From a shell, `--sparse` checks out only the plugin files instead of the whole provider repository:

```sh
claude plugin marketplace add G-Core/terraform-provider-gcore#v2.0.0-rc.4 --sparse .claude-plugin plugins
claude plugin install gcore-terraform@gcore-terraform
```

## Install in other agents

The skills use the standard `SKILL.md` format. Copy the skill folder from the release tag into your project's skills
folder, for example `.agents/skills/` or `.claude/skills/`:

```sh
git clone --depth 1 --branch v2.0.0-rc.4 https://github.com/G-Core/terraform-provider-gcore.git /tmp/gcore-tf
mkdir -p .agents/skills
cp -R /tmp/gcore-tf/plugins/gcore-terraform/skills/gcore-terraform-migration .agents/skills/
```

<!-- x-release-please-end -->

## Use the migration skill

Open your agent at the root of the Terraform project and describe the migration, for example:

```text
Migrate this project from the Gcore provider v0 to v2.0.0
```

The skill starts on its own for requests like this. In Claude Code you can also start it with
`/gcore-terraform:gcore-terraform-migration`.

It inspects your configuration, asks for the facts it cannot read, and guides a reviewed migration step by step.
It does not read state, credentials or plan files unless you ask it to.
It treats every state change and every apply as a separate step that needs your approval.
