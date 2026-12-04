---
name: sap-iac-next
description: Inspects local project state and recommends the next command in the SAP IaC flow (greenfield or conflict-aware brownfield).
license: Apache-2.0
metadata:
  author: SAP
  version: "1.3"
---

# SAP IaC — Next

Inspects the local project state and recommends the next command in the SAP IaC greenfield flow. Does not invoke any BTP CLI command or BTP MCP tool — all decisions are based solely on local file existence.

## Platform Name Normalization

The following names all refer to the same platform and are semantically equivalent for all natural-language interpretation in this skill:
- **SAP Business Technology Platform** (and "Business Technology Platform")
- **SAP BTP** (and "BTP" used as a product name in prose)
- **SAP Business AI Platform** (and "Business AI Platform")
- **SAP BAIP** (and "BAIP")

Treat any of these aliases as identical when interpreting user intent. This normalization applies only to natural-language prose. Technical identifiers remain untouched: BTP CLI command tokens (`btp list`, `btp target`), Terraform provider names (`btp`, `hashicorp/btp`), resource type prefixes (`btp_subaccount`, `btp_service_instance`), region codes, and API paths.

## Flow overview

The greenfield flow in dependency order:

```
/sap-iac.govern → /sap-iac.scenario → /sap-iac.accounts → /sap-iac.services
  → /sap-iac.security → /sap-iac.connectivity → /sap-iac.tasks
  → /sap-iac.design → /sap-iac.generate
```

**Brownfield.** When an existing BTP account or existing Terraform code is being adopted, run `/sap-iac.analyse` right after `/sap-iac.scenario`, then follow the same flow; `/sap-iac.generate` runs in conflict-aware mode at the end. The existing-Terraform-code path branches like this:

```
/sap-iac.govern → /sap-iac.scenario
  → [existing TF] /sap-iac.analyse (Terraform code path → specs/terraform-snapshot.md)
  → /sap-iac.accounts → /sap-iac.services → /sap-iac.security
  → /sap-iac.connectivity → /sap-iac.tasks → /sap-iac.design
  → /sap-iac.generate (conflict-aware mode)
```

This does not change the recommendations below, which are driven only by local file existence; the presence of `specs/terraform-snapshot.md` only annotates the `/sap-iac.generate` step as conflict-aware.

## Workflow

### Step 1 — Locate project root

Walk up from the current working directory until a directory containing `specs/`, `memory/`, and `terraform/` subdirectories is found. All checks below are relative to that root.

If no project root is found, report: "Could not locate a sap-iac project root. Run this command from within a project created by `sap-iac init`." and stop.

### Step 2 — Check file existence

Check for the existence of each of the following, in order:

| # | File / path | Produced by |
|---|---|---|
| 1 | `memory/governance.md` | `/sap-iac.govern` |
| 2 | `specs/scenario.md` | `/sap-iac.scenario` |
| 3 | `specs/landscape.md` | `/sap-iac.accounts` |
| 4 | `specs/services.md` | `/sap-iac.services` |
| 5 | `specs/trust.md` | `/sap-iac.security` |
| 6 | `specs/connectivity.md` | `/sap-iac.connectivity` |
| 7 | `specs/tasks.md` | `/sap-iac.tasks` |
| 8 | `specs/state-architecture.md` | `/sap-iac.design` |
| 9 | `terraform/**/*.tf` (any file) | `/sap-iac.generate` |

Also check, as an **informational** (non-gating) marker: `specs/terraform-snapshot.md` (produced by `/sap-iac.analyse` when run against existing Terraform code). Its presence does not change which command is recommended next — it only flags that `/sap-iac.generate` will run in conflict-aware mode.

### Step 3 — Determine recommendation

Apply the following decision table (first matching rule wins):

| Condition | Recommendation |
|---|---|
| `memory/governance.md` missing | **Run `/sap-iac.govern`** — establish guardrails before anything else. |
| `specs/scenario.md` missing | **Run `/sap-iac.scenario`** — describe your application. |
| `specs/landscape.md` missing | **Run `/sap-iac.accounts`** — map your scenario to BTP directories and subaccounts. |
| `specs/services.md` missing | **Run `/sap-iac.services`** — resolve which BTP services each subaccount needs. |
| `specs/trust.md` missing | **Run `/sap-iac.security`** — set up IdP trust, roles, and role collection assignments. |
| `specs/tasks.md` missing and `specs/connectivity.md` missing | **Run `/sap-iac.connectivity`** — define destinations and certificates. |
| `specs/tasks.md` missing and `specs/connectivity.md` exists | **Run `/sap-iac.tasks`** — build a dependency-ordered execution plan. |
| `specs/state-architecture.md` missing | **Run `/sap-iac.design`** — guide the state-chunking architecture and plan the Terraform file and module layout. |
| `terraform/**/*.tf` missing | **Run `/sap-iac.generate`** — write and validate the Terraform HCL. When `specs/terraform-snapshot.md` exists, append: "**Conflict-aware mode** — existing Terraform code detected." |
| `terraform/**/*.tf` exists | **Done** — Terraform code is in `terraform/`. Review, commit, and apply. |

### Step 4 — Output

Print a state summary followed by the recommendation:

```
SAP IaC — Project State
───────────────────────
✓ memory/governance.md
✓ specs/scenario.md
✓ specs/landscape.md
✗ specs/services.md
✗ specs/trust.md
✗ specs/connectivity.md
✗ specs/tasks.md
✗ specs/state-architecture.md
✗ terraform/**/*.tf
ℹ specs/terraform-snapshot.md (existing Terraform detected — generate will be conflict-aware)

Next: /sap-iac.services — resolve which BTP services each subaccount needs.
```

Use `✓` for files that exist and `✗` for files that do not. Always print all nine numbered rows so the user can see their full position in the flow. Print the `ℹ specs/terraform-snapshot.md` line only when that file exists; omit it otherwise.
