# Troubleshooting

This page lists the errors and warnings `sap-iac init` can emit, and how to resolve each one. Errors stop the command; warnings are advisory and the project is still created.

## Errors (`init` stops)

### `no TTY detected: use --agent to specify agents (e.g. --agent claude,codex,cursor,copilot,gemini)`

You ran `init` without `--agent` in a non-interactive context (CI, a pipe, or some IDE terminals). Without a terminal, the interactive picker cannot be shown, so pass the agents explicitly:

```sh
sap-iac init my-project --agent claude
```

In a non-interactive context you must also pass the directory name. Only agent-only refresh of an existing sap-iac project is fully non-interactive; fresh and adopt initialization still collect interactive input.

Passing `--backend` skips the backend chooser only; it does not suppress the global-account prompt.

### `unknown agent "<id>" — supported: claude, codex, cursor, copilot, gemini`

`--agent` accepts `claude`, `codex`, `cursor`, `copilot`, and `gemini`, comma-separated. Check for typos and stray spaces — for example, `--agent claude,gemini`.

### `--agent value is empty — supported: claude, codex, cursor, copilot, gemini`

You passed `--agent` with only whitespace (e.g. `--agent " "`). Provide at least one agent ID, comma-separated: `--agent claude`.

### `at least one agent must be selected`

The interactive multi-select was dismissed without a choice. Select at least one agent (space to toggle, enter to confirm), or pass `--agent`.

### `invalid project name "<name>": must not contain path separators or start with '.'`

The project name is validated before any scaffolding runs. Names containing a path separator (e.g. `sap-iac init foo/bar`) or starting with a dot (e.g. `sap-iac init .foo`) are rejected to prevent directory traversal and hidden-directory confusion. Choose a plain name: `sap-iac init my-project`.

### `cannot derive project name from URL "<url>"`

The remote URL selected during the interactive fresh-project flow did not contain a usable repository name. Use a Git URL with a final repository component, for example `https://github.com/acme/orders.git` or `git@github.com:acme/orders.git`. The local directory name is derived from that component.

### `invalid branch name "<name>"`

The selected default or working branch does not satisfy Git's branch-name rules. Use a normal branch name such as `main` or `feature/iac-setup`; names with empty components, consecutive dots, spaces, or other Git-invalid characters are rejected before project files are created.

### `checking remote: git ls-remote ...`, `git clone ...`, or `git remote setup ...`

Remote setup needs Git, a reachable repository URL, and any required credentials or SSH configuration. Confirm that `git ls-remote <url>` succeeds in your terminal, then retry. If cloning or remote setup failed after a directory was created, inspect that directory before retrying or choose a different target name; the CLI does not remove a cloned or locally scaffolded repository after a later remote-configuration failure.

## Warnings (`init` still succeeds)

!!! info "Warnings do not stop `init`"
    Each warning below is advisory. The project is created regardless; the warning tells you what to install or configure to unblock a later step.

### `Warning: "terraform" was not found on $PATH — install it before running terraform commands.`

The `terraform` executable is not installed. You can scaffold now, but the generation skill requires it for `terraform init`, formatting, and validation. OpenTofu-compatible HCL can still be used separately after generation.

### `Warning: "git" was not found on $PATH — run "git init" manually in the project directory.`

Git is not installed, so local `init` skipped repository initialisation. The project is fine; run `git init` inside it once Git is available. This warning applies to local scaffolding; optional remote-repository setup requires Git and stops if Git cannot query the remote.

### `Warning: [<agent>] No Terraform or OpenTofu MCP server detected. Terraform operations in your AI agent may not work.`

Your agent has no MCP server configured for Terraform/OpenTofu. `init` does not set this up — configuring it is your responsibility. Without the Terraform server the agent cannot run Terraform. Configure the server in your agent, then reopen the project.

### `Warning: [<agent>] No BTP CLI or BTP MCP server detected. Platform validation will use user input without blocking.`

Your agent has no BTP CLI or per-agent BTP MCP route for platform validation. `init` does not set these up — configuring them is your responsibility. Without a BTP route, platform validation falls back to your input without blocking. Configure the BTP CLI or a BTP MCP server for your agent, then reopen the project.

## Other

### `git init` failed

If Git **is** installed but `git init` fails, `init` treats this as a hard error and removes the partially created project. Resolve the underlying problem (permissions, corrupt configuration) and re-run.

### The agent does not recognise the `sap-iac.*` commands

Confirm you scaffolded for the agent you are using and that its command directory exists (`.claude/commands/`, `.codex/prompts/`, `.cursor/rules/`, `.github/instructions/`, or `.gemini/commands/`). If you recently updated the CLI, run `sap-iac update --agent <your-agent>` from inside the project to refresh the command files, or see [Updating](updating.md).

For Gemini CLI, command files must be TOML, such as `.gemini/commands/sap-iac.scenario.toml`. Run `/commands reload`, then `/commands list`, from a session started in the project directory. Native `SKILL.md` files alone do not define `/sap-iac.*` slash commands.

### Gemini CLI does not discover a native skill

Confirm `.gemini/skills/sap-iac-<command>/SKILL.md` exists, then run `/skills reload` and `/skills list`. Check for a same-named skill under `.agents/skills/`, which takes precedence, or a disabled skill in Gemini settings.

### Gemini MCP warning despite configured servers

`init` reads `mcpServers` in `~/.gemini/settings.json` and the initialized project's `.gemini/settings.json`. Check that the JSON is readable and valid and that server names contain `terraform`, `opentofu`, or `btp` as appropriate (case-insensitive). System settings, extension-managed servers, and Docker gateway profiles are not inspected for Gemini. Detection does not establish connectivity or modify your settings; see the [Gemini MCP guide](https://geminicli.com/docs/tools/mcp-server/) for configuration.
