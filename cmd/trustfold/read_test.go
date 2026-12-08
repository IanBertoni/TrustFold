package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// realCatalog is the committed catalog: these tests run against its real entries.
const realCatalog = "../../catalog/tools"

func run(t *testing.T, dir, cmd string, args ...string) (string, int) {
	t.Helper()
	var out bytes.Buffer
	code := runRead(cmd, args, dir, &out)
	return out.String(), code
}

func TestList(t *testing.T) {
	out, code := run(t, realCatalog, "list")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	for _, want := range []string{"ID", "VERDICT", "github-mcp-server", "mcp-inspector", "MCP Inspector", "direct", "completed"} {
		if !strings.Contains(out, want) {
			t.Errorf("list output lacks %q:\n%s", want, out)
		}
	}
	entries, _ := loadCatalog(realCatalog)
	if n := strings.Count(out, "\n"); n != len(entries)+1 {
		t.Errorf("want header + %d lines, got %d lines:\n%s", len(entries), n, out)
	}
}

func TestListJSON(t *testing.T) {
	out, code := run(t, realCatalog, "list", "--json")
	var rows []row
	if code != 0 || json.Unmarshal([]byte(out), &rows) != nil {
		t.Fatalf("exit %d, unparseable:\n%s", code, out)
	}
	entries, _ := loadCatalog(realCatalog)
	if len(rows) != len(entries) {
		t.Fatalf("want %d rows, got %+v", len(entries), rows)
	}
	got := map[string]row{}
	for i, r := range rows {
		got[r.ID] = r
		// The verdict is catalog data that people change: compare it with the entry, not a literal.
		if r.VerdictStatus == "" || r.VerdictStatus != str(entries[i].doc, "verdict", "status") {
			t.Errorf("row %d verdict %q does not match its entry", i, r.VerdictStatus)
		}
	}
	for _, w := range []row{
		{"github-mcp-server", "GitHub MCP Server", "direct", "completed", got["github-mcp-server"].VerdictStatus},
		{"mcp-inspector", "MCP Inspector", "direct", "completed", got["mcp-inspector"].VerdictStatus},
	} {
		if got[w.ID] != w {
			t.Errorf("got %+v, want %+v", got[w.ID], w)
		}
	}
	again, _ := run(t, realCatalog, "list", "--json")
	if again != out {
		t.Error("--json output is not stable across runs")
	}
}

func TestShow(t *testing.T) {
	for _, id := range []string{"mcp-inspector", "github-mcp-server"} {
		out, code := run(t, realCatalog, "show", id)
		raw, _ := os.ReadFile(filepath.Join(realCatalog, id+".yaml"))
		if code != 0 || out != string(raw) {
			t.Errorf("show %s: exit %d, output differs from the entry file", id, code)
		}
		out, code = run(t, realCatalog, "show", id, "--json")
		var doc map[string]any
		if code != 0 || json.Unmarshal([]byte(out), &doc) != nil {
			t.Fatalf("show %s --json: exit %d, unparseable", id, code)
		}
		v, _ := doc["verification"].(map[string]any)
		d, _ := doc["verdict"].(map[string]any)
		if doc["id"] != id || v["status"] != "completed" || v["evidence"] == nil || d["status"] == nil {
			t.Errorf("show %s --json lacks the full entry: %v", id, doc)
		}
	}
	if _, code := run(t, realCatalog, "show", "../../go"); code != 1 {
		t.Errorf("show of a path-like id: exit %d, want 1", code)
	}
}

func TestSearch(t *testing.T) {
	cases := []struct{ q, want string }{
		{"INSPECTOR", "mcp-inspector"},             // id/name, case-insensitive
		{"github mcp server", "github-mcp-server"}, // name
		{"interfaz web", "mcp-inspector"},          // promise
		{"testing", "mcp-inspector"},               // tag
	}
	for _, c := range cases {
		out, code := run(t, realCatalog, "search", c.q, "--json")
		var rows []row
		if code != 0 || json.Unmarshal([]byte(out), &rows) != nil || len(rows) != 1 || rows[0].ID != c.want {
			t.Errorf("search %q: exit %d, got %s", c.q, code, out)
		}
	}
	if out, _ := run(t, realCatalog, "search", "no-such-thing-xyz", "--json"); strings.TrimSpace(out) != "[]" {
		t.Errorf("no match should be [], got %s", out)
	}
	entries, _ := loadCatalog(realCatalog) // every entry is tagged mcp
	if out, _ := run(t, realCatalog, "search", "mcp"); !strings.Contains(out, "ID") || strings.Count(out, "\n") != len(entries)+1 {
		t.Errorf("tabular search for mcp:\n%s", out)
	}
}

func TestReadUsageAndInvalidCatalog(t *testing.T) {
	if _, code := run(t, realCatalog, "show"); code != 2 {
		t.Errorf("show without id: exit %d, want 2", code)
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "bad.yaml"), []byte("id: bad\n"), 0o644)
	if _, code := run(t, dir, "list"); code != 1 {
		t.Errorf("invalid catalog: exit %d, want 1", code)
	}
}

// TestReadOnly runs every subcommand and checks the catalog bytes and mtimes are unchanged.
func TestReadOnly(t *testing.T) {
	snap := func() string {
		var b strings.Builder
		files, _ := filepath.Glob(filepath.Join(realCatalog, "*"))
		for _, f := range files {
			fi, _ := os.Stat(f)
			data, _ := os.ReadFile(f)
			b.WriteString(f + fi.ModTime().String() + string(data))
		}
		return b.String()
	}
	before := snap()
	run(t, realCatalog, "list")
	run(t, realCatalog, "list", "--json")
	run(t, realCatalog, "show", "mcp-inspector")
	run(t, realCatalog, "show", "github-mcp-server", "--json")
	run(t, realCatalog, "search", "mcp")
	if snap() != before {
		t.Error("a read command changed catalog/")
	}
}

// TestCatalogFromAnyDirectory: with TRUSTFOLD_CATALOG set, the read commands work outside the repo.
func TestCatalogFromAnyDirectory(t *testing.T) {
	abs, _ := filepath.Abs(realCatalog)
	t.Setenv("TRUSTFOLD_CATALOG", abs)
	t.Chdir(t.TempDir())
	if out, code := run(t, catalogDir(), "list"); code != 0 || !strings.Contains(out, "mcp-inspector") {
		t.Errorf("list from another directory: exit %d\n%s", code, out)
	}
	t.Setenv("TRUSTFOLD_CATALOG", "")
	if d := catalogDir(); d != filepath.Join("catalog", "tools") {
		t.Errorf("default catalog dir = %q", d)
	}
}
