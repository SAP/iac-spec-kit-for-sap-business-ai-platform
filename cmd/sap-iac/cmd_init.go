package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/SAP/btp-iac-spec-kit/internal/agentselect"
	"github.com/SAP/btp-iac-spec-kit/internal/backendselect"
	"github.com/SAP/btp-iac-spec-kit/internal/initflow"
	"github.com/SAP/btp-iac-spec-kit/internal/mcpcheck"
	"github.com/SAP/btp-iac-spec-kit/internal/platformvalidation"
	"github.com/SAP/btp-iac-spec-kit/internal/preflight"
	"github.com/SAP/btp-iac-spec-kit/internal/remotesetup"
	"github.com/SAP/btp-iac-spec-kit/internal/scaffold"
	"github.com/SAP/btp-iac-spec-kit/internal/ui"
	"github.com/SAP/btp-iac-spec-kit/skills"
	"github.com/spf13/cobra"
)

func initCmd() *cobra.Command {
	var agentFlag string
	var backendFlag string

	cmd := &cobra.Command{
		Use:   "init [name]",
		Short: "Bootstrap or update a project",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if w := preflight.Warn("terraform"); w != "" {
				cmd.PrintErrln(ui.Warn(w))
			}

			var name string
			if len(args) == 1 {
				name = args[0]
			}

			// Fail early in non-TTY environments before showing any prompts.
			if err := agentselect.CheckTTYOrFlag(agentFlag); err != nil {
				return err
			}

			intent, err := initflow.Resolve(name)
			if err != nil {
				return err
			}
			agents, err := agentselect.Select(agentFlag)
			if err != nil {
				return err
			}

			agentIDs := make([]string, len(agents))
			for i, a := range agents {
				agentIDs[i] = a.ID
			}
			if intent.Mode == scaffold.ModeAdopt {
				var ok bool
				if err := survey.AskOne(&survey.Confirm{
					Message: fmt.Sprintf("This will create specs/, memory/, and terraform/ in %s. Continue?", filepath.Base(intent.Dir)),
					Default: true,
				}, &ok); err != nil {
					return fmt.Errorf("prompt: %w", err)
				}
				if !ok {
					return nil
				}
				cmd.PrintErrln(ui.Warn("AI agents will generate Terraform files inside terraform/. Move your existing .tf files there if you want them alongside generated code."))
			}

			var globalSubdomain string
			if intent.Mode != scaffold.ModeAgentOnly {
				globalSubdomain, err = collectGlobalAccountSubdomain()
				if err != nil {
					return err
				}
			}

			// Resolve backend type: flag > interactive prompt (skippable).
			// Skip for ModeAgentOnly — that mode only updates agent files.
			backendType := backendFlag
			if backendType == "" && intent.Mode != scaffold.ModeAgentOnly {
				backendType, err = backendselect.Select(backendFlag)
				if err != nil {
					return err
				}
			}

			// Collect optional remote setup before scaffolding so we can clone
			// instead of git-init when the remote already has commits.
			var remote remotesetup.Setup
			if intent.Mode == scaffold.ModeFresh {
				if intent.RemoteAsked {
					// Remote question already answered interactively; collect branch
					// details only if the user said yes (RemoteURL non-empty).
					if intent.RemoteURL != "" {
						remote, err = remotesetup.Collect(intent.RemoteURL)
						if err != nil {
							return err
						}
					}
				} else {
					remote, err = remotesetup.Collect("")
					if err != nil {
						return err
					}
				}
			}

			var warning string
			if intent.Mode == scaffold.ModeFresh && remote.URL != "" && remote.IsExisting {
				// Existing remote: clone into the target dir, then apply agent files.
				if err := scaffold.CloneAndBranch(remote.URL, intent.Dir, remote.WorkingBranch); err != nil {
					return err
				}
				warning, err = scaffold.Apply(intent.Dir, scaffold.ModeAdopt, skills.Commands, agents)
			} else if intent.Mode == scaffold.ModeFresh {
				warning, err = scaffold.Scaffold(intent.Dir, skills.Commands, agents)
			} else {
				warning, err = scaffold.Apply(intent.Dir, intent.Mode, skills.Commands, agents)
			}
			if err != nil {
				return err
			}
			if warning != "" {
				cmd.PrintErrln(ui.Warn(warning))
			}
			// Wire empty remote after git init.
			if intent.Mode == scaffold.ModeFresh && remote.URL != "" && !remote.IsExisting {
				if err := scaffold.SetRemote(intent.Dir, remote.URL, remote.DefaultBranch, remote.WorkingBranch); err != nil {
					return fmt.Errorf("git remote setup: %w", err)
				}
			}
			// Inspect the resolved target after scaffolding or cloning so Gemini
			// project settings are available even for remote initialization.
			for _, w := range mcpcheck.Run(mcpcheck.NonBTPChecks, agentIDs, intent.Dir) {
				cmd.PrintErrln(ui.Warn(w))
			}
			capabilities := platformvalidation.Detect(agentIDs, intent.Dir)
			for _, w := range capabilities.Warnings(agentIDs) {
				cmd.PrintErrln(ui.Warn(w))
			}
			if err := capabilities.Write(intent.Dir); err != nil {
				return err
			}
			if intent.Mode != scaffold.ModeAgentOnly {
				if err := scaffold.WriteGlobalAccountSubdomain(intent.Dir, globalSubdomain); err != nil {
					return err
				}
			}
			if backendType != "" {
				if err := scaffold.WriteBackendRecord(intent.Dir, backendType); err != nil {
					return err
				}
			}

			ui.PrintSuccess(intent.Dir, agentIDs, intent.Mode, warning == "")
			return nil
		},
	}

	cmd.Flags().StringVar(&agentFlag, "agent", "", "comma-separated list of agents to configure (claude, codex, cursor, copilot, gemini)")
	cmd.Flags().StringVar(&backendFlag, "backend", "", "terraform backend type (local, remote, azurerm, consul, cos, gcs, http, kubernetes, oci, oss, pg, s3); omit to be prompted")
	return cmd
}

// collectGlobalAccountSubdomain offers the optional initialization-only input.
func collectGlobalAccountSubdomain() (string, error) {
	var subdomain string
	if err := survey.AskOne(
		&survey.Input{Message: "Global account subdomain (optional):"},
		&subdomain,
	); err != nil {
		return "", fmt.Errorf("prompt: %w", err)
	}
	return strings.TrimSpace(subdomain), nil
}
