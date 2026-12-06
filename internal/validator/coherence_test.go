package validator

// Coherence between docs/schema.md (the contract) and catalog.schema.json (ADR-0011).
// Every test fails loudly when its anchor in schema.md is missing.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func schemaMd(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../docs/schema.md")
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

func jsonSchema(t *testing.T) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(SchemaJSON, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// at walks a JSON Schema by keys, e.g. at(s, "properties", "source").
func at(t *testing.T, m map[string]any, keys ...string) map[string]any {
	t.Helper()
	for _, k := range keys {
		next, ok := m[k].(map[string]any)
		if !ok {
			t.Fatalf("JSON Schema has no %q in path %v", k, keys)
		}
		m = next
	}
	return m
}

func anchor(t *testing.T, re *regexp.Regexp, doc, what string) [][]string {
	t.Helper()
	m := re.FindAllStringSubmatch(doc, -1)
	if len(m) == 0 {
		t.Fatalf("anchor not found in schema.md: %s (format changed? update ADR-0011 tests)", what)
	}
	return m
}

func TestSchemaVersionMatches(t *testing.T) {
	m := anchor(t, regexp.MustCompile("\\*\\*Versión del schema:\\*\\* `([0-9.]+)`"), schemaMd(t), "Versión del schema")
	got := at(t, jsonSchema(t), "properties", "schema_version")["const"]
	if got != m[0][1] {
		t.Errorf("schema.md version %s, JSON Schema const %v", m[0][1], got)
	}
}

func TestSchemaMdExampleValidates(t *testing.T) {
	_, after, ok := strings.Cut(schemaMd(t), "## Ejemplo")
	if !ok {
		t.Fatal("anchor not found in schema.md: '## Ejemplo'")
	}
	_, block, ok := strings.Cut(after, "```yaml\n")
	if !ok {
		t.Fatal("anchor not found in schema.md: yaml block under '## Ejemplo'")
	}
	block, _, _ = strings.Cut(block, "```")
	id := regexp.MustCompile(`(?m)^id: (\S+)`).FindStringSubmatch(block)
	if id == nil {
		t.Fatal("example has no id")
	}
	if _, err := mustNew(t).ValidateEntry(id[1]+".yaml", []byte(block)); err != nil {
		t.Errorf("schema.md example must validate: %v", err)
	}
}

// Rule ids (N. **Rk:** and ### Uk:) each need an invalid fixture named <id>-*.yaml.
// Rules without an id are listed by hand.
func TestEveryRuleHasInvalidFixture(t *testing.T) {
	doc := schemaMd(t)
	var prefixes []string
	for _, m := range anchor(t, regexp.MustCompile(`(?m)^\d+\. \*\*(R\d+):\*\*`), doc, "cross rules 'N. **Rk:**'") {
		prefixes = append(prefixes, strings.ToLower(m[1])+"-")
	}
	for _, m := range anchor(t, regexp.MustCompile(`(?m)^### (U\d+):`), doc, "types '### Uk:'") {
		prefixes = append(prefixes, strings.ToLower(m[1])+"-")
	}
	prefixes = append(prefixes, "enum-", "additional-property", "missing-required", "format-date-",
		"format-datetime-", "commit-sha-", "yaml-anchor-", "yaml-duplicate-")
	for _, p := range prefixes {
		if m, _ := filepath.Glob("testdata/invalid/" + p + "*.yaml"); len(m) == 0 {
			t.Errorf("no invalid fixture for rule %q", strings.TrimSuffix(p, "-"))
		}
	}
}

// section returns the text of the "### <heading>" section of schema.md.
func section(t *testing.T, doc, heading string) string {
	t.Helper()
	_, rest, ok := strings.Cut(doc, "\n### "+heading)
	if !ok {
		t.Fatalf("anchor not found in schema.md: '### %s'", heading)
	}
	body, _, _ := strings.Cut(rest, "\n### ")
	body, _, _ = strings.Cut(body, "\n## ")
	return body
}

var fieldRow = regexp.MustCompile("(?m)^\\| `([a-z0-9_]+)` \\|([^|]*)\\|([^|]*)\\|(.*)\\|\\s*$")

type docField struct {
	required bool
	lastCell string
}

// docFields reads the first table of a section; escaped pipes (\|) stay inside their cell.
func docFields(t *testing.T, sec, heading string) map[string]docField {
	t.Helper()
	var table []string
	for _, line := range strings.Split(sec, "\n") {
		if strings.HasPrefix(line, "|") {
			table = append(table, strings.ReplaceAll(line, `\|`, "¦"))
		} else if len(table) > 0 {
			break
		}
	}
	out := map[string]docField{}
	for _, m := range anchor(t, fieldRow, strings.Join(table, "\n"), "field table in '"+heading+"'") {
		out[m[1]] = docField{required: strings.TrimSpace(m[3]) == "sí", lastCell: m[4]}
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// objectAlt returns the object alternative of a {"oneOf": [null, object]} schema.
func objectAlt(t *testing.T, m map[string]any) map[string]any {
	t.Helper()
	alts, _ := m["oneOf"].([]any)
	for _, a := range alts {
		if obj, _ := a.(map[string]any); obj["type"] == "object" {
			return obj
		}
	}
	t.Fatalf("no object alternative in %v", m)
	return nil
}

// tables maps each field table of schema.md to the JSON Schema object it describes.
func tables(t *testing.T, js map[string]any) []struct {
	heading string
	obj     map[string]any
} {
	ev := func(name string) map[string]any {
		return objectAlt(t, at(t, js, "$defs", "evidence", "properties", name))
	}
	return []struct {
		heading string
		obj     map[string]any
	}{
		{"Raíz", js},
		{"`source`", at(t, js, "properties", "source")},
		{"`verification`", at(t, js, "$defs", "verification")},
		{"`verification.evidence`", at(t, js, "$defs", "evidence")},
		{"`verification.evidence.activity`", ev("activity")},
		{"`verification.evidence.license`", ev("license")},
		{"`verification.evidence.security`", ev("security")},
		{"`verification.evidence.security.findings[]`", at(t, ev("security"), "properties", "findings", "items")},
		{"`verification.evidence.quality`", ev("quality")},
		{"`verdict`", at(t, js, "$defs", "verdict")},
	}
}

func TestFieldTablesMatchSchema(t *testing.T) {
	doc, js := schemaMd(t), jsonSchema(t)
	for _, tb := range tables(t, js) {
		obj := tb.obj
		fields := docFields(t, section(t, doc, tb.heading), tb.heading)
		props := at(t, obj, "properties")
		if got, want := sortedKeys(props), sortedKeys(fields); strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("%s: JSON Schema properties %v, schema.md fields %v", tb.heading, got, want)
		}
		var wantReq []string
		for name, f := range fields {
			if f.required {
				wantReq = append(wantReq, name)
			}
		}
		var gotReq []string
		req, _ := obj["required"].([]any) // objects with only optional fields have no "required"
		for _, r := range req {
			gotReq = append(gotReq, r.(string))
		}
		sort.Strings(wantReq)
		sort.Strings(gotReq)
		if strings.Join(gotReq, ",") != strings.Join(wantReq, ",") {
			t.Errorf("%s: JSON Schema required %v, schema.md 'sí' %v", tb.heading, gotReq, wantReq)
		}
	}
}

var backticked = regexp.MustCompile("`([a-z0-9_-]+)`")

func enumOf(t *testing.T, m map[string]any) []string {
	t.Helper()
	raw, ok := m["enum"].([]any)
	if !ok {
		t.Fatalf("no enum in %v", m)
	}
	var out []string
	for _, v := range raw {
		out = append(out, v.(string))
	}
	sort.Strings(out)
	return out
}

func TestEnumsMatchSchema(t *testing.T) {
	doc, js := schemaMd(t), jsonSchema(t)
	cases := []struct {
		heading, field string
		schema         map[string]any
	}{
		{"Raíz", "kind", at(t, js, "properties", "kind")},
		{"`source`", "platform", at(t, js, "properties", "source", "properties", "platform")},
		{"`verification`", "status", at(t, js, "$defs", "verification", "properties", "status")},
		{"`verdict`", "status", at(t, js, "$defs", "verdict", "properties", "status")},
		{"`verification.evidence.security.findings[]`", "severity", at(t,
			objectAlt(t, at(t, js, "$defs", "evidence", "properties", "security")),
			"properties", "findings", "items", "properties", "severity")},
	}
	for _, c := range cases {
		f, ok := docFields(t, section(t, doc, c.heading), c.heading)[c.field]
		if !ok {
			t.Fatalf("anchor not found in schema.md: field `%s` in '%s'", c.field, c.heading)
		}
		var want []string
		for _, m := range backticked.FindAllStringSubmatch(f.lastCell, -1) {
			want = append(want, m[1])
		}
		sort.Strings(want)
		if got := enumOf(t, c.schema); strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("%s.%s: JSON Schema enum %v, schema.md %v", c.heading, c.field, got, want)
		}
	}
}
