# Gcore Terraform agent skills

Skills for users of the Gcore Terraform provider. Install them in the repository that holds your Terraform
configuration, not in this one.

| Skill | Use it to |
| --- | --- |
| `gcore-terraform-migration` | Move a project from provider v0 (`0.x`) to v2 by adopting the existing objects, with no infrastructure change |

Each skill matches the provider release it ships with.
The migration skill names the release it was checked against at the top of `references/v2-mapping.md`.
Use the skill from the same tag as the provider version you migrate to.

## Install in Claude Code

Add this repository's `v2` branch as a plugin marketplace, then install the plugin. The default branch holds
provider v0 and has no plugin, so keep the `#v2` suffix:

```text
/plugin marketplace add G-Core/terraform-provider-gcore#v2
/plugin install gcore-terraform@gcore-terraform
```

To pin the skills to one provider release, add the marketplace at that tag instead, for example
`G-Core/terraform-provider-gcore#v2.0.0`.

From a shell, `--sparse` checks out only the plugin files instead of the whole provider repository:

```sh
claude plugin marketplace add G-Core/terraform-provider-gcore#v2 --sparse .claude-plugin plugins
claude plugin install gcore-terraform@gcore-terraform
```

## Install in other agents

The skills use the standard `SKILL.md` format. Copy the skill folder from the release tag into your project's skills
folder, for example `.agents/skills/` or `.claude/skills/`:

```sh
git clone --depth 1 --branch v2.0.0 https://github.com/G-Core/terraform-provider-gcore.git /tmp/gcore-tf
mkdir -p .agents/skills
cp -R /tmp/gcore-tf/plugins/gcore-terraform/skills/gcore-terraform-migration .agents/skills/
```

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
