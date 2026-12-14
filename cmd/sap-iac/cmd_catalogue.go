package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/SAP/btp-iac-spec-kit/internal/catalogue"
	"github.com/SAP/btp-iac-spec-kit/internal/catalogueutil"
	"github.com/SAP/btp-iac-spec-kit/internal/scaffold"
	"github.com/spf13/cobra"
)

func catalogueCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "catalogue",
		Short: "Manage the service parameters catalogue",
	}
	cmd.AddCommand(convertCmd())
	return cmd
}

func convertCmd() *cobra.Command {
	var service string
	var plans string
	var appendFlag bool

	cmd := &cobra.Command{
		Use:   "convert <schema.json>",
		Short: "Convert a JSON Schema file into a catalogue YAML entry",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			schemaBytes, err := os.ReadFile(args[0])
			if err != nil {
				return fmt.Errorf("read schema: %w", err)
			}
			planList := strings.Split(plans, ",")
			for i, p := range planList {
				planList[i] = strings.TrimSpace(p)
			}
			if service == "" {
				return fmt.Errorf("--service must not be empty")
			}
			filtered := planList[:0]
			for _, p := range planList {
				if p != "" {
					filtered = append(filtered, p)
				}
			}
			if len(filtered) == 0 {
				return fmt.Errorf("--plans must contain at least one non-empty plan name")
			}
			planList = filtered
			out, err := catalogue.Convert(schemaBytes, service, planList)
			if err != nil {
				return fmt.Errorf("convert: %w", err)
			}
			if !appendFlag {
				_, err = cmd.OutOrStdout().Write(out)
				return err
			}
			// --append: find project root and append to catalogue file.
			cwd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("getwd: %w", err)
			}
			root, found := catalogueutil.FindProjectRoot(cwd)
			if !found {
				return fmt.Errorf("no sap-iac project found in %s or any parent directory", cwd)
			}
			dest := filepath.Join(root, "memory", scaffold.CatalogueFile)
			if err := catalogueutil.AppendToCatalogue(dest, out); err != nil {
				return err
			}
			cmd.Printf("Appended entry for %q to %s\n", service, dest)
			return nil
		},
	}
	cmd.Flags().StringVar(&service, "service", "", "service_offering_name (required)")
	cmd.Flags().StringVar(&plans, "plans", "", "comma-separated plan names (required)")
	cmd.Flags().BoolVar(&appendFlag, "append", false, "append entry to memory/service-params-catalogue.yaml in the nearest project root")
	_ = cmd.MarkFlagRequired("service")
	_ = cmd.MarkFlagRequired("plans")
	return cmd
}
