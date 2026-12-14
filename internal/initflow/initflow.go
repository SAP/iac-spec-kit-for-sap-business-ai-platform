// Package initflow resolves the user's intent during sap-iac init.
package initflow

import (
	"fmt"
	"os"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/SAP/btp-iac-spec-kit/internal/projectname"
	"github.com/SAP/btp-iac-spec-kit/internal/scaffold"
)

// Intent holds the resolved decision before any scaffold work runs.
type Intent struct {
	Dir         string
	Mode        scaffold.Mode
	RemoteURL   string // non-empty when URL was collected during fresh interactive flow
	RemoteAsked bool   // true when the remote question was already presented interactively
}

// ResolveExistingDir returns the appropriate intent for a directory that already exists.
func ResolveExistingDir(dir string) Intent {
	if scaffold.IsProject(dir) {
		return Intent{Dir: dir, Mode: scaffold.ModeAgentOnly}
	}
	return Intent{Dir: dir, Mode: scaffold.ModeAdopt}
}

// Resolve determines what to do based on the optional name arg.
// When name is provided the interactive menu is skipped.
// When name is absent the three-option menu is shown.
func Resolve(name string) (Intent, error) {
	if name != "" {
		if err := projectname.Valid(name); err != nil {
			return Intent{}, err
		}
		if _, err := os.Stat(name); err == nil {
			return ResolveExistingDir(name), nil
		}
		return Intent{Dir: name, Mode: scaffold.ModeFresh}, nil
	}

	const (
		optFresh     = "Create a new project"
		optAdopt     = "Use existing directory (I already have Terraform files here)"
		optAgentOnly = "Add / update AI agent in current project"
	)

	var choice string
	if err := survey.AskOne(&survey.Select{
		Message: "What do you want to do?",
		Options: []string{optFresh, optAdopt, optAgentOnly},
	}, &choice); err != nil {
		return Intent{}, fmt.Errorf("prompt: %w", err)
	}

	switch choice {
	case optFresh:
		var wantRemote bool
		if err := survey.AskOne(&survey.Confirm{
			Message: "Wire up a remote git repository? (optional)",
			Default: false,
		}, &wantRemote); err != nil {
			return Intent{}, fmt.Errorf("prompt: %w", err)
		}
		if wantRemote {
			var remoteURL string
			if err := survey.AskOne(&survey.Input{
				Message: "Remote repository URL:",
			}, &remoteURL, survey.WithValidator(survey.Required)); err != nil {
				return Intent{}, fmt.Errorf("prompt: %w", err)
			}
			remoteURL = strings.TrimSpace(remoteURL)
			name, err := projectname.FromURL(remoteURL)
			if err != nil {
				return Intent{}, err
			}
			return Intent{Dir: name, Mode: scaffold.ModeFresh, RemoteURL: remoteURL, RemoteAsked: true}, nil
		}
		var projectName string
		if err := survey.AskOne(
			&survey.Input{Message: "Project name:"},
			&projectName,
			survey.WithValidator(survey.Required),
			survey.WithValidator(func(val any) error {
				return projectname.Valid(fmt.Sprintf("%v", val))
			}),
		); err != nil {
			return Intent{}, fmt.Errorf("prompt: %w", err)
		}
		return Intent{Dir: projectName, Mode: scaffold.ModeFresh, RemoteAsked: true}, nil

	case optAdopt:
		cwd, err := os.Getwd()
		if err != nil {
			return Intent{}, fmt.Errorf("getwd: %w", err)
		}
		return ResolveExistingDir(cwd), nil

	default: // optAgentOnly
		cwd, err := os.Getwd()
		if err != nil {
			return Intent{}, fmt.Errorf("getwd: %w", err)
		}
		return Intent{Dir: cwd, Mode: scaffold.ModeAgentOnly}, nil
	}
}
