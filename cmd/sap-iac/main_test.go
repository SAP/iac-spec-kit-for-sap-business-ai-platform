package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SAP/btp-iac-spec-kit/internal/initflow"
	"github.com/SAP/btp-iac-spec-kit/internal/scaffold"
)

func TestGeminiInitHelp(t *testing.T) {
	cmd := rootCmd()
	var output bytes.Buffer
	cmd.SetOut(&output)
	cmd.SetArgs([]string{"init", "--help"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "claude, codex, cursor, copilot, gemini") {
		t.Fatalf("help missing supported agent set: %s", &output)
	}
}

func TestGeminiInitNamedProjectRefresh(t *testing.T) {
	parent, home := t.TempDir(), t.TempDir()
	t.Chdir(parent)
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	project := filepath.Join(parent, "project")
	for _, rel := range []string{"specs/scenario.md", "memory/global-account.md", "terraform/main.tf", ".gemini/commands/custom.toml"} {
		path := filepath.Join(project, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("user content"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	settings := []byte(`{"mcpServers":{"Terraform-MCP":{"command":"fake"},"BTP-MCP":{"command":"fake","env":{"TOKEN":"private-token"}}}}`)
	settingsPath := filepath.Join(project, ".gemini", "settings.json")
	if err := os.WriteFile(settingsPath, settings, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, configured := range []bool{true, false} {
		if !configured {
			if err := os.WriteFile(settingsPath, []byte("{}"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		cmd := rootCmd()
		var warnings bytes.Buffer
		cmd.SetErr(&warnings)
		cmd.SetArgs([]string{"init", "project", "--agent", "gemini"})
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(warnings.String(), "No Terraform or OpenTofu MCP") == configured {
			t.Fatalf("wrong target-project warning, configured=%v: %s", configured, &warnings)
		}
		for _, rel := range []string{".gemini/commands/sap-iac.scenario.toml", ".gemini/skills/sap-iac-scenario/SKILL.md"} {
			if _, err := os.Stat(filepath.Join(project, filepath.FromSlash(rel))); err != nil {
				t.Fatal(err)
			}
		}
		record, err := os.ReadFile(filepath.Join(project, ".sap-iac", "platform-validation.md"))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(record), "BTP MCP agents: gemini") != configured || strings.Contains(string(record), "private-token") {
			t.Fatalf("incorrect refreshed record: %s", record)
		}
	}
	for _, rel := range []string{"specs/scenario.md", "memory/global-account.md", "terraform/main.tf", ".gemini/commands/custom.toml"} {
		data, err := os.ReadFile(filepath.Join(project, filepath.FromSlash(rel)))
		if err != nil || string(data) != "user content" {
			t.Fatalf("refresh changed %s", rel)
		}
	}
}

func TestUpdateCommandRegistered(t *testing.T) {
	root := rootCmd()
	found := false
	for _, sub := range root.Commands() {
		if sub.Name() == "update" {
			found = true
		}
	}
	if !found {
		t.Error("'update' subcommand not registered on rootCmd")
	}
}

func TestExistingDirIntent(t *testing.T) {
	dir := t.TempDir()
	if got := initflow.ResolveExistingDir(dir); got.Mode != scaffold.ModeAdopt {
		t.Errorf("bare directory mode = %v, want ModeAdopt", got.Mode)
	}

	if err := os.Mkdir(filepath.Join(dir, "memory"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := initflow.ResolveExistingDir(dir); got.Mode != scaffold.ModeAgentOnly {
		t.Errorf("existing project mode = %v, want ModeAgentOnly", got.Mode)
	}
}
