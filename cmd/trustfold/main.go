// Command trustfold: catalog tooling. Phase 1 only implements `validate` and the
// Claude Code hook mode; list/show/search come later (progress.md).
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
  trustfold validate [dir]   validate catalog entries (default: catalog/tools)
  trustfold hook claude      Claude Code PreToolUse(Write) hook; reads the hook JSON on stdin`

func main() {
	args := os.Args[1:]
	switch {
	case len(args) >= 1 && args[0] == "validate":
		dir := filepath.Join("catalog", "tools")
		if len(args) > 1 {
			dir = args[1]
		}
		os.Exit(runValidate(dir))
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
	ToolInput struct {
		FilePath string `json:"file_path"`
		Content  string `json:"content"`
	} `json:"tool_input"`
}

// runClaudeHook validates a Write whose target is inside <project>/catalog/ before it happens.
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
	if !filepath.IsAbs(target) {
		target = filepath.Join(root, target)
	}
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return nil // different volume: cannot be inside the project's catalog/
	}
	rel = filepath.ToSlash(rel)
	if !strings.HasPrefix(rel, "catalog/") {
		return nil
	}
	name, ok := strings.CutPrefix(rel, "catalog/tools/")
	if !ok || strings.Contains(name, "/") || !strings.HasSuffix(name, ".yaml") {
		return errors.New("catalog/ only holds entries at catalog/tools/<id>.yaml (docs/schema.md)")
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
