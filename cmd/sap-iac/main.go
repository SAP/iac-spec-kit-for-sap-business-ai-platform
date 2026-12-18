// Command sap-iac is the Infrastructure-as-Code Specification Toolkit for SAP Business AI Platform.
package main

import (
	"os"

	"github.com/spf13/cobra"
)

// version is injected at build time via -ldflags "-X main.version=<value>".
var version = "dev"

func main() {
	if err := rootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}

func rootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:          "sap-iac",
		Short:        "Infrastructure-as-Code Specification Toolkit for SAP Business AI Platform",
		SilenceUsage: true,
	}
	root.AddCommand(initCmd())
	root.AddCommand(catalogueCmd())
	root.AddCommand(updateCmd())
	root.AddCommand(versionCmd())
	return root
}
