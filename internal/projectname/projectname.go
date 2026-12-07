// Package projectname validates and derives sap-iac project names.
package projectname

import (
	"fmt"
	"path"
	"strings"
)

// Valid rejects names with path separators or leading dots to prevent
// directory traversal and hidden-directory confusion.
func Valid(name string) error {
	if strings.ContainsAny(name, `/\`) || strings.HasPrefix(name, ".") {
		return fmt.Errorf("invalid project name %q: must not contain path separators or start with '.'", name)
	}
	return nil
}

// FromURL derives a local directory name from a remote URL by taking the last
// path segment and stripping a trailing ".git" suffix.
func FromURL(rawURL string) (string, error) {
	url := strings.TrimRight(strings.TrimSpace(rawURL), "/")
	name := path.Base(strings.TrimSuffix(url, ".git"))
	if name == "" || name == "." || name == "/" {
		return "", fmt.Errorf("cannot derive project name from URL %q", rawURL)
	}
	if err := Valid(name); err != nil {
		return "", fmt.Errorf("name derived from remote URL: %w", err)
	}
	return name, nil
}
