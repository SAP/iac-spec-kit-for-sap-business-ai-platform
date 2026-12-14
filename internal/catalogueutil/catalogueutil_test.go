package catalogueutil_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/SAP/btp-iac-spec-kit/internal/catalogueutil"
)

func TestAppendToCatalogue(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "catalogue.yaml")

	// First append — creates file.
	if err := catalogueutil.AppendToCatalogue(dest, []byte("entry1\n")); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(dest)
	if string(got) != "entry1\n" {
		t.Fatalf("got %q", got)
	}

	// Second append — file already ends with \n, no extra separator added.
	if err := catalogueutil.AppendToCatalogue(dest, []byte("entry2\n")); err != nil {
		t.Fatal(err)
	}
	got, _ = os.ReadFile(dest)
	if string(got) != "entry1\nentry2\n" {
		t.Fatalf("got %q", got)
	}

	// Third append — file does NOT end with \n, separator must be inserted.
	dest2 := filepath.Join(dir, "catalogue2.yaml")
	_ = os.WriteFile(dest2, []byte("entry1"), 0o644)
	if err := catalogueutil.AppendToCatalogue(dest2, []byte("entry2\n")); err != nil {
		t.Fatal(err)
	}
	got, _ = os.ReadFile(dest2)
	if string(got) != "entry1\nentry2\n" {
		t.Fatalf("got %q", got)
	}
}

func TestFindProjectRoot(t *testing.T) {
	// Build a fake project tree: tmpdir/project/ with the sap-iac marker.
	root := t.TempDir()
	proj := filepath.Join(root, "project")
	_ = os.MkdirAll(filepath.Join(proj, "memory"), 0o755)

	// Search from a subdirectory inside the project.
	sub := filepath.Join(proj, "memory")
	found, ok := catalogueutil.FindProjectRoot(sub)
	if !ok {
		t.Fatal("expected to find project root")
	}
	if found != proj {
		t.Fatalf("got %q, want %q", found, proj)
	}

	// Search from outside — should not find root.
	_, ok = catalogueutil.FindProjectRoot(root)
	if ok {
		t.Fatal("expected not to find project root outside project")
	}
}
