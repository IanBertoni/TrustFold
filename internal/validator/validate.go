// Package validator validates TrustFold catalog entries against docs/schema.md.
// catalog.schema.json covers U1, R1–R3 and R6; R4, R5 and R7 are code (D-017, ADR-0022).
// Coherence with schema.md is enforced by coherence_test.go (ADR-0011).
package validator

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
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
	if err := r4(m); err != nil {
		return id, err
	}
	return id, r7("", doc)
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

// secretKinds are the credential formats R7 rejects, named as in schema.md (coherence_test.go
// compares the names). Only unambiguous prefixes/structures: entropy checks misfire on prose.
var secretKinds = []struct {
	name string
	re   *regexp.Regexp
}{
	{"github-token", regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{36,}`)},
	{"github-pat", regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{22,}`)},
	{"aws-access-key", regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`)},
	{"anthropic-key", regexp.MustCompile(`\bsk-ant-[A-Za-z0-9_-]{20,}`)},
	{"openai-key", regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}`)},
	{"slack-token", regexp.MustCompile(`\bxox[abposr]-[A-Za-z0-9-]{10,}`)},
	{"google-api-key", regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}`)},
	{"gitlab-pat", regexp.MustCompile(`\bglpat-[A-Za-z0-9_-]{20,}`)},
	{"npm-token", regexp.MustCompile(`\bnpm_[A-Za-z0-9]{36}`)},
	{"private-key", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)},
	{"jwt", regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}`)},
	{"url-credentials", regexp.MustCompile(`[A-Za-z][A-Za-z0-9+.-]*://[^/\s:@]+:[^/\s@]+@`)},
}

// r7: no string anywhere in the entry holds a recognizable credential. The error names the
// field and the kind but never the value, so the secret is not copied into hook or CI logs.
func r7(path string, v any) error {
	switch x := v.(type) {
	case string:
		for _, k := range secretKinds {
			if k.re.MatchString(x) {
				return fmt.Errorf("R7: %s contains a credential (%s); remove it, never commit secrets", path, k.name)
			}
		}
	case map[string]any:
		for _, key := range sortedKeys(x) {
			if err := r7(strings.TrimPrefix(path+"."+key, "."), x[key]); err != nil {
				return err
			}
		}
	case []any:
		for i, e := range x {
			if err := r7(fmt.Sprintf("%s[%d]", path, i), e); err != nil {
				return err
			}
		}
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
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
