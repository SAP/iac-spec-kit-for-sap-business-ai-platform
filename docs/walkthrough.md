# Usage walkthrough

This walkthrough is a complete end-to-end run: install the CLI, scaffold a project, drive the AI agent through the command workflow, and finish with generated Terraform. It uses the single-application scenario from the [scenario examples](scenarios.md); substitute any other scenario description to build something larger.

!!! note "Prerequisites"
    The `sap-iac` CLI (see [Setup](setup.md)) and an AI agent — Claude Code, Codex, Cursor, GitHub Copilot, or Gemini CLI. Terraform and Git are recommended but optional.

## 1 · Scaffold the project

```sh
sap-iac init hr-leave --agent claude
cd hr-leave
```

This creates the `specs/`, `memory/`, `terraform/`, and `.sap-iac/` (internal state) directories, a `.gitignore`, and the `sap-iac.*` command files for your agent (here, under `.claude/commands/`). It also creates the editable `memory/service-params-catalogue.yaml` and prompts for an optional global-account subdomain, saved to `memory/global-account.md`. Missing Terraform, Git, or MCP servers produce warnings only — the scaffold still succeeds. If anything looks off, see [Troubleshooting](troubleshooting.md).

To start from a remote repository instead, run `sap-iac init` without a name, choose **Create a new project**, then choose remote setup. The repository URL supplies the local directory name; existing remotes are cloned and empty remotes are configured after scaffolding. This optional path requires Git and remote access.

## 2 · Open the project in your agent

```sh
claude
```

Run the commands below as slash commands inside the agent (`/sap-iac.govern`, `/sap-iac.scenario`, and so on), in order.

For Gemini CLI, use `sap-iac init hr-leave --agent gemini` in step 1 and launch `gemini` in this step. The scaffold includes `.gemini/commands/sap-iac.<command>.toml` and `.gemini/skills/sap-iac-<command>/SKILL.md` for all eleven workflows. Run the same `/sap-iac.*` slash commands below; inspect their availability with `/commands list`. Native skills are also available through Gemini's skill discovery (`/skills list`).

## 3 · Run the command workflow

| # | Command | What it does | Writes |
|---|---|---|---|
| ○ | `sap-iac.govern` | Set guardrails — regions, naming, service plans, cost policy *(optional; recommended first)* | `memory/governance.md` |
| 1 | `sap-iac.scenario` | Describe the application (see below) | `specs/scenario.md` |
| 2 | `sap-iac.analyse` | Scan existing source or Terraform to enrich the scenario *(optional)* | `specs/scenario.md` |
| 3 | `sap-iac.accounts` | Map the application to directories and subaccounts | `specs/landscape.md` |
| 4 | `sap-iac.services` | Resolve the BTP services each subaccount needs | `specs/services.md` |
| 5 | `sap-iac.security` | Set up IdP trust, role collections, and assignments | `specs/trust.md` |
| 6 | `sap-iac.connectivity` | Define destinations and certificates *(optional)* | `specs/connectivity.md` |
| 7 | `sap-iac.tasks` | Build a dependency-ordered execution plan | `specs/tasks.md` |
| 8 | `sap-iac.design` | Annotate each task with its target Terraform file | `specs/tasks.md` |
| 9 | `sap-iac.generate` | Write and validate all Terraform HCL | `terraform/` |

For the scenario step, provide a description. Using the single-application example:

!!! example "Single-application scenario"
    "An internal HR leave-request app built with CAP (Node.js) on Cloud Foundry. It stores leave requests in SAP HANA Cloud and authenticates employees via XSUAA. Single environment, one subaccount, region eu10."

When Cloud Foundry is selected, `scenario` also asks for each application's memory allocation. `services` converts the total for each subaccount into the required `APPLICATION_RUNTIME` / `MEMORY` entitlement. If a service matches `memory/service-params-catalogue.yaml`, it also asks for the configured instance parameters.

When `memory/governance.md` is present, `accounts`, `services`, `security`, and `generate` validate against it and **block on applicable violations**. Without it, the workflow continues without governance enforcement.

!!! tip "Lost track of where you are?"
    Run `/sap-iac.next` any time — it inspects the project files and tells you which command to run next.

## 4 · Review and apply

The toolkit generates and validates the configuration; applying it against your BTP account remains under your control.

```sh
cd terraform
terraform init
terraform plan
```

## Try a larger scenario

Repeat from step 1 with a different name and a more complex description from the [scenario examples](scenarios.md) — multiple environments, external integrations, a multi-application directory, or a full enterprise landing zone. The commands stay the same; only what each one produces grows.

## Brownfield: adopt an existing account

Already have subaccounts, entitlements, and services created by hand in the cockpit? Bring them under Terraform without recreating anything:

1. **Describe, then discover.** Run `sap-iac.scenario` with a short description, then run `sap-iac.analyse`, choose the **live SAP BTP platform**, and point it at your authenticated (read-only) BTP CLI / BTP MCP route. It records the existing topology — and a **Terraform import identity** for each resource — into `specs/scenario.md`. Nothing on the platform is changed.
2. **Run the normal flow.** Continue through `accounts → services → security → (connectivity) → tasks → design`, which turn the observed account into reviewed specs. Keep the names, regions, and plans aligned with what `analyse` discovered — `generate` matches a resource to a discovered identity by provider type + natural key, so a renamed subaccount or changed plan won't bind and will be generated as a fresh *create* instead of an import.
3. **Generate with import.** Run `sap-iac.generate`. Because import identities are present, it asks whether to emit `import` blocks. Say yes: each matched resource gets an `import { to = …  id = "…" }` block so `terraform apply` **adopts** it instead of creating a duplicate. Resources it can't confidently match are generated without a block and listed in the report.
4. **Reconcile, then apply.** Run `terraform plan` and resolve the expected diffs before applying — most notably the `btp_subaccount` subdomain, to which generation appends a random-UUID suffix an existing subaccount won't have. Set the base to the existing subdomain (dropping the suffix) for imported subaccounts, re-plan until the plan only *imports* (no creates/replaces for adopted resources), then `apply`. Afterwards you can delete the now-consumed `import` blocks.

!!! note "Read-only on BTP, throughout"
    `analyse` uses only read/list lookups; `import` blocks and `terraform import` only read BTP and write **local** Terraform state. The toolkit never mutates your BTP account — applying is always your step.

## Brownfield: adopt existing Terraform code

Already manage some BTP resources with your **own Terraform**? Add new resources with the kit without duplicating or disturbing what you have:

1. **Describe, then snapshot.** Run `sap-iac.scenario`, then `sap-iac.analyse` and choose **Terraform code**, pointing it at your existing Terraform directory. It writes `specs/terraform-snapshot.md` — a readable overview (resource inventory, providers, modules, variables/outputs, backend, data sources) — and records each resource's import identity: real IDs from a local `.tfstate` (confidence `observed`) or config-derived IDs when there's no state (`inferred`). A remote backend is never accessed. Your directory is only read, never written.
2. **Run the normal flow.** Continue through `accounts → services → security → (connectivity) → tasks → design` to turn your intent into reviewed specs. If a spec entry matches something already in your Terraform, `analyse`'s advisory *Potential conflicts* section flags it.
3. **Generate — conflict-aware and isolated.** Run `sap-iac.generate`. It writes **only** into the spec-kit `terraform/` directory (refusing to touch or overlap your existing one) and classifies each resource: **NEW** (created), **existing on the platform** (import block), or **existing in your Terraform**. For the last, it asks once per resource type:
   - **Reference only** (default, safe) — emits a `data` source so the new config *reads* the existing resource; dependents reference `data.<type>.<label>.<attr>`; nothing is dual-managed.
   - **Take ownership** — emits the resource plus an `import` block; a config-derived (`inferred`) ID gets a `# verify against actual state` comment, and the report reminds you to remove the resource from your old config/state before applying.
4. **Reconcile, then apply.** Run `terraform plan` in `terraform/`, resolve diffs, and for any taken-over resource complete the removal from the old config first. `generate` never runs `plan`/`apply` and never edits your existing Terraform.

!!! note "Your existing Terraform is never touched"
    The generated configuration lands in `terraform/` only. `generate` refuses to run if that path overlaps your existing Terraform directory, and the completion report states explicitly that your directory was not modified.
