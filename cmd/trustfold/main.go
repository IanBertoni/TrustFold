// Command trustfold: catalog tooling: `validate`, `validate-trials`, `verify`, the read-only
// `list`/`show`/`search` and the Claude Code hook mode.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/IanBertoni/TrustFold/internal/validator"
)

const usage = `usage:
  trustfold validate [dir]           validate catalog entries (default: catalog/tools)
  trustfold validate-trials [dir]    validate sandbox trial files (default: trials) against the catalog
  trustfold list [--json]            list catalog entries
  trustfold show <id> [--json]       print one entry in full
  trustfold search <query> [--json]  find entries by id, name, promise or tags (case-insensitive)
  trustfold verify <id|url>          print a verification block (Scorecard + GitHub API); never writes the catalog
  trustfold hook claude              Claude Code PreToolUse(Write) hook; reads the hook JSON on stdin
  trustfold check-verdicts <base-dir> <head-dir> <author>
                                     CI: every verdict a PR adds, changes or removes is its author's (ADR-0025)

TRUSTFOLD_CATALOG sets the catalog read by validate, list, show, search and verify
(default: catalog/tools in the current directory), so they work from any directory.`

// catalogDir is the catalog the read commands use: TRUSTFOLD_CATALOG, else catalog/tools
// under the current directory. The hook ignores it: it guards this project's own catalog/.
func catalogDir() string {
	if d := os.Getenv("TRUSTFOLD_CATALOG"); d != "" {
		return d
	}
	return filepath.Join("catalog", "tools")
}

func main() {
	args := os.Args[1:]
	switch {
	case len(args) >= 1 && args[0] == "validate":
		dir := catalogDir()
		if len(args) > 1 {
			dir = args[1]
		}
		os.Exit(runValidate(dir))
	case len(args) >= 1 && args[0] == "validate-trials":
		dir := "trials"
		if len(args) > 1 {
			dir = args[1]
		}
		n, errs := validator.ValidateTrialsDir(dir, filepath.Join("catalog", "tools"))
		for _, e := range errs {
			fmt.Fprintln(os.Stderr, e)
		}
		fmt.Printf("%d trial files, %d errors\n", n, len(errs))
		if len(errs) > 0 {
			os.Exit(1)
		}
	case len(args) >= 1 && (args[0] == "list" || args[0] == "show" || args[0] == "search"):
		os.Exit(runRead(args[0], args[1:], catalogDir(), os.Stdout))
	case len(args) == 4 && args[0] == "check-verdicts":
		errs := checkVerdicts(args[1], args[2], args[3])
		for _, e := range errs {
			fmt.Fprintln(os.Stderr, e)
		}
		if len(errs) > 0 {
			os.Exit(1)
		}
		fmt.Println("verdicts: every added, changed or removed verdict matches the PR author")
	case len(args) >= 1 && args[0] == "verify":
		os.Exit(runVerify(args[1:]))
	case len(args) == 2 && args[0] == "hook" && args[1] == "claude":
		if err := runClaudeHook(os.Stdin); err != nil {
			fmt.Fprintln(os.Stderr, "TrustFold validator blocked this write:", err)
			os.Exit(2) // exit 2 = blocking error for PreToolUse
		}
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
}

func runValidate(dir string) int {
	v, err := validator.New()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	n, errs := v.ValidateDir(dir)
	for _, e := range errs {
		fmt.Fprintln(os.Stderr, e)
	}
	fmt.Printf("%d files, %d errors\n", n, len(errs))
	if len(errs) > 0 {
		return 1
	}
	return 0
}

type hookInput struct {
	Cwd       string `json:"cwd"`
	ToolName  string `json:"tool_name"`
	ToolInput struct {
		FilePath string `json:"file_path"`
		Content  string `json:"content"`
	} `json:"tool_input"`
}

// runClaudeHook guards <project>/catalog/ before Write/Edit/MultiEdit run: only a valid,
// whole-entry Write to catalog/tools/<id>.yaml passes. Errors become exit 2 (blocked).
func runClaudeHook(r io.Reader) error {
	var in hookInput
	if err := json.NewDecoder(r).Decode(&in); err != nil {
		return fmt.Errorf("unreadable hook input: %w", err)
	}
	root := os.Getenv("CLAUDE_PROJECT_DIR")
	if root == "" {
		root = in.Cwd
	}
	target := in.ToolInput.FilePath
	// Claude Code's file tools take absolute paths. Anything else is ambiguous: on Windows
	// "\x\catalog\…" (rooted, no drive) and "D:catalog\…" (drive-relative) are not IsAbs,
	// and joining them to the project root would check a different path than the tool writes (D-028).
	if !filepath.IsAbs(target) {
		return fmt.Errorf("file path must be absolute, got %q", target)
	}
	// Both sides go through the same resolution (links, junctions, 8.3 short names);
	// resolving only one of them would let the paths disagree and skip the check.
	rr, rt := resolve(root), resolve(target)
	rel, err := filepath.Rel(rr, rt)
	if err != nil {
		// Not comparable with the project (e.g. another volume, \\?\ prefix): fail closed for anything catalog-like.
		if hasCatalogComponent(target) || insideCatalogByIdentity(rr, rt) {
			return fmt.Errorf("cannot place %s relative to the project; refusing a write to a 'catalog' path", target)
		}
		return nil
	}
	rel = filepath.ToSlash(rel)
	if rel == ".." || strings.HasPrefix(rel, "../") {
		if insideCatalogByIdentity(rr, rt) {
			return errors.New("path reaches catalog/ through an alias; write to catalog/tools/<id>.yaml")
		}
		return nil
	}
	// Windows drops trailing dots/spaces from names and ':' opens NTFS streams, so
	// "catalog./" or "catalog::$INDEX_ALLOCATION/" reach catalog/ while comparing differently (D-027).
	if strings.ContainsRune(rel, ':') {
		return fmt.Errorf("':' is not allowed in project paths (NTFS stream syntax): %s", rel)
	}
	// Case-insensitive: on Windows/macOS "Catalog/" is the same directory as "catalog/".
	lower := strings.ToLower(normalizeComponents(rel))
	if lower != "catalog" && !strings.HasPrefix(lower, "catalog/") && !insideCatalogByIdentity(rr, rt) {
		return nil
	}
	// Only whole-file writes reach the catalog, so the validator always sees the full entry (ADR-0012).
	if in.ToolName != "Write" {
		return fmt.Errorf("%s is not allowed in catalog/: rewrite the whole entry with Write (ADR-0012)", in.ToolName)
	}
	name, ok := strings.CutPrefix(rel, "catalog/tools/") // exact spelling: every alias/variant ends here
	if !ok || strings.Contains(name, "/") || !strings.HasSuffix(name, ".yaml") {
		return errors.New("catalog/ only holds entries at catalog/tools/<id>.yaml, lowercase path (docs/schema.md)")
	}
	v, err := validator.New()
	if err != nil {
		return err
	}
	id, err := v.ValidateEntry(name, []byte(in.ToolInput.Content))
	if err != nil {
		return err
	}
	return validator.CheckUnique(filepath.Dir(target), name, id)
}

// resolve evaluates symlinks on the deepest existing ancestor of p and re-appends
// the part that does not exist yet (a file about to be written, new directories).
func resolve(p string) string {
	p = filepath.Clean(p)
	var rest []string
	for {
		if r, err := filepath.EvalSymlinks(p); err == nil {
			return filepath.Join(append([]string{r}, rest...)...)
		}
		parent := filepath.Dir(p)
		if parent == p {
			return filepath.Join(append([]string{p}, rest...)...)
		}
		rest = append([]string{filepath.Base(p)}, rest...)
		p = parent
	}
}

// normalizeComponents applies Windows name normalization: trailing dots and spaces are dropped.
func normalizeComponents(rel string) string {
	parts := strings.Split(rel, "/")
	for i, c := range parts {
		if c != "." && c != ".." {
			parts[i] = strings.TrimRight(c, ". ")
		}
	}
	return strings.Join(parts, "/")
}

func hasCatalogComponent(p string) bool {
	for _, c := range strings.Split(strings.ToLower(filepath.ToSlash(p)), "/") {
		c, _, _ = strings.Cut(c, ":") // drop NTFS stream suffixes
		if strings.TrimRight(c, ". ") == "catalog" {
			return true
		}
	}
	return false
}

// insideCatalogByIdentity reports whether an existing ancestor of target is the very
// directory <root>/catalog (same file), whatever spelling or alias the path used.
func insideCatalogByIdentity(root, target string) bool {
	cat, err := os.Stat(filepath.Join(root, "catalog"))
	if err != nil {
		return false
	}
	for p := filepath.Dir(target); ; {
		if fi, err := os.Stat(p); err == nil && os.SameFile(fi, cat) {
			return true
		}
		parent := filepath.Dir(p)
		if parent == p {
			return false
		}
		p = parent
	}
}
