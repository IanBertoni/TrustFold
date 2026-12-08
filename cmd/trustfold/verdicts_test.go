package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckVerdicts(t *testing.T) {
	untested := "verdict: {status: untested, decided_by: null, decided_at: null, notes: null}\n"
	byAna := "verdict: {status: partial, decided_by: ana, decided_at: 2026-12-07, notes: \"CLI tested.\"}\n"
	byAnaFulfilled := "verdict: {status: fulfilled, decided_by: ana, decided_at: 2026-12-08, notes: \"All tested.\"}\n"
	byBob := "verdict: {status: not_fulfilled, decided_by: bob, decided_at: 2026-12-08, notes: \"Failed for me.\"}\n"
	write := func(files map[string]string) string {
		d := t.TempDir()
		for name, body := range files {
			os.WriteFile(filepath.Join(d, name), []byte("id: x\n"+body), 0o644)
		}
		return d
	}
	cases := []struct {
		name       string
		base, head map[string]string
		author     string
		wantErrs   int
	}{
		{"new entry, untested, anyone", nil, map[string]string{"a.yaml": untested}, "bob", 0},
		{"new verdict by its author", map[string]string{"a.yaml": untested}, map[string]string{"a.yaml": byAna}, "ana", 0},
		{"login is case-insensitive", map[string]string{"a.yaml": untested}, map[string]string{"a.yaml": byAna}, "Ana", 0},
		{"new verdict by someone else", map[string]string{"a.yaml": untested}, map[string]string{"a.yaml": byAna}, "bob", 1},
		{"new entry with a verdict by someone else", nil, map[string]string{"a.yaml": byAna}, "bob", 1},
		{"changed verdict by someone else", map[string]string{"a.yaml": byAna}, map[string]string{"a.yaml": byAnaFulfilled}, "bob", 1},
		{"someone else's verdict replaced by one's own", map[string]string{"a.yaml": byAna}, map[string]string{"a.yaml": byBob}, "bob", 1},
		{"own verdict changed by its decider", map[string]string{"a.yaml": byAna}, map[string]string{"a.yaml": byAnaFulfilled}, "ana", 0},
		{"unchanged verdict, other changes by anyone", map[string]string{"a.yaml": byAna}, map[string]string{"a.yaml": byAna}, "bob", 0},
		{"verdict removed by someone else", map[string]string{"a.yaml": byAna}, map[string]string{"a.yaml": untested}, "bob", 1},
		{"verdict removed by its author", map[string]string{"a.yaml": byAna}, map[string]string{"a.yaml": untested}, "ana", 0},
		{"entry with a verdict deleted by someone else", map[string]string{"a.yaml": byAna}, nil, "bob", 1},
		{"no author", nil, map[string]string{"a.yaml": untested}, "", 1},
	}
	for _, c := range cases {
		errs := checkVerdicts(write(c.base), write(c.head), c.author)
		if len(errs) != c.wantErrs {
			t.Errorf("%s: got %d errors %v, want %d", c.name, len(errs), errs, c.wantErrs)
		}
	}
	// A symlink in the PR's catalog is refused instead of followed.
	link := t.TempDir()
	if err := os.Symlink(filepath.Join(realCatalog, "mcp-inspector.yaml"), filepath.Join(link, "a.yaml")); err == nil {
		if errs := checkVerdicts(write(nil), link, "ana"); len(errs) != 1 {
			t.Errorf("symlinked entry: got %v, want 1 error", errs)
		}
	}
	// So is a symlinked catalog directory.
	root := t.TempDir()
	abs, _ := filepath.Abs(realCatalog)
	if err := os.Symlink(abs, filepath.Join(root, "tools")); err == nil {
		if errs := checkVerdicts(write(nil), filepath.Join(root, "tools"), "ana"); len(errs) != 1 {
			t.Errorf("symlinked catalog dir: got %v, want 1 error", errs)
		}
	}
	// The real catalog compared with itself changes nothing, whoever the author is.
	if errs := checkVerdicts(realCatalog, realCatalog, "someone-else"); len(errs) != 0 {
		t.Errorf("unchanged real catalog: %v", errs)
	}
}
