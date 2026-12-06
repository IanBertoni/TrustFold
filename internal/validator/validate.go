// Package validator validates TrustFold catalog entries against docs/schema.md.
// catalog.schema.json covers U1, R1–R3 and R6; R4 and R5 are code (D-017).
// Coherence with schema.md is enforced by coherence_test.go (ADR-0011).
package validator

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

//go:embed catalog.schema.json
var SchemaJSON []byte

type Validator struct{ schema *jsonschema.Schema }

func New() (*Validator, error) {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(SchemaJSON))
	if err != nil {
		return nil, err
	}
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft2020)
	c.AssertFormat() // 2020-12 treats format as annotation-only by default
	if err := c.AddResource("catalog.schema.json", doc); err != nil {
		return nil, err
	}
	s, err := c.Compile("catalog.schema.json")
	if err != nil {
		return nil, err
	}
	return &Validator{schema: s}, nil
}

// ValidateEntry checks one entry as if stored under fileName (base name, for R5).
// It returns the entry's id whenever it could be read, even if validation failed.
func (v *Validator) ValidateEntry(fileName string, data []byte) (string, error) {
	doc, err := LoadYAML(data)
	if err != nil {
		return "", fmt.Errorf("yaml: %w", err)
	}
	m, _ := doc.(map[string]any)
	id, _ := m["id"].(string)
	if err := v.schema.Validate(doc); err != nil {
		return id, err
	}
	if want := strings.TrimSuffix(fileName, ".yaml"); id != want {
		return id, fmt.Errorf("R5: id %q does not match file name %q", id, fileName)
	}
	return id, r4(m)
}

// r4: verification.evidence.security.engine, if present, is listed in verification.engines.
func r4(m map[string]any) error {
	ver, _ := m["verification"].(map[string]any)
	ev, _ := ver["evidence"].(map[string]any)
	sec, _ := ev["security"].(map[string]any)
	eng, ok := sec["engine"].(string)
	if !ok {
		return nil
	}
	engines, _ := ver["engines"].([]any)
	for _, e := range engines {
		if em, _ := e.(map[string]any); em["name"] == eng {
			return nil
		}
	}
	return fmt.Errorf("R4: security.engine %q is not listed in verification.engines", eng)
}

// ValidateDir validates every *.yaml in dir plus the catalog-wide half of R5 (unique ids).
// A missing dir is an empty catalog.
func (v *Validator) ValidateDir(dir string) (int, []error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		return 0, []error{err}
	}
	var errs []error
	owners := map[string][]string{}
	for _, f := range files {
		name := filepath.Base(f)
		data, err := os.ReadFile(f)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		id, err := v.ValidateEntry(name, data)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", name, err))
		}
		if id != "" {
			owners[id] = append(owners[id], name)
		}
	}
	var dups []error
	for id, names := range owners {
		if len(names) > 1 {
			sort.Strings(names)
			dups = append(dups, fmt.Errorf("R5: id %q is not unique: %s", id, strings.Join(names, ", ")))
		}
	}
	sort.Slice(dups, func(i, j int) bool { return dups[i].Error() < dups[j].Error() })
	return len(files), append(errs, dups...)
}

// CheckUnique fails if id is already used by a *.yaml in dir other than fileName
// (used when validating a candidate entry before it is written).
func CheckUnique(dir, fileName, id string) error {
	files, _ := filepath.Glob(filepath.Join(dir, "*.yaml"))
	for _, f := range files {
		if strings.EqualFold(filepath.Base(f), fileName) {
			continue
		}
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		if doc, err := LoadYAML(data); err == nil {
			if m, _ := doc.(map[string]any); m["id"] == id {
				return fmt.Errorf("R5: id %q is already used by %s", id, filepath.Base(f))
			}
		}
	}
	return nil
}
