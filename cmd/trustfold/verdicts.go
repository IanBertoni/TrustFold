package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/IanBertoni/TrustFold/internal/validator"
)

// verdictsIn maps each entry file name in dir to its verdict block (nil if the file has none).
func verdictsIn(dir string) (map[string]map[string]any, error) {
	// A symlinked catalog/tools (or catalog) would make the check read another directory
	// than the one the PR really changes: both must be real directories.
	for _, d := range []string{dir, filepath.Dir(dir)} {
		if fi, err := os.Lstat(d); err != nil || !fi.IsDir() {
			return nil, fmt.Errorf("%s: not a real directory", d)
		}
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		return nil, err
	}
	out := map[string]map[string]any{}
	for _, f := range files {
		// The PR's catalog is untrusted data: a symlink could make the check read runner files.
		if fi, err := os.Lstat(f); err != nil || !fi.Mode().IsRegular() {
			return nil, fmt.Errorf("%s: not a regular file", filepath.Base(f))
		}
		raw, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		doc, err := validator.LoadYAML(raw)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(f), err)
		}
		m, _ := doc.(map[string]any)
		v, _ := m["verdict"].(map[string]any)
		out[filepath.Base(f)] = v
	}
	return out, nil
}

// checkVerdicts enforces ADR-0025 on a pull request: comparing the catalog before (base) and
// after (head), only the person who decided a verdict may change or remove it (replacing it
// with one's own included), and every verdict the PR adds or changes must name the PR author
// in decided_by. GitHub logins are case-insensitive. Unchanged verdicts are not checked.
func checkVerdicts(baseDir, headDir, author string) []error {
	if author == "" {
		return []error{fmt.Errorf("no PR author given")}
	}
	base, err := verdictsIn(baseDir)
	if err != nil {
		return []error{fmt.Errorf("base: %w", err)}
	}
	head, err := verdictsIn(headDir)
	if err != nil {
		return []error{fmt.Errorf("head: %w", err)}
	}
	decidedBy := func(v map[string]any) string { s, _ := v["decided_by"].(string); return s }
	isVerdict := func(v map[string]any) bool { return v != nil && v["status"] != "untested" }
	var errs []error
	for name, after := range head {
		before, existed := base[name]
		if existed && reflect.DeepEqual(before, after) {
			continue
		}
		if isVerdict(before) && !strings.EqualFold(decidedBy(before), author) {
			errs = append(errs, fmt.Errorf("%s: changes or removes the verdict of %q, but the PR author is %q: only its decider may (ADR-0025)", name, decidedBy(before), author))
		} else if isVerdict(after) && !strings.EqualFold(decidedBy(after), author) {
			errs = append(errs, fmt.Errorf("%s: the verdict names decided_by %q, but the PR author is %q: the person who decides opens the PR (ADR-0025)", name, decidedBy(after), author))
		}
	}
	for name, before := range base {
		if _, kept := head[name]; !kept && isVerdict(before) && !strings.EqualFold(decidedBy(before), author) {
			errs = append(errs, fmt.Errorf("%s: deletes an entry with the verdict of %q, but the PR author is %q (ADR-0025)", name, decidedBy(before), author))
		}
	}
	return errs
}
