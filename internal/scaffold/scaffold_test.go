package scaffold

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SAP/btp-iac-spec-kit/skills"
)

func TestScaffoldClaude(t *testing.T) {
	tmp := t.TempDir()
	orig, _ := os.Getwd()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(orig) //nolint:errcheck

	agents := []Agent{KnownAgents["claude"]}
	if _, err := Scaffold("myproject", skills.Commands, agents); err != nil {
		t.Fatalf("Scaffold: %v", err)
	}

	expected := []string{
		"specs", "memory", "terraform",
		filepath.Join(".claude", "commands"),
		".gitignore", ".git",
		filepath.Join(".claude", "commands", "sap-iac.govern.md"),
		filepath.Join(".claude", "commands", "sap-iac.generate.md"),
	}
	for _, rel := range expected {
		if _, err := os.Stat(filepath.Join("myproject", rel)); err != nil {
			t.Errorf("missing: myproject/%s", rel)
		}
	}

	// All eleven command files must be present.
	allCmds := []string{
		"sap-iac.govern.md", "sap-iac.scenario.md", "sap-iac.analyse.md",
		"sap-iac.accounts.md", "sap-iac.services.md", "sap-iac.security.md",
		"sap-iac.connectivity.md", "sap-iac.next.md", "sap-iac.tasks.md",
		"sap-iac.design.md", "sap-iac.generate.md",
	}
	for _, f := range allCmds {
		if _, err := os.Stat(filepath.Join("myproject", ".claude", "commands", f)); err != nil {
			t.Errorf("missing command file: .claude/commands/%s", f)
		}
	}
	entries, err := os.ReadDir(filepath.Join("myproject", ".claude", "commands"))
	if err != nil {
		t.Fatalf("ReadDir .claude/commands: %v", err)
	}
	if got := len(entries); got != len(allCmds) {
		t.Errorf(".claude/commands has %d files, want %d", got, len(allCmds))
	}
	// Cursor dir must NOT be created.
	if _, err := os.Stat(filepath.Join("myproject", ".cursor")); err == nil {
		t.Error("unexpected .cursor dir created for claude-only selection")
	}
}

func TestScaffoldCursor(t *testing.T) {
	tmp := t.TempDir()
	orig, _ := os.Getwd()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(orig) //nolint:errcheck

	agents := []Agent{KnownAgents["cursor"]}
	if _, err := Scaffold("myproject", skills.Commands, agents); err != nil {
		t.Fatalf("Scaffold: %v", err)
	}

	if _, err := os.Stat(filepath.Join("myproject", ".cursor", "rules", "sap-iac.govern.mdc")); err != nil {
		t.Errorf("missing cursor rule file: %v", err)
	}
	if _, err := os.Stat(filepath.Join("myproject", ".claude")); err == nil {
		t.Error("unexpected .claude dir created for cursor-only selection")
	}
}

func TestScaffoldCodex(t *testing.T) {
	tmp := t.TempDir()
	orig, _ := os.Getwd()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(orig) //nolint:errcheck

	agents := []Agent{KnownAgents["codex"]}
	if _, err := Scaffold("myproject", skills.Commands, agents); err != nil {
		t.Fatalf("Scaffold: %v", err)
	}

	if _, err := os.Stat(filepath.Join("myproject", ".codex", "prompts", "sap-iac.govern.md")); err != nil {
		t.Errorf("missing codex prompt file: %v", err)
	}
	if _, err := os.Stat(filepath.Join("myproject", ".claude")); err == nil {
		t.Error("unexpected .claude dir created for codex-only selection")
	}
}

func TestScaffoldCopilot(t *testing.T) {
	tmp := t.TempDir()
	orig, _ := os.Getwd()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(orig) //nolint:errcheck

	agents := []Agent{KnownAgents["copilot"]}
	if _, err := Scaffold("myproject", skills.Commands, agents); err != nil {
		t.Fatalf("Scaffold: %v", err)
	}

	if _, err := os.Stat(filepath.Join("myproject", ".github", "instructions", "sap-iac.govern.instructions.md")); err != nil {
		t.Errorf("missing copilot instructions file: %v", err)
	}
}

func TestScaffoldMultiAgent(t *testing.T) {
	tmp := t.TempDir()
	orig, _ := os.Getwd()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(orig) //nolint:errcheck

	agents := []Agent{KnownAgents["claude"], KnownAgents["codex"], KnownAgents["cursor"], KnownAgents["copilot"]}
	if _, err := Scaffold("myproject", skills.Commands, agents); err != nil {
		t.Fatalf("Scaffold: %v", err)
	}

	checks := []string{
		filepath.Join(".claude", "commands", "sap-iac.scenario.md"),
		filepath.Join(".codex", "prompts", "sap-iac.scenario.md"),
		filepath.Join(".cursor", "rules", "sap-iac.scenario.mdc"),
		filepath.Join(".github", "instructions", "sap-iac.scenario.instructions.md"),
	}
	for _, rel := range checks {
		if _, err := os.Stat(filepath.Join("myproject", rel)); err != nil {
			t.Errorf("missing: myproject/%s", rel)
		}
	}
}

func TestScaffoldRefusesExistingDir(t *testing.T) {
	tmp := t.TempDir()
	orig, _ := os.Getwd()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(orig) //nolint:errcheck

	if err := os.Mkdir("exists", 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Scaffold("exists", skills.Commands, []Agent{KnownAgents["claude"]}); err == nil {
		t.Error("expected error when directory already exists, got nil")
	}
}

func TestScaffoldGitAbsent(t *testing.T) {
	tmp := t.TempDir()
	orig, _ := os.Getwd()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(orig) //nolint:errcheck

	// Hide git from PATH so LookPath fails.
	t.Setenv("PATH", "")

	agents := []Agent{KnownAgents["claude"]}
	notice, err := Scaffold("myproject", skills.Commands, agents)
	if err != nil {
		t.Fatalf("Scaffold should succeed without git, got: %v", err)
	}
	if notice == "" {
		t.Error("expected non-empty notice when git is absent")
	}
	// Files created; no .git dir.
	if _, err := os.Stat(filepath.Join("myproject", ".gitignore")); err != nil {
		t.Error("missing .gitignore")
	}
	if _, err := os.Stat(filepath.Join("myproject", ".git")); err == nil {
		t.Error(".git dir should not exist when git was absent")
	}
}

func TestIsProject(t *testing.T) {
	dir := t.TempDir()

	if IsProject(dir) {
		t.Error("empty dir should not be detected as a project")
	}

	if err := os.Mkdir(filepath.Join(dir, "specs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !IsProject(dir) {
		t.Error("dir with specs/ should be detected as a project")
	}
}

func TestApplyAdopt(t *testing.T) {
	dir := t.TempDir()
	// Pre-existing .tf file at root — simulates an existing Terraform repo.
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte("# existing"), 0o644); err != nil {
		t.Fatal(err)
	}

	agents := []Agent{KnownAgents["claude"]}
	if _, err := Apply(dir, ModeAdopt, skills.Commands, agents); err != nil {
		t.Fatalf("Apply(Adopt): %v", err)
	}

	mustExist := []string{
		"specs", "memory", "terraform",
		filepath.Join(".claude", "commands", "sap-iac.govern.md"),
		".gitignore",
	}
	for _, rel := range mustExist {
		if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
			t.Errorf("Adopt: missing %s", rel)
		}
	}
	// Pre-existing file must be untouched.
	if _, err := os.Stat(filepath.Join(dir, "main.tf")); err != nil {
		t.Error("Adopt: main.tf was removed")
	}
	// git init must NOT run (no .git created).
	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		t.Error("Adopt: unexpected .git created")
	}
}

func TestApplyAdoptPreservesGitignore(t *testing.T) {
	dir := t.TempDir()
	existing := "# custom\n"
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := Apply(dir, ModeAdopt, skills.Commands, []Agent{KnownAgents["claude"]}); err != nil {
		t.Fatalf("Apply(Adopt): %v", err)
	}

	got, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	want := existing + ".sap-iac/platform-validation.md\nmemory/global-account.md\n"
	if string(got) != want {
		t.Errorf("Adopt: .gitignore = %q, want %q", string(got), want)
	}
}

func TestEnsureGitignoreEntryRecognizesCRLFAndDirectoryRule(t *testing.T) {
	tests := []struct {
		existing string
		entry    string
	}{
		{existing: ".sap-iac/platform-validation.md\r\n", entry: ".sap-iac/platform-validation.md"},
		{existing: ".sap-iac/\n", entry: ".sap-iac/platform-validation.md"},
		{existing: "memory/\n", entry: filepath.Join("memory", GlobalAccountFile)},
	}
	for _, test := range tests {
		dir := t.TempDir()
		path := filepath.Join(dir, ".gitignore")
		if err := os.WriteFile(path, []byte(test.existing), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := ensureGitignoreEntry(dir, test.entry); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != test.existing {
			t.Errorf(".gitignore changed from %q to %q", test.existing, got)
		}
	}
}

func TestApplyAgentOnly(t *testing.T) {
	dir := t.TempDir()
	// Simulate an existing sap-iac project — specs and memory already exist.
	for _, d := range []string{"specs", "memory", "terraform"} {
		if err := os.Mkdir(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	// Add cursor on top of an existing project.
	if _, err := Apply(dir, ModeAgentOnly, skills.Commands, []Agent{KnownAgents["cursor"]}); err != nil {
		t.Fatalf("Apply(AgentOnly): %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, ".cursor", "rules", "sap-iac.govern.mdc")); err != nil {
		t.Error("AgentOnly: missing cursor rule file")
	}
	// AgentOnly records local files that must remain untracked too.
	data, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil || !strings.Contains(string(data), ".sap-iac/platform-validation.md") || !strings.Contains(string(data), "memory/global-account.md") {
		t.Errorf("AgentOnly: local-file ignore rules missing: %v", err)
	}
}

func TestWriteBackendRecord(t *testing.T) {
	for _, bt := range KnownBackends {
		t.Run(bt, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, "memory"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := WriteBackendRecord(dir, bt); err != nil {
				t.Fatalf("WriteBackendRecord(%s): %v", bt, err)
			}
			dest := filepath.Join(dir, "memory", BackendRecordFile)
			data, err := os.ReadFile(dest)
			if err != nil {
				t.Fatalf("backend.md missing: %v", err)
			}
			if len(data) == 0 {
				t.Error("backend.md is empty")
			}
			// Must not contain hardcoded secrets.
			if strings.Contains(string(data), "AKIA") {
				t.Error("backend.md appears to contain AWS credentials")
			}
			// Must record the type line and the HCL block.
			if !strings.Contains(string(data), "- Type: "+bt) {
				t.Errorf("backend.md missing type line for %q", bt)
			}
			if !strings.Contains(string(data), `backend "`+bt+`"`) {
				t.Errorf("backend.md does not contain backend %q block", bt)
			}

			// Second call must be a no-op (preserve user edits).
			sentinel := []byte("# user-edited\n")
			if err := os.WriteFile(dest, sentinel, 0o644); err != nil {
				t.Fatal(err)
			}
			if err := WriteBackendRecord(dir, bt); err != nil {
				t.Fatalf("WriteBackendRecord(second call): %v", err)
			}
			got, err := os.ReadFile(dest)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != string(sentinel) {
				t.Error("second WriteBackendRecord overwrote existing file")
			}
		})
	}
}

func TestWriteBackendRecordUnknown(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "memory"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteBackendRecord(dir, "bogus"); err == nil {
		t.Error("expected error for unknown backend type, got nil")
	}
}

func TestScaffoldBackendCreated(t *testing.T) {
	tmp := t.TempDir()
	orig, _ := os.Getwd()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(orig) //nolint:errcheck

	agents := []Agent{KnownAgents["claude"]}
	if _, err := Scaffold("proj", skills.Commands, agents); err != nil {
		t.Fatalf("Scaffold: %v", err)
	}
	// WriteBackendRecord is called by the CLI, not Scaffold itself — but the
	// memory/ dir must exist so it can be written into.
	if err := WriteBackendRecord("proj", "s3"); err != nil {
		t.Fatalf("WriteBackendRecord after Scaffold: %v", err)
	}
	if _, err := os.Stat(filepath.Join("proj", "memory", BackendRecordFile)); err != nil {
		t.Error("backend.md missing after WriteBackendRecord")
	}
}

func TestWriteCatalogueFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "memory"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := WriteCatalogueFile(dir, skills.Commands); err != nil {
		t.Fatalf("WriteCatalogueFile: %v", err)
	}
	dest := filepath.Join(dir, "memory", CatalogueFile)
	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("catalogue file missing after write: %v", err)
	}
	if len(data) == 0 {
		t.Error("catalogue file is empty")
	}

	// Write a sentinel value; second call must not overwrite it.
	sentinel := []byte("# user-edited\n")
	if err := os.WriteFile(dest, sentinel, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteCatalogueFile(dir, skills.Commands); err != nil {
		t.Fatalf("WriteCatalogueFile(second call): %v", err)
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(sentinel) {
		t.Errorf("second WriteCatalogueFile overwrote existing file: got %q", got)
	}
}

func TestApplyCataloguePresence(t *testing.T) {
	catalogue := filepath.Join("memory", CatalogueFile)

	t.Run("fresh", func(t *testing.T) {
		tmp := t.TempDir()
		orig, _ := os.Getwd()
		if err := os.Chdir(tmp); err != nil {
			t.Fatal(err)
		}
		defer os.Chdir(orig) //nolint:errcheck
		if _, err := Scaffold("proj", skills.Commands, []Agent{KnownAgents["claude"]}); err != nil {
			t.Fatalf("Scaffold: %v", err)
		}
		if _, err := os.Stat(filepath.Join("proj", catalogue)); err != nil {
			t.Errorf("fresh: catalogue file missing")
		}
	})

	t.Run("adopt", func(t *testing.T) {
		dir := t.TempDir()
		if _, err := Apply(dir, ModeAdopt, skills.Commands, []Agent{KnownAgents["claude"]}); err != nil {
			t.Fatalf("Apply(Adopt): %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, catalogue)); err != nil {
			t.Errorf("adopt: catalogue file missing")
		}
	})

	t.Run("adopt-preserves-existing", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, "memory"), 0o755); err != nil {
			t.Fatal(err)
		}
		sentinel := []byte("# user-edited\n")
		if err := os.WriteFile(filepath.Join(dir, catalogue), sentinel, 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Apply(dir, ModeAdopt, skills.Commands, []Agent{KnownAgents["claude"]}); err != nil {
			t.Fatalf("Apply(Adopt): %v", err)
		}
		got, err := os.ReadFile(filepath.Join(dir, catalogue))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(sentinel) {
			t.Errorf("adopt overwrote existing catalogue: got %q", got)
		}
	})

	t.Run("agent-only", func(t *testing.T) {
		dir := t.TempDir()
		for _, d := range []string{"specs", "memory", "terraform"} {
			if err := os.Mkdir(filepath.Join(dir, d), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := Apply(dir, ModeAgentOnly, skills.Commands, []Agent{KnownAgents["claude"]}); err != nil {
			t.Fatalf("Apply(AgentOnly): %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, catalogue)); err == nil {
			t.Error("agent-only: catalogue file must not be written")
		}
	})
}

func TestIsEmptyRemote(t *testing.T) {
	bare := t.TempDir()
	if err := runGit(t, "", "init", "--bare", bare); err != nil {
		t.Skip("git not available:", err)
	}

	empty, err := IsEmptyRemote(bare)
	if err != nil {
		t.Fatalf("IsEmptyRemote on empty repo: %v", err)
	}
	if !empty {
		t.Error("expected empty repo to be detected as empty")
	}

	// Commit something to make it non-empty.
	work := t.TempDir()
	for _, args := range [][]string{
		{"clone", bare, work},
		{"-c", "user.email=test@example.com", "-c", "user.name=Test", "-C", work, "commit", "--allow-empty", "-m", "init"},
		{"-C", work, "push", "origin", "HEAD"},
	} {
		if err := runGit(t, "", args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}

	empty, err = IsEmptyRemote(bare)
	if err != nil {
		t.Fatalf("IsEmptyRemote on non-empty repo: %v", err)
	}
	if empty {
		t.Error("expected non-empty repo to not be detected as empty")
	}
}

func TestSetRemote(t *testing.T) {
	bare := t.TempDir()
	if err := runGit(t, "", "init", "--bare", bare); err != nil {
		t.Skip("git not available:", err)
	}

	// Create a fresh project dir (already git-inited by Scaffold).
	tmp := t.TempDir()
	orig, _ := os.Getwd()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(orig) //nolint:errcheck

	if _, err := Scaffold("proj", skills.Commands, []Agent{KnownAgents["claude"]}); err != nil {
		t.Fatalf("Scaffold: %v", err)
	}

	if err := SetRemote("proj", bare, "main", "feature/setup"); err != nil {
		t.Fatalf("SetRemote: %v", err)
	}

	// Verify remote was added and we are on the working branch.
	out, err := runGitOutput(t, "proj", "remote", "get-url", "origin")
	if err != nil {
		t.Fatalf("git remote get-url: %v", err)
	}
	if strings.TrimSpace(out) != bare {
		t.Errorf("origin = %q, want %q", strings.TrimSpace(out), bare)
	}

	branch, err := runGitOutput(t, "proj", "symbolic-ref", "--short", "HEAD")
	if err != nil {
		t.Fatalf("git symbolic-ref HEAD: %v", err)
	}
	if strings.TrimSpace(branch) != "feature/setup" {
		t.Errorf("HEAD branch = %q, want %q", strings.TrimSpace(branch), "feature/setup")
	}
}

func TestCloneAndBranch(t *testing.T) {
	bare := t.TempDir()
	if err := runGit(t, "", "init", "--bare", bare); err != nil {
		t.Skip("git not available:", err)
	}
	work := t.TempDir()
	for _, args := range [][]string{
		{"clone", bare, work},
		{"-c", "user.email=test@example.com", "-c", "user.name=Test", "-C", work, "commit", "--allow-empty", "-m", "init"},
		{"-C", work, "push", "origin", "HEAD"},
	} {
		if err := runGit(t, "", args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}

	dest := filepath.Join(t.TempDir(), "cloned")
	if err := CloneAndBranch(bare, dest, "feature/setup"); err != nil {
		t.Fatalf("CloneAndBranch: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dest, ".git")); err != nil {
		t.Error("CloneAndBranch: .git directory missing")
	}

	branch, err := runGitOutput(t, dest, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		t.Fatalf("git rev-parse HEAD: %v", err)
	}
	if strings.TrimSpace(branch) != "feature/setup" {
		t.Errorf("HEAD branch = %q, want feature/setup", strings.TrimSpace(branch))
	}
}

// runGit runs a git command, returning an error on failure.
func runGit(t *testing.T, dir string, args ...string) error {
	t.Helper()
	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w", strings.TrimSpace(string(out)), err)
	}
	return nil
}

// runGitOutput runs a git command and returns its stdout.
func runGitOutput(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	out, err := cmd.Output()
	return string(out), err
}
func TestUpdateGeminiReportsCurrentOnRerun(t *testing.T) {
	dir := t.TempDir()
	agents := []Agent{KnownAgents["gemini"]}

	// First install: all files are new → all added, none current.
	r1, err := Update(dir, skills.Commands, agents)
	if err != nil {
		t.Fatalf("first Update(gemini): %v", err)
	}
	if len(r1.Added) == 0 {
		t.Error("first Update(gemini): expected Added to be non-empty")
	}
	if len(r1.Current) != 0 {
		t.Errorf("first Update(gemini): expected Current empty, got %v", r1.Current)
	}

	// Second install: nothing changed → all current, none added or updated.
	r2, err := Update(dir, skills.Commands, agents)
	if err != nil {
		t.Fatalf("second Update(gemini): %v", err)
	}
	if len(r2.Added) != 0 || len(r2.Updated) != 0 {
		t.Errorf("second Update(gemini): expected Added/Updated empty, got added=%v updated=%v", r2.Added, r2.Updated)
	}
	if len(r2.Current) == 0 {
		t.Error("second Update(gemini): expected Current to be non-empty")
	}
}

func TestUpdateReportsChangedAndCurrent(t *testing.T) {
	dir := t.TempDir()
	agents := []Agent{KnownAgents["claude"]}

	// First install: all files are new → all added, none current.
	r1, err := Update(dir, skills.Commands, agents)
	if err != nil {
		t.Fatalf("first Update: %v", err)
	}
	if len(r1.Added) == 0 {
		t.Error("first Update: expected Added to be non-empty")
	}
	if len(r1.Updated) != 0 {
		t.Errorf("first Update: expected Updated empty on first install, got %v", r1.Updated)
	}
	if len(r1.Current) != 0 {
		t.Errorf("first Update: expected Current empty, got %v", r1.Current)
	}

	// Second install: content unchanged → all current, none added or updated.
	r2, err := Update(dir, skills.Commands, agents)
	if err != nil {
		t.Fatalf("second Update: %v", err)
	}
	if len(r2.Added) != 0 || len(r2.Updated) != 0 {
		t.Errorf("second Update: expected Added/Updated empty, got added=%v updated=%v", r2.Added, r2.Updated)
	}
	if len(r2.Current) == 0 {
		t.Error("second Update: expected Current to be non-empty")
	}
}

func TestUpdateReportsModifiedFile(t *testing.T) {
	dir := t.TempDir()
	agents := []Agent{KnownAgents["claude"]}

	// Initial install.
	if _, err := Update(dir, skills.Commands, agents); err != nil {
		t.Fatalf("initial Update: %v", err)
	}

	// Corrupt one on-disk file.
	target := filepath.Join(dir, KnownAgents["claude"].Dir, "sap-iac.govern.md")
	if err := os.WriteFile(target, []byte("# corrupted\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	r, err := Update(dir, skills.Commands, agents)
	if err != nil {
		t.Fatalf("Update after corruption: %v", err)
	}
	found := false
	for _, p := range r.Updated {
		if strings.HasSuffix(p, "sap-iac.govern.md") {
			found = true
		}
	}
	if !found {
		t.Errorf("corrupted file not in Updated: %v", r.Updated)
	}
}

func TestWriteGlobalAccountSubdomain(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "memory"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := WriteGlobalAccountSubdomain(dir, "acme-global"); err != nil {
		t.Fatalf("WriteGlobalAccountSubdomain: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "memory", GlobalAccountFile))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(data), "# Global Account\n\n- Subdomain: acme-global\n"; got != want {
		t.Errorf("global account record = %q, want %q", got, want)
	}

	if err := WriteGlobalAccountSubdomain(dir, ""); err != nil {
		t.Fatalf("WriteGlobalAccountSubdomain(empty): %v", err)
	}
	data, err = os.ReadFile(filepath.Join(dir, "memory", GlobalAccountFile))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "acme-global") {
		t.Error("empty optional input overwrote the configured subdomain")
	}

	emptyDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(emptyDir, "memory"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteGlobalAccountSubdomain(emptyDir, ""); err != nil {
		t.Fatalf("WriteGlobalAccountSubdomain(empty new project): %v", err)
	}
	data, err = os.ReadFile(filepath.Join(emptyDir, "memory", GlobalAccountFile))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(data), "# Global Account\n\n- Subdomain:\n"; got != want {
		t.Errorf("empty global account record = %q, want %q", got, want)
	}
}
