package eval

import (
	"os"
	"path/filepath"
	"testing"
)

// Throwaway validation of testing/brownfield-evals.json against the real
// Load() + fixture() materialization. Deleted after use.
func TestBrownfieldScratch(t *testing.T) {
	s, err := Load(filepath.Join("..", "..", "testing", "brownfield-evals.json"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, c := range s.Evals {
		_, root, err := fixture(c)
		if err != nil {
			t.Fatalf("fixture case %d %q: %v", c.ID, c.Name, err)
		}
		_ = os.RemoveAll(root)
	}
	t.Logf("loaded %d cases, all fixtures materialized", len(s.Evals))
}
