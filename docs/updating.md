# Updating

This page explains how to update the `sap-iac` CLI and how to refresh the command files in an existing project.

## Update the CLI

If you installed with `go install`, re-run it to fetch the latest version:

```sh
go install github.com/SAP/btp-iac-spec-kit/cmd/sap-iac@latest
```

If you built from source, pull and rebuild:

```sh
git pull
go build -o sap-iac ./cmd/sap-iac
```

## Refresh an existing project

!!! info "Command files are embedded at build time"
    The `sap-iac.<skill>` command files are embedded into the CLI binary when it is built. Updating the CLI does not retroactively change the command files already scaffolded into your projects.

To pick up updated commands in an existing project:

1. Update the CLI, as described above.
2. From inside the project directory, run:
   ```sh
   sap-iac update --agent claude
   ```
   `update` rewrites only the agent command files and reports which files changed and which were already current. Your `specs/`, `memory/`, and `terraform/` content is never touched.

   Alternatively, `sap-iac init` from the parent directory achieves the same result for an existing sap-iac project:
   ```sh
   sap-iac init my-project --agent claude
   ```

To add or refresh Gemini CLI, run from inside the project:

```sh
sap-iac update --agent gemini
```

This refreshes both `.gemini/commands/sap-iac.<command>.toml` and `.gemini/skills/sap-iac-<command>/SKILL.md`, including embedded runtime resources. Managed toolkit files are overwritten with the current CLI version. Unrelated custom commands, custom skills, Gemini settings, and unselected agent files are preserved.

Inside Gemini CLI, run `/commands reload` and `/skills reload` after refreshing, or start a new session. Check `/commands list` and `/skills list` to confirm discovery. A same-named skill under `.agents/skills/` takes precedence over the refreshed `.gemini/skills/` copy.
