package scorecardtrial

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/IanBertoni/TrustFold/internal/validator"
)

var repos = map[string]string{ // fixture -> repo_url
	"IanBertoni_TrustFold":         "https://github.com/IanBertoni/TrustFold",
	"yaml_go-yaml":                 "https://github.com/yaml/go-yaml",
	"modelcontextprotocol_servers": "https://github.com/modelcontextprotocol/servers",
}

func mapFile(t *testing.T, name string) Verification {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "scorecard", name))
	if err != nil {
		t.Fatal(err)
	}
	v, err := Map(raw)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return v
}

// Two runs on the same commit map to the same block; only checked_at (the time of the check) may differ.
func TestMappingIsDeterministic(t *testing.T) {
	for fx := range repos {
		a, b := mapFile(t, fx+".json"), mapFile(t, fx+".run2.json")
		if a.CheckedAt == "" || b.CheckedAt == "" {
			t.Fatalf("%s: empty checked_at", fx)
		}
		a.CheckedAt, b.CheckedAt = "", ""
		ja, _ := json.Marshal(a)
		jb, _ := json.Marshal(b)
		if string(ja) != string(jb) {
			t.Errorf("%s: run1 and run2 map differently:\n%s\n%s", fx, ja, jb)
		}
		t.Logf("%s: commit=%s score=%.1f findings=%d", fx, a.CommitSHA[:12], a.Evidence.Security.Score, len(a.Evidence.Security.Findings))
	}
}

// The mapped block, wrapped in a minimal entry, passes the production validator (schema 0.2.0).
func TestMappedEntryValidates(t *testing.T) {
	v, err := validator.New()
	if err != nil {
		t.Fatal(err)
	}
	for fx, url := range repos {
		ver := mapFile(t, fx+".json")
		vj, _ := json.Marshal(ver)
		id := strings.ToLower(strings.ReplaceAll(fx, "_", "-"))
		// JSON is valid YAML 1.2, so the entry can be built as JSON and fed to the YAML loader.
		entry := `{"schema_version":"0.2.0","id":"` + id + `","name":"` + fx + `","repo_url":"` + url +
			`","kind":"other","added_at":"2026-12-06","source":{"platform":"direct","url":null,"author":null,"seen_at":"2026-12-06"},` +
			`"promise":"Scorecard trial fixture.","verification":` + string(vj) +
			`,"verdict":{"status":"untested","decided_by":null,"decided_at":null,"notes":null}}`
		if _, err := v.ValidateEntry(id+".yaml", []byte(entry)); err != nil {
			t.Errorf("%s: mapped entry invalid: %v", fx, err)
		}
	}
}

func TestRefusesOtherVersionsAndUnknownChecks(t *testing.T) {
	raw, _ := os.ReadFile(filepath.Join("testdata", "scorecard", "yaml_go-yaml.json"))
	if _, err := Map([]byte(strings.Replace(string(raw), `"version":"v5.7.0"`, `"version":"v5.8.0"`, 1))); err == nil {
		t.Error("accepted an unpinned Scorecard version")
	}
	if _, err := Map([]byte(strings.Replace(string(raw), `"name":"Fuzzing"`, `"name":"Brand-New-Check"`, 1))); err == nil {
		t.Error("accepted an unknown check")
	}
}

// Recorded outputs must never contain credentials (GitHub token formats).
func TestFixturesContainNoTokens(t *testing.T) {
	re := regexp.MustCompile(`gh[opsur]_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}`)
	files, _ := filepath.Glob(filepath.Join("testdata", "scorecard", "*.json"))
	if len(files) == 0 {
		t.Fatal("no fixtures")
	}
	for _, f := range files {
		b, _ := os.ReadFile(f)
		if re.Match(b) {
			t.Errorf("%s contains something that looks like a GitHub token", f)
		}
	}
}
