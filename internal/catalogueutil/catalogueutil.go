// Package catalogueutil provides helpers for locating and updating the
// sap-iac service-params catalogue file.
package catalogueutil

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/SAP/btp-iac-spec-kit/internal/scaffold"
)

// FindProjectRoot walks up from dir looking for a sap-iac project root.
func FindProjectRoot(dir string) (string, bool) {
	for {
		if scaffold.IsProject(dir) {
			return dir, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}

// AppendToCatalogue appends data to dest, inserting a newline separator when
// the file is non-empty and does not already end with one.
func AppendToCatalogue(dest string, data []byte) (retErr error) {
	f, err := os.OpenFile(dest, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return fmt.Errorf("open catalogue: %w", err)
	}
	defer func() {
		if err := f.Close(); err != nil && retErr == nil {
			retErr = fmt.Errorf("close catalogue: %w", err)
		}
	}()
	if fi, err := f.Stat(); err == nil && fi.Size() > 0 {
		buf := make([]byte, 1)
		if _, err := f.ReadAt(buf, fi.Size()-1); err == nil && buf[0] != '\n' {
			if _, err := f.Seek(0, 2); err != nil {
				return fmt.Errorf("seek catalogue: %w", err)
			}
			if _, err := f.Write([]byte("\n")); err != nil {
				return fmt.Errorf("write separator: %w", err)
			}
		}
	}
	if _, err := f.Seek(0, 2); err != nil {
		return fmt.Errorf("seek catalogue: %w", err)
	}
	if _, err := f.Write(data); err != nil {
		return fmt.Errorf("append to catalogue: %w", err)
	}
	return nil
}
