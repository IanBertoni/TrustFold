package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func mustSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	sch, err := compileSchema()
	if err != nil {
		t.Fatalf("schema does not compile: %v", err)
	}
	return sch
}

func TestValidFixtures(t *testing.T) {
	sch := mustSchema(t)
	files, _ := filepath.Glob("testdata/valid/*.yaml")
	if len(files) == 0 {
		t.Fatal("no valid fixtures")
	}
	for _, f := range files {
		if err := validateFile(sch, f); err != nil {
			t.Errorf("%s should be valid: %v", filepath.Base(f), err)
		}
	}
}

func expected(t *testing.T, file string) string {
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	line, _ := bufio.NewReader(f).ReadString('\n')
	exp, ok := strings.CutPrefix(strings.TrimSpace(line), "# expect: ")
	if !ok {
		t.Fatalf("%s: missing '# expect:' header", file)
	}
	return exp
}

func TestInvalidFixtures(t *testing.T) {
	sch := mustSchema(t)
	files, _ := filepath.Glob("testdata/invalid/*.yaml")
	for _, f := range files {
		exp := expected(t, f)
		err := validateFile(sch, f)
		switch {
		case err == nil:
			t.Errorf("%s should be invalid (%s)", filepath.Base(f), exp)
		case !strings.Contains(err.Error(), exp):
			t.Errorf("%s failed for the wrong reason: want %q in:\n%v", filepath.Base(f), exp, err)
		}
	}
}

// Every rule in docs/schema.md needs at least one invalid fixture (D-014 point 4).
func TestRuleCoverage(t *testing.T) {
	for _, prefix := range []string{
		"r1-", "r2-", "r3-", "r4-", "r5-", "r6-",
		"enum-", "additional-property", "missing-required", "format-date-", "format-datetime-",
		"commit-sha-", "yaml-anchor-", "yaml-duplicate-",
		"url-placeholder-", "url-reserved-", "url-source-",
	} {
		if m, _ := filepath.Glob("testdata/invalid/" + prefix + "*.yaml"); len(m) == 0 {
			t.Errorf("no invalid fixture for rule %q", prefix)
		}
	}
}

// The example in docs/schema.md is extracted, not copied, so a doc change is caught (D-014 point 2).
func TestSchemaMdExample(t *testing.T) {
	doc, err := os.ReadFile("../../docs/schema.md")
	if err != nil {
		t.Fatal(err)
	}
	_, after, ok := strings.Cut(string(doc), "## Ejemplo")
	if !ok {
		t.Fatal("no '## Ejemplo' section in schema.md")
	}
	_, block, _ := strings.Cut(after, "```yaml\n")
	block, _, _ = strings.Cut(block, "```")
	id := ""
	for _, line := range strings.Split(block, "\n") {
		if v, ok := strings.CutPrefix(line, "id: "); ok {
			id = strings.TrimSpace(v)
		}
	}
	file := filepath.Join(t.TempDir(), id+".yaml") // R5: file name follows the example's id
	if err := os.WriteFile(file, []byte(block), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := validateFile(mustSchema(t), file); err != nil {
		t.Errorf("schema.md example must validate: %v", err)
	}
}

// Control: without AssertFormat, 2020-12 accepts any string as a date.
func TestControlFormatIsAnnotationByDefault(t *testing.T) {
	for _, assert := range []bool{false, true} {
		c := jsonschema.NewCompiler()
		c.DefaultDraft(jsonschema.Draft2020)
		if assert {
			c.AssertFormat()
		}
		if err := c.AddResource("d.json", map[string]any{"type": "string", "format": "date"}); err != nil {
			t.Fatal(err)
		}
		sch := c.MustCompile("d.json")
		accepted := sch.Validate("ayer") == nil
		if accepted == assert {
			t.Errorf("AssertFormat=%v: 'ayer' accepted=%v", assert, accepted)
		}
	}
}
