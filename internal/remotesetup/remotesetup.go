// Package remotesetup collects and validates optional remote git configuration
// during sap-iac project initialisation.
package remotesetup

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/SAP/btp-iac-spec-kit/internal/scaffold"
)

// Setup holds the optional remote git configuration collected during init.
type Setup struct {
	URL           string
	DefaultBranch string // only set for empty repos
	WorkingBranch string
	IsExisting    bool // true when the remote already has commits
}

// ValidBranchName verifies that name is accepted by Git as a branch name.
func ValidBranchName(name string) error {
	if name == "" {
		return fmt.Errorf("branch name must not be empty")
	}
	if err := exec.Command("git", "check-ref-format", "--branch", name).Run(); err != nil {
		return fmt.Errorf("invalid branch name %q", name)
	}
	return nil
}

// Collect prompts for remote git setup interactively.
// If prefilledURL is non-empty the URL prompt is skipped.
// Returns a zero Setup when the user opts out.
func Collect(prefilledURL string) (Setup, error) {
	url := prefilledURL
	if url == "" {
		var addRemote bool
		if err := survey.AskOne(&survey.Confirm{
			Message: "Wire up a remote git repository? (optional)",
			Default: false,
		}, &addRemote); err != nil {
			return Setup{}, fmt.Errorf("prompt: %w", err)
		}
		if !addRemote {
			return Setup{}, nil
		}

		if err := survey.AskOne(&survey.Input{
			Message: "Remote repository URL:",
		}, &url, survey.WithValidator(survey.Required)); err != nil {
			return Setup{}, fmt.Errorf("prompt: %w", err)
		}
		url = strings.TrimSpace(url)
	}

	isEmpty, err := scaffold.IsEmptyRemote(url)
	if err != nil {
		return Setup{}, fmt.Errorf("checking remote: %w", err)
	}

	var workingBranch string
	if err := survey.AskOne(&survey.Input{
		Message: "Working branch name:",
		Default: "feature/iac-setup",
	}, &workingBranch, survey.WithValidator(survey.Required)); err != nil {
		return Setup{}, fmt.Errorf("prompt: %w", err)
	}
	workingBranch = strings.TrimSpace(workingBranch)
	if err := ValidBranchName(workingBranch); err != nil {
		return Setup{}, err
	}

	rs := Setup{URL: url, WorkingBranch: workingBranch, IsExisting: !isEmpty}

	if !isEmpty {
		return rs, nil
	}

	// Empty repo: ask for the default branch name.
	var defaultBranch string
	if err := survey.AskOne(&survey.Input{
		Message: "Default branch name:",
		Default: "main",
	}, &defaultBranch, survey.WithValidator(survey.Required)); err != nil {
		return Setup{}, fmt.Errorf("prompt: %w", err)
	}
	rs.DefaultBranch = strings.TrimSpace(defaultBranch)
	if err := ValidBranchName(rs.DefaultBranch); err != nil {
		return Setup{}, err
	}
	return rs, nil
}
