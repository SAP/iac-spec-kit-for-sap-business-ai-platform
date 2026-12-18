// Package ui renders terminal output for the sap-iac CLI.
package ui

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/SAP/btp-iac-spec-kit/internal/scaffold"
)

const (
	boxWidth    = 80
	cmdColWidth = 22
)

var (
	successMark = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(10)).Bold(true).Render("✓")
	checkLine   = lipgloss.NewStyle().PaddingLeft(2)

	// Left-border panel: clean single-line accent instead of a full box.
	panel = lipgloss.NewStyle().
		BorderLeft(true).
		BorderStyle(lipgloss.ThickBorder()).
		BorderForeground(lipgloss.ANSIColor(12)).
		PaddingLeft(2).
		PaddingRight(2)

	headingStyle = lipgloss.NewStyle().Bold(true)
	sectionTitle = lipgloss.NewStyle().
			Foreground(lipgloss.ANSIColor(12)).
			Bold(true)

	cmdStyle  = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(14)).Bold(true)
	stepStyle = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(11))
	warnStyle = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(11)).Background(lipgloss.ANSIColor(0)).Bold(true)
	warnMsg   = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(15)).Background(lipgloss.ANSIColor(0)).Bold(true)
)

// Warn renders msg as a styled warning line for use on stderr.
func Warn(msg string) string {
	return warnStyle.Render("Warning:") + " " + warnMsg.Render(msg)
}

// PrintSuccess prints the post-init success message and workflow guide.
// gitInitialised should be true when git init ran successfully.
func PrintSuccess(name string, agentIDs []string, mode scaffold.Mode, gitInitialised bool) {
	printSuccess(os.Stdout, name, agentIDs, mode, gitInitialised)
}

func printSuccess(w io.Writer, name string, agentIDs []string, mode scaffold.Mode, gitInitialised bool) {
	var sb strings.Builder

	sb.WriteString("\n")
	if mode == scaffold.ModeFresh {
		sb.WriteString(checkLine.Render(successMark + "  Project " + fmt.Sprintf("%q", name) + " created"))
	} else {
		sb.WriteString(checkLine.Render(successMark + "  Project updated"))
	}
	sb.WriteString("\n")
	sb.WriteString(checkLine.Render(successMark + "  " + strings.Join(agentIDs, ", ") + " configured"))
	sb.WriteString("\n")
	if gitInitialised {
		sb.WriteString(checkLine.Render(successMark + "  Git repository initialised"))
		sb.WriteString("\n")
	}
	sb.WriteString("\n")

	var body strings.Builder

	body.WriteString(headingStyle.Render("Getting started"))
	body.WriteString("\n\n")
	if mode == scaffold.ModeFresh {
		body.WriteString("I. Open the project in your terminal\n\n")
		fmt.Fprintf(&body, "   %s\n\n", cmdStyle.Render("$ cd "+name))
		body.WriteString("II. Open your AI agent and run these in order\n\n")
	} else {
		body.WriteString("I. Open your AI agent and run these in order\n\n")
	}
	if slices.Contains(agentIDs, "gemini") {
		body.WriteString("Gemini CLI: invoke commands with /, for example /sap-iac.scenario.\n\n")
	}

	section(&body, "Define your guardrails", []stepRow{
		{"-", "sap-iac.govern", "Set guardrails — regions, naming, cost policies. Skip to use defaults (optional)."},
	})

	section(&body, "Define your infrastructure", []stepRow{
		{"1)", "sap-iac.scenario", "Describe your scenario."},
		{"2)", "sap-iac.analyse", "Scan source code to extract service dependencies automatically (optional)."},
		{"3)", "sap-iac.accounts", "Map your scenario to BTP directories and subaccounts."},
		{"4)", "sap-iac.services", "Resolve which BTP services each subaccount needs."},
		{"5)", "sap-iac.security", "Set up IdP trust, roles, role collections and role collection assignments."},
		{"6)", "sap-iac.connectivity", "Define destinations and certificates."},
	})

	section(&body, "Generate Terraform", []stepRow{
		{"7)", "sap-iac.tasks", "Build a dependency-ordered execution plan."},
		{"8)", "sap-iac.design", "Plan the Terraform file and module layout."},
		{"9)", "sap-iac.generate", "Write and validate all Terraform HCL."},
	})

	section(&body, "Utilities", []stepRow{
		{"  ", "sap-iac.next", "Show current project state and recommend the next command."},
	})

	sb.WriteString(panel.Render(body.String()))
	sb.WriteString("\n\n")

	_, _ = fmt.Fprint(w, sb.String())
}

type stepRow struct{ step, cmd, desc string }

// PrintUpdateSuccess prints the post-update summary to stdout.
func PrintUpdateSuccess(result scaffold.UpdateResult, agentIDs []string) {
	printUpdateSuccess(os.Stdout, result, agentIDs)
}

func printUpdateSuccess(w io.Writer, result scaffold.UpdateResult, agentIDs []string) {
	var sb strings.Builder

	sb.WriteString("\n")
	sb.WriteString(checkLine.Render(successMark + "  " + strings.Join(agentIDs, ", ") + " configured"))
	sb.WriteString("\n\n")

	var body strings.Builder

	nUpdated := len(result.Updated)
	nCurrent := len(result.Current)

	if nUpdated == 0 {
		body.WriteString(headingStyle.Render("Already up to date"))
		body.WriteString("\n")
	} else {
		summary := fmt.Sprintf("%d updated, %d already up to date", nUpdated, nCurrent)
		body.WriteString(headingStyle.Render(summary))
		body.WriteString("\n\n")

		body.WriteString(sectionTitle.Render("Updated"))
		body.WriteString("\n")
		for _, p := range result.Updated {
			fmt.Fprintf(&body, "  %s %s\n", stepStyle.Render("·"), filepath.Base(p))
		}

		if nCurrent > 0 {
			body.WriteString("\n")
			body.WriteString(sectionTitle.Render("Already up to date"))
			body.WriteString("\n")
			for _, p := range result.Current {
				fmt.Fprintf(&body, "  %s %s\n", stepStyle.Render("·"), filepath.Base(p))
			}
		}
	}

	sb.WriteString(panel.Render(body.String()))
	sb.WriteString("\n\n")

	_, _ = fmt.Fprint(w, sb.String())
}

func section(b *strings.Builder, title string, rows []stepRow) {
	fmt.Fprintf(b, "%s\n\n", sectionTitle.Render(title))
	for _, r := range rows {
		renderedCmd := cmdStyle.Render(r.cmd)
		// Pad based on visible width so ANSI escapes don't throw off alignment.
		pad := cmdColWidth - lipgloss.Width(renderedCmd)
		pad = max(pad, 1)
		fmt.Fprintf(b, "%s  %s%s%s\n",
			stepStyle.Render(r.step),
			renderedCmd,
			strings.Repeat(" ", pad),
			r.desc,
		)
	}
	b.WriteString("\n")
}
