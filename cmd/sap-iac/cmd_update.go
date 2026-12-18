package main

import (
	"fmt"
	"os"

	"github.com/SAP/btp-iac-spec-kit/internal/agentselect"
	"github.com/SAP/btp-iac-spec-kit/internal/mcpcheck"
	"github.com/SAP/btp-iac-spec-kit/internal/platformvalidation"
	"github.com/SAP/btp-iac-spec-kit/internal/scaffold"
	"github.com/SAP/btp-iac-spec-kit/internal/ui"
	"github.com/SAP/btp-iac-spec-kit/skills"
	"github.com/spf13/cobra"
)

func updateCmd() *cobra.Command {
	var agentFlag string

	cmd := &cobra.Command{
		Use:   "update",
		Short: "Refresh agent command files from the embedded toolkit",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := agentselect.CheckTTYOrFlag(agentFlag); err != nil {
				return err
			}

			dir, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get working directory: %w", err)
			}

			if !scaffold.IsProject(dir) {
				return fmt.Errorf("not a sap-iac project: run 'sap-iac init' first")
			}

			agents, err := agentselect.Select(agentFlag)
			if err != nil {
				return err
			}

			agentIDs := make([]string, len(agents))
			for i, a := range agents {
				agentIDs[i] = a.ID
			}

			result, err := scaffold.Update(dir, skills.Commands, agents)
			if err != nil {
				return err
			}

			for _, w := range mcpcheck.Run(mcpcheck.NonBTPChecks, agentIDs, dir) {
				cmd.PrintErrln(ui.Warn(w))
			}
			capabilities := platformvalidation.Detect(agentIDs, dir)
			for _, w := range capabilities.Warnings(agentIDs) {
				cmd.PrintErrln(ui.Warn(w))
			}
			if err := capabilities.Write(dir); err != nil {
				return err
			}

			ui.PrintUpdateSuccess(result, agentIDs)
			return nil
		},
	}

	cmd.Flags().StringVar(&agentFlag, "agent", "", "comma-separated list of agents to configure (claude, codex, cursor, copilot, gemini)")
	return cmd
}
