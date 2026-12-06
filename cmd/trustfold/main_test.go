package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// exampleEntry is the valid example from docs/schema.md (id: trustfold).
func exampleEntry(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../docs/schema.md")
	if err != nil {
		t.Fatal(err)
	}
	_, after, _ := strings.Cut(strings.ReplaceAll(string(b), "\r\n", "\n"), "## Ejemplo")
	_, block, _ := strings.Cut(after, "```yaml\n")
	block, _, _ = strings.Cut(block, "```")
	if !regexp.MustCompile(`(?m)^id: trustfold$`).MatchString(block) {
		t.Fatal("schema.md example is no longer id: trustfold; update this test")
	}
	return block
}

func hook(t *testing.T, root, tool, path, content string) error {
	t.Helper()
	in := map[string]any{"tool_name": tool, "cwd": root, "tool_input": map[string]any{"file_path": path, "content": content}}
	b, _ := json.Marshal(in)
	t.Setenv("CLAUDE_PROJECT_DIR", root)
	return runClaudeHook(strings.NewReader(string(b)))
}

func TestClaudeHook(t *testing.T) {
	root := t.TempDir()
	good := exampleEntry(t)
	bad := strings.Replace(good, "https://github.com/IanBertoni/TrustFold", "https://github.com/<owner>/<repo>", 1)
	j := func(p ...string) string { return filepath.Join(append([]string{root}, p...)...) }
	cases := []struct {
		name, tool, path, content string
		blocked                   bool
	}{
		{"valid entry", "Write", j("catalog", "tools", "trustfold.yaml"), good, false},
		{"placeholder URL", "Write", j("catalog", "tools", "trustfold.yaml"), bad, true},
		{"relative path", "Write", "catalog/tools/trustfold.yaml", bad, true},
		{"case variant Catalog/", "Write", j("Catalog", "tools", "trustfold.yaml"), good, true},
		{"case variant tools/", "Write", j("catalog", "TOOLS", "trustfold.yaml"), good, true},
		{"stray file in catalog/", "Write", j("catalog", "README.md"), "hi", true},
		{"nested dir", "Write", j("catalog", "tools", "x", "trustfold.yaml"), good, true},
		{"partial Edit in catalog", "Edit", j("catalog", "tools", "trustfold.yaml"), "", true},
		{"MultiEdit in catalog", "MultiEdit", j("catalog", "tools", "trustfold.yaml"), "", true},
		{"dot-dot into catalog", "Write", j("docs", "..", "catalog", "tools", "trustfold.yaml"), bad, true},
		{"outside catalog", "Write", j("docs", "notes.md"), "catalog/tools <owner>", false},
		{"Edit outside catalog", "Edit", j("docs", "notes.md"), "", false},
		{"dir named catalog elsewhere", "Write", j("internal", "catalog", "x.go"), "package x", false},
		{"outside project", "Write", filepath.Join(filepath.Dir(root), "elsewhere.txt"), "x", false},
	}
	if runtime.GOOS == "windows" {
		cases = append(cases,
			struct {
				name, tool, path, content string
				blocked                   bool
			}{"other volume with catalog", "Write", `Z:\x\catalog\tools\trustfold.yaml`, good, true},
			struct {
				name, tool, path, content string
				blocked                   bool
			}{"other volume, unrelated", "Write", `Z:\x\notes.txt`, "x", false},
			struct {
				name, tool, path, content string
				blocked                   bool
			}{"rooted without drive into catalog", "Write", strings.TrimPrefix(j("catalog", "tools", "trustfold.yaml"), filepath.VolumeName(root)), bad, true},
			struct {
				name, tool, path, content string
				blocked                   bool
			}{"drive-relative into catalog", "Write", filepath.VolumeName(root) + `catalog\tools\trustfold.yaml`, bad, true},
		)
	}
	for _, c := range cases {
		err := hook(t, root, c.tool, c.path, c.content)
		if blocked := err != nil; blocked != c.blocked {
			t.Errorf("%s: blocked=%v want %v (err: %v)", c.name, blocked, c.blocked, err)
		}
	}
}

// Windows path aliases that reach catalog/ while spelling it differently (D-027).
// Run with and without an existing catalog/ so both the string and the identity checks are exercised.
func TestClaudeHookWindowsAliases(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows-only path semantics")
	}
	good := exampleEntry(t)
	bad := strings.Replace(good, "https://github.com/IanBertoni/TrustFold", "https://github.com/<owner>/<repo>", 1)
	for _, existing := range []bool{false, true} {
		root := t.TempDir()
		if existing {
			if err := os.MkdirAll(filepath.Join(root, "catalog", "tools"), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		for _, p := range []string{
			root + `\catalog.\tools\trustfold.yaml`,
			root + `\catalog \tools\trustfold.yaml`,
			root + `\catalog. .\tools\trustfold.yaml`,
			root + `\catalog\tools.\trustfold.yaml`,
			root + `\catalog::$INDEX_ALLOCATION\tools\trustfold.yaml`,
			root + `\catalog\tools\trustfold.yaml:stream`,
			`\\?\` + root + `\catalog.\tools\trustfold.yaml`,
			`\\?\` + root + `\catalog\tools\trustfold.yaml`,
		} {
			// The property: invalid content never reaches catalog/ through any alias. (Valid content
			// may pass when the alias resolves to the canonical catalog/tools path: same file, validated.)
			if err := hook(t, root, "Write", p, bad); err == nil {
				t.Errorf("catalog exists=%v: invalid entry via %s was not blocked", existing, p)
			}
		}
		if err := hook(t, root, "Write", root+`\catalog\tools\trustfold.yaml`, good); err != nil {
			t.Errorf("catalog exists=%v: exact valid path blocked: %v", existing, err)
		}
	}
}
