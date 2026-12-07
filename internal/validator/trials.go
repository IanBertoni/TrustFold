package validator

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// Sandbox trial files (docs/trials.md, ADR-0021): trials/<tool-id>/definition.json and
// trials/<tool-id>/<YYYY-MM-DD>-<n>.json records, checked against trial.schema.json and
// the cross rules T1–T4 below, plus R7 (no credentials, also in captured tool output).

//go:embed trial.schema.json
var trialSchemaJSON []byte

var recordName = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-\d+\.json$`)

type trialSchemas struct{ def, rec *jsonschema.Schema }

func newTrialSchemas() (*trialSchemas, error) {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(trialSchemaJSON))
	if err != nil {
		return nil, err
	}
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft2020)
	c.AssertFormat()
	if err := c.AddResource("trial.schema.json", doc); err != nil {
		return nil, err
	}
	def, err := c.Compile("trial.schema.json#/$defs/definition")
	if err != nil {
		return nil, err
	}
	rec, err := c.Compile("trial.schema.json#/$defs/record")
	if err != nil {
		return nil, err
	}
	return &trialSchemas{def, rec}, nil
}

// ValidateTrialsDir validates every tool directory in trialsDir against the trial contract and
// the catalog in catalogDir. A missing trialsDir has no trials. It returns the number of JSON files.
func ValidateTrialsDir(trialsDir, catalogDir string) (int, []error) {
	s, err := newTrialSchemas()
	if err != nil {
		return 0, []error{err}
	}
	tools, err := os.ReadDir(trialsDir)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, []error{err}
	}
	n := 0
	var errs []error
	for _, t := range tools {
		if !t.IsDir() {
			errs = append(errs, fmt.Errorf("%s: only tool directories belong in %s", t.Name(), trialsDir))
			continue
		}
		k, e := s.validateTool(filepath.Join(trialsDir, t.Name()), t.Name(), catalogDir)
		n += k
		errs = append(errs, e...)
	}
	return n, errs
}

func (s *trialSchemas) validateTool(dir, id, catalogDir string) (int, []error) {
	fail := func(format string, a ...any) []error { return []error{fmt.Errorf(id+": "+format, a...)} }
	// T1: the directory is a catalog id.
	entryData, err := os.ReadFile(filepath.Join(catalogDir, id+".yaml"))
	if err != nil {
		return 0, fail("T1: no catalog entry %q", id)
	}
	entryDoc, err := LoadYAML(entryData)
	if err != nil {
		return 0, fail("T1: catalog entry: %v", err)
	}
	entry, _ := entryDoc.(map[string]any)
	ver, _ := entry["verification"].(map[string]any)

	defData, err := os.ReadFile(filepath.Join(dir, "definition.json"))
	if err != nil {
		return 0, fail("missing definition.json")
	}
	def, err := s.check(s.def, "definition.json", defData)
	if err != nil {
		return 1, fail("%v", err)
	}
	// T1 + T2: the definition is about this entry, at the commit its evidence describes.
	if def["tool_id"] != id {
		return 1, fail("T1: definition.json tool_id %q is not the directory name", def["tool_id"])
	}
	if def["repo_url"] != entry["repo_url"] || def["commit_sha"] != ver["commit_sha"] {
		return 1, fail("T2: definition repo_url/commit_sha differ from the catalog entry's repo_url/verification.commit_sha")
	}

	files, _ := os.ReadDir(dir)
	sort.Slice(files, func(i, j int) bool { return files[i].Name() < files[j].Name() })
	n := 1
	var errs []error
	for _, f := range files {
		name := f.Name()
		if name == "definition.json" || filepath.Ext(name) != ".json" {
			continue // helper files (e.g. a test server the definition mounts) are allowed
		}
		n++
		// T4: every other JSON file is a record with a dated name.
		if !recordName.MatchString(name) {
			errs = append(errs, fmt.Errorf("%s/%s: T4: records are named <YYYY-MM-DD>-<n>.json", id, name))
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			errs = append(errs, err)
			continue
		}
		rec, err := s.check(s.rec, name, data)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", id, err))
			continue
		}
		// T3: a record belongs to this tool and repository.
		if rec["tool_id"] != id || rec["repo_url"] != def["repo_url"] {
			errs = append(errs, fmt.Errorf("%s/%s: T3: record tool_id/repo_url do not match the definition", id, name))
		}
	}
	return n, errs
}

// check validates one JSON file against a schema and R7, returning it as a map.
func (s *trialSchemas) check(sc *jsonschema.Schema, name string, data []byte) (map[string]any, error) {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%s: invalid JSON: %w", name, err)
	}
	if err := sc.Validate(doc); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if err := r7("", doc); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	m, _ := doc.(map[string]any)
	return m, nil
}
