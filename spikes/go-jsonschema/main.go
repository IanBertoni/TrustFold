// Trial (ADR-0006, D-008): throwaway code, not production. Validates catalog
// YAML against catalog.schema.json plus the cross-rules JSON Schema can't express.
package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v4"
)

//go:embed catalog.schema.json
var schemaJSON []byte

func compileSchema() (*jsonschema.Schema, error) {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaJSON))
	if err != nil {
		return nil, err
	}
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft2020)
	c.AssertFormat() // 2020-12 treats format as annotation-only by default
	if err := c.AddResource("catalog.schema.json", doc); err != nil {
		return nil, err
	}
	return c.Compile("catalog.schema.json")
}

// loadYAML parses one YAML document into JSON-compatible values, rejecting
// anchors, aliases, duplicate keys, non-string keys and multiple documents.
func loadYAML(data []byte) (any, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var doc yaml.Node
	if err := dec.Decode(&doc); err != nil {
		return nil, err
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, errors.New("more than one YAML document")
	}
	return convert(&doc)
}

func convert(n *yaml.Node) (any, error) {
	if n.Anchor != "" || n.Kind == yaml.AliasNode {
		return nil, fmt.Errorf("line %d: anchors and aliases are not allowed", n.Line)
	}
	switch n.Kind {
	case yaml.DocumentNode:
		if len(n.Content) != 1 {
			return nil, errors.New("empty document")
		}
		return convert(n.Content[0])
	case yaml.SequenceNode:
		out := make([]any, 0, len(n.Content))
		for _, c := range n.Content {
			v, err := convert(c)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case yaml.MappingNode:
		out := make(map[string]any, len(n.Content)/2)
		for i := 0; i < len(n.Content); i += 2 {
			k := n.Content[i]
			if k.ShortTag() != "!!str" {
				return nil, fmt.Errorf("line %d: non-string key", k.Line)
			}
			if _, dup := out[k.Value]; dup {
				return nil, fmt.Errorf("line %d: duplicate key %q", k.Line, k.Value)
			}
			v, err := convert(n.Content[i+1])
			if err != nil {
				return nil, err
			}
			out[k.Value] = v
		}
		return out, nil
	case yaml.ScalarNode:
		return scalar(n)
	}
	return nil, fmt.Errorf("line %d: unsupported node kind %v", n.Line, n.Kind)
}

func scalar(n *yaml.Node) (any, error) {
	switch n.ShortTag() {
	case "!!str", "!!timestamp": // timestamps stay as text; JSON Schema `format` judges them
		return n.Value, nil
	case "!!null":
		return nil, nil
	case "!!bool":
		return strconv.ParseBool(n.Value)
	case "!!int":
		i, err := strconv.ParseInt(strings.ReplaceAll(n.Value, "_", ""), 0, 64)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", n.Line, err)
		}
		return json.Number(strconv.FormatInt(i, 10)), nil
	case "!!float":
		f, err := strconv.ParseFloat(n.Value, 64)
		if err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
			return nil, fmt.Errorf("line %d: invalid number %q", n.Line, n.Value)
		}
		return json.Number(strconv.FormatFloat(f, 'g', -1, 64)), nil
	}
	return nil, fmt.Errorf("line %d: tag %s not allowed", n.Line, n.ShortTag())
}

// crossRules covers R4 and the per-file half of R5 (uniqueness is per directory).
func crossRules(file string, v any) error {
	m, _ := v.(map[string]any)
	if id, _ := m["id"].(string); id != strings.TrimSuffix(filepath.Base(file), ".yaml") {
		return fmt.Errorf("R5: id %q does not match file name", id)
	}
	ver, _ := m["verification"].(map[string]any)
	ev, _ := ver["evidence"].(map[string]any)
	sec, _ := ev["security"].(map[string]any)
	if eng, ok := sec["engine"].(string); ok {
		engines, _ := ver["engines"].([]any)
		for _, e := range engines {
			if em, _ := e.(map[string]any); em["name"] == eng {
				return nil
			}
		}
		return fmt.Errorf("R4: security.engine %q is not listed in verification.engines", eng)
	}
	return nil
}

func validateFile(sch *jsonschema.Schema, file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	v, err := loadYAML(data)
	if err != nil {
		return fmt.Errorf("yaml: %w", err)
	}
	if err := sch.Validate(v); err != nil {
		return err
	}
	return crossRules(file, v)
}

func validateDir(dir string) (int, []error) {
	sch, err := compileSchema()
	if err != nil {
		return 0, []error{err}
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.yaml"))
	var errs []error
	for _, f := range files {
		if err := validateFile(sch, f); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", filepath.Base(f), err))
		}
	}
	return len(files), errs
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: trial validate <dir> | trial gen <dir> <n>")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "validate":
		n, errs := validateDir(os.Args[2])
		for _, e := range errs {
			fmt.Fprintln(os.Stderr, e)
		}
		fmt.Printf("%d files, %d invalid\n", n, len(errs))
		if len(errs) > 0 {
			os.Exit(1)
		}
	case "gen":
		n, _ := strconv.Atoi(os.Args[3])
		if err := generate(os.Args[2], n); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		os.Exit(2)
	}
}

// generate writes n synthetic valid entries, alternating pending and completed evidence.
func generate(dir string, n int) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("synthetic-tool-%04d", i)
		body := fmt.Sprintf(pendingTmpl, id, i)
		if i%2 == 1 {
			body = fmt.Sprintf(completedTmpl, id, i, i)
		}
		if err := os.WriteFile(filepath.Join(dir, id+".yaml"), []byte(body), 0o644); err != nil {
			return err
		}
	}
	return nil
}

const pendingTmpl = `schema_version: "0.2.0"
id: %s
name: Synthetic Tool %d
repo_url: "https://github.com/IanBertoni/TrustFold"
kind: mcp-server
compatible_agents: [claude-code]
tags: [synthetic]
added_at: 2026-12-06
source:
  platform: youtube
  url: null
  author: null
  seen_at: 2026-12-01
promise: "Synthetic entry for the validator performance trial."
verification:
  status: pending
  checked_at: null
  commit_sha: null
  engines: []
  evidence:
    activity: null
    license: null
    security: null
    quality: null
verdict:
  status: untested
  decided_by: null
  decided_at: null
  notes: null
`

const completedTmpl = `schema_version: "0.2.0"
id: %s
name: Synthetic Tool %d
repo_url: "https://github.com/IanBertoni/TrustFold"
kind: cli
added_at: 2026-12-06
source:
  platform: direct
  url: null
  author: null
  seen_at: 2026-12-01
promise: "Synthetic entry for the validator performance trial."
verification:
  status: completed
  checked_at: 2026-12-06T12:00:00Z
  commit_sha: d9ace59d9ace59d9ace59d9ace59d9ace59d9ace
  engines:
    - {name: ossf-scorecard, version: "synthetic"}
  evidence:
    activity: {last_commit_at: 2026-12-06T10:00:00Z, archived: false, open_issues: %d, contributors_90d: null}
    license: {spdx_id: Apache-2.0, osi_approved: true}
    security:
      score: 7.5
      score_scale: "0-10"
      engine: ossf-scorecard
      findings:
        - {severity: medium, summary: "Pinned-Dependencies: synthetic finding"}
    quality: {has_tests: true, has_ci: true, has_readme: true, latest_release: null}
verdict:
  status: partial
  decided_by: synthetic
  decided_at: 2026-12-06
  notes: "Synthetic verdict for the performance trial."
`
