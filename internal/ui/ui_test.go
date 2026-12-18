package ui

import (
	"strings"
	"testing"

	"github.com/SAP/btp-iac-spec-kit/internal/scaffold"
)

func TestPrintSuccessContainsCommands(t *testing.T) {
	var buf strings.Builder
	printSuccess(&buf, "my-project", []string{"claude", "cursor"}, scaffold.ModeFresh, true)
	output := buf.String()

	for _, cmd := range []string{
		"sap-iac.scenario", "sap-iac.accounts", "sap-iac.services",
		"sap-iac.security", "sap-iac.connectivity", "sap-iac.tasks",
		"sap-iac.design", "sap-iac.generate", "sap-iac.govern", "sap-iac.analyse",
		"sap-iac.next",
	} {
		if !strings.Contains(output, cmd) {
			t.Errorf("output missing command %q", cmd)
		}
	}
}

func TestGeminiSuccessShowsSlashInvocation(t *testing.T) {
	for _, mode := range []scaffold.Mode{scaffold.ModeFresh, scaffold.ModeAdopt, scaffold.ModeAgentOnly} {
		var buf strings.Builder
		printSuccess(&buf, "my-project", []string{"gemini"}, mode, false)
		if !strings.Contains(buf.String(), "gemini configured") || !strings.Contains(buf.String(), "/sap-iac.scenario") {
			t.Fatalf("Gemini guide missing invocation instructions: %s", &buf)
		}
	}
}

func TestPrintSuccessAlignsUtilityCommand(t *testing.T) {
	var buf strings.Builder
	printSuccess(&buf, "my-project", []string{"claude"}, scaffold.ModeFresh, true)

	commandColumn := func(command string) int {
		for line := range strings.SplitSeq(buf.String(), "\n") {
			if column := strings.Index(line, command); column >= 0 {
				return column
			}
		}
		t.Fatalf("output missing command %q", command)
		return 0
	}

	if got, want := commandColumn("sap-iac.next"), commandColumn("sap-iac.scenario"); got != want {
		t.Errorf("sap-iac.next begins in column %d, want %d", got, want)
	}
}

func TestPrintSuccessContainsName(t *testing.T) {
	var buf strings.Builder
	printSuccess(&buf, "my-project", []string{"claude"}, scaffold.ModeFresh, true)
	output := buf.String()

	if !strings.Contains(output, "my-project") {
		t.Error("output missing project name")
	}
	if !strings.Contains(output, "claude") {
		t.Error("output missing agent ID")
	}
}

func TestPrintUpdateSuccessWithChanges(t *testing.T) {
	result := scaffold.UpdateResult{
		Updated: []string{".claude/commands/sap-iac.govern.md", ".claude/commands/sap-iac.generate.md"},
		Current: []string{".claude/commands/sap-iac.scenario.md"},
	}
	var buf strings.Builder
	printUpdateSuccess(&buf, result, []string{"claude"})
	out := buf.String()

	if !strings.Contains(out, "claude") {
		t.Error("output missing agent ID")
	}
	if !strings.Contains(out, "2 updated") {
		t.Errorf("output missing update count: %s", out)
	}
	if !strings.Contains(out, "1 already") {
		t.Errorf("output missing current count: %s", out)
	}
	if !strings.Contains(out, "sap-iac.govern.md") {
		t.Error("output missing updated filename")
	}
}

func TestPrintUpdateSuccessAllCurrent(t *testing.T) {
	result := scaffold.UpdateResult{
		Current: []string{".claude/commands/sap-iac.govern.md"},
	}
	var buf strings.Builder
	printUpdateSuccess(&buf, result, []string{"claude"})
	out := buf.String()
	if !strings.Contains(out, "Already up to date") {
		t.Errorf("all-current case missing 'Already up to date': %s", out)
	}
}

func TestPrintSuccessUpdated(t *testing.T) {
	var buf strings.Builder
	printSuccess(&buf, "", []string{"cursor"}, scaffold.ModeAgentOnly, false)
	output := buf.String()

	if !strings.Contains(output, "Project updated") {
		t.Error("AgentOnly: expected 'Project updated'")
	}
	if strings.Contains(output, "cd ") {
		t.Error("AgentOnly: unexpected cd step in output")
	}
}
