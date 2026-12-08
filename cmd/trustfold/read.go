package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/IanBertoni/TrustFold/internal/validator"
)

// entry is one catalog file: the parsed document plus its raw bytes for `show`.
type entry struct {
	doc map[string]any
	raw []byte
}

// row is the stable summary shape of `list` and `search`, in text and in --json.
type row struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	SourcePlatform     string `json:"source_platform"`
	VerificationStatus string `json:"verification_status"`
	VerdictStatus      string `json:"verdict_status"`
}

// loadCatalog reads every *.yaml in dir, sorted by file name. Read commands only show
// entries that pass the same validation as the hook: an invalid catalog is an error, not output.
func loadCatalog(dir string) ([]entry, error) {
	v, err := validator.New()
	if err != nil {
		return nil, err
	}
	if n, errs := v.ValidateDir(dir); len(errs) > 0 {
		return nil, fmt.Errorf("catalog %s is invalid (%d files): %w", dir, n, errs[0])
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		return nil, err
	}
	var out []entry
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		doc, err := validator.LoadYAML(raw)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(f), err)
		}
		out = append(out, entry{doc.(map[string]any), raw})
	}
	return out, nil
}

func str(m map[string]any, keys ...string) string {
	for _, k := range keys[:len(keys)-1] {
		m, _ = m[k].(map[string]any)
	}
	s, _ := m[keys[len(keys)-1]].(string)
	return s
}

func toRow(e entry) row {
	return row{str(e.doc, "id"), str(e.doc, "name"), str(e.doc, "source", "platform"), str(e.doc, "verification", "status"), str(e.doc, "verdict", "status")}
}

// matches is a case-insensitive substring match on id, name, promise and tags.
func matches(e entry, q string) bool {
	q = strings.ToLower(q)
	fields := []string{str(e.doc, "id"), str(e.doc, "name"), str(e.doc, "promise")}
	tags, _ := e.doc["tags"].([]any)
	for _, t := range tags {
		s, _ := t.(string)
		fields = append(fields, s)
	}
	return slices.ContainsFunc(fields, func(f string) bool { return strings.Contains(strings.ToLower(f), q) })
}

// runRead implements list, show and search. It only reads the catalog.
func runRead(cmd string, args []string, dir string, w io.Writer) int {
	asJSON := slices.Contains(args, "--json")
	args = slices.DeleteFunc(slices.Clone(args), func(a string) bool { return a == "--json" })
	want := map[string]int{"list": 0, "show": 1, "search": 1}[cmd]
	if len(args) != want {
		fmt.Fprintf(os.Stderr, "usage: trustfold %s%s [--json]\n", cmd, map[string]string{"list": "", "show": " <id>", "search": " <query>"}[cmd])
		return 2
	}
	entries, err := loadCatalog(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if cmd == "show" {
		// Look the id up among loaded entries instead of building a path from user input.
		i := slices.IndexFunc(entries, func(e entry) bool { return str(e.doc, "id") == args[0] })
		if i < 0 {
			fmt.Fprintf(os.Stderr, "no catalog entry %q\n", args[0])
			return 1
		}
		if asJSON {
			return writeJSON(w, entries[i].doc)
		}
		w.Write(entries[i].raw)
		return 0
	}
	rows := []row{}
	for _, e := range entries {
		if cmd == "list" || matches(e, args[0]) {
			rows = append(rows, toRow(e))
		}
	}
	if asJSON {
		return writeJSON(w, rows)
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tNAME\tSOURCE\tVERIFICATION\tVERDICT")
	for _, r := range rows {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", r.ID, r.Name, r.SourcePlatform, r.VerificationStatus, r.VerdictStatus)
	}
	tw.Flush()
	return 0
}

func writeJSON(w io.Writer, v any) int {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}
