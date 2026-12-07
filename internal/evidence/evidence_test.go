package evidence

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IanBertoni/TrustFold/internal/validator"
	"go.yaml.in/yaml/v4"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "scorecard", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// --- mapping (ADR-0013) ------------------------------------------------------

func TestThresholdRule(t *testing.T) {
	for _, c := range []struct {
		risk  string
		score int
		want  bool
	}{
		{"critical", 9, true}, {"high", 9, true}, {"high", 10, false}, {"high", -1, false},
		{"medium", 4, true}, {"medium", 5, false}, {"low", 0, true}, {"low", 9, false}, {"low", -1, false},
	} {
		if got := isFinding(c.risk, c.score); got != c.want {
			t.Errorf("isFinding(%s, %d) = %v, want %v", c.risk, c.score, got, c.want)
		}
	}
}

// Counts computed from the real trial outputs when choosing the rule (ADR-0013 table, option 3).
func TestFindingsOnRecordedOutputs(t *testing.T) {
	for fx, want := range map[string]int{"IanBertoni_TrustFold": 10, "yaml_go-yaml": 4, "modelcontextprotocol_servers": 7} {
		a, err := mapScorecard(fixture(t, fx+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if got := len(a.Security.Findings); got != want {
			t.Errorf("%s: %d findings, want %d", fx, got, want)
		}
		b, err := mapScorecard(fixture(t, fx+".run2.json"))
		if err != nil {
			t.Fatal(err)
		}
		a.CheckedAt, b.CheckedAt = "", "" // the time of the check is the only expected difference
		ja, _ := json.Marshal(a)
		jb, _ := json.Marshal(b)
		if string(ja) != string(jb) {
			t.Errorf("%s: two runs on the same commit map differently", fx)
		}
	}
}

func TestSummaryKeepsScorecardTextVerbatim(t *testing.T) {
	a, _ := mapScorecard(fixture(t, "yaml_go-yaml.json"))
	want := "Branch-Protection (risk high, score 8/10): branch protection is not maximal on development and all release branches"
	for _, f := range a.Security.Findings {
		if f.Summary == want && f.Severity == "high" {
			return
		}
	}
	t.Errorf("finding %q not found in %+v", want, a.Security.Findings)
}

func TestRefusals(t *testing.T) {
	raw := string(fixture(t, "yaml_go-yaml.json"))
	for name, mutated := range map[string]string{
		"other version": strings.Replace(raw, `"version":"v5.7.0"`, `"version":"v5.8.0"`, 1),
		"unknown check": strings.Replace(raw, `"name":"Fuzzing"`, `"name":"Brand-New-Check"`, 1),
		"token in output": strings.Replace(raw, `no binaries found in the repo`,
			`ghp_`+strings.Repeat("A", 36), 1),
	} {
		if mutated == raw {
			t.Fatalf("%s: mutation did not apply", name)
		}
		if _, err := mapScorecard([]byte(mutated)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestFixturesContainNoTokens(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join("testdata", "scorecard", "*.json"))
	if len(files) == 0 {
		t.Fatal("no fixtures")
	}
	for _, f := range files {
		b, _ := os.ReadFile(f)
		if tokenLike.Match(b) {
			t.Errorf("%s contains something that looks like a GitHub token", f)
		}
	}
}

func TestLocalScorecardRejectsUnpinnedBinary(t *testing.T) {
	fake := filepath.Join(t.TempDir(), "scorecard")
	os.WriteFile(fake, []byte("not scorecard"), 0o755)
	if _, err := LocalScorecard(fake); err == nil {
		t.Error("an executable with the wrong hash was accepted")
	}
}

// --- verify orchestration with fakes ----------------------------------------------

const goYamlSHA = "f553014c12f64e7d9a052885e004f2e80fa3eba2" // commit in yaml_go-yaml.json

func fakeGitHub(t *testing.T, remaining int, broken bool) *GitHub {
	t.Helper()
	mux := http.NewServeMux()
	reply := func(path string, code int, body string) {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			if broken && path != "/rate_limit" {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.WriteHeader(code)
			fmt.Fprint(w, body)
		})
	}
	reply("/rate_limit", 200, fmt.Sprintf(`{"resources":{"core":{"remaining":%d,"reset":1796590000}}}`, remaining))
	reply("/repos/yaml/go-yaml", 200, `{"archived":false,"default_branch":"main","license":{"spdx_id":"Apache-2.0"}}`)
	reply("/repos/yaml/go-yaml/commits/main", 200, `{"sha":"`+goYamlSHA+`","commit":{"committer":{"date":"2026-12-01T10:00:00-03:00"}}}`)
	reply("/search/issues", 200, `{"total_count":12}`)
	reply("/repos/yaml/go-yaml/readme", 200, `{}`)
	reply("/repos/yaml/go-yaml/contents/.github/workflows", 200, `[]`)
	reply("/repos/yaml/go-yaml/releases/latest", 404, `{}`)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return &GitHub{BaseURL: srv.URL, Token: "test-token"}
}

func verifier(gh *GitHub, run ScorecardRunner) *Verifier {
	return &Verifier{GitHub: gh, Scorecard: run, Timeout: 200 * time.Millisecond,
		Now: func() time.Time { return time.Date(2026, 12, 6, 21, 0, 0, 0, time.UTC) }}
}

func returns(b []byte, err error) ScorecardRunner {
	return func(context.Context, string, string) ([]byte, error) { return b, err }
}

// mustValidate wraps the block in a minimal entry and runs the production validator on it.
func mustValidate(t *testing.T, ver *Verification) {
	t.Helper()
	entry := map[string]any{
		"schema_version": "0.3.0", "id": "go-yaml", "name": "go-yaml",
		"repo_url": "https://github.com/yaml/go-yaml", "kind": "library", "added_at": "2026-12-06",
		"source":       map[string]any{"platform": "direct", "url": nil, "author": nil, "seen_at": "2026-12-06"},
		"promise":      "YAML support for Go.",
		"verification": ver,
		"verdict":      map[string]any{"status": "untested", "decided_by": nil, "decided_at": nil, "notes": nil},
	}
	b, err := yaml.Marshal(entry)
	if err != nil {
		t.Fatal(err)
	}
	v, err := validator.New()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.ValidateEntry("go-yaml.yaml", b); err != nil {
		t.Errorf("block does not validate: %v\n%s", err, b)
	}
}

func TestVerifyCompleted(t *testing.T) {
	ver, err := verifier(fakeGitHub(t, 4000, false), returns(fixture(t, "yaml_go-yaml.json"), nil)).
		Verify(context.Background(), "https://github.com/yaml/go-yaml")
	if err != nil || ver.Status != "completed" {
		t.Fatalf("status=%v err=%v", ver, err)
	}
	if ver.CheckedAt != "2026-12-06T20:37:38Z" || ver.CommitSHA != goYamlSHA || len(ver.Engines) != 3 {
		t.Errorf("unexpected block: %+v", ver)
	}
	if ver.Evidence.Activity.OpenIssues != 12 || ver.Evidence.License.SPDX != "Apache-2.0" || ver.Evidence.Quality.LatestRelease != nil {
		t.Errorf("GitHub facts not mapped: %+v", ver.Evidence)
	}
	mustValidate(t, ver)
}

// Degradation (ADR-0008): Scorecard problems give a `failed` block with no security data;
// it still validates, so it can never carry a positive verdict (R1) and never invents data.
func TestVerifyDegradesToFailed(t *testing.T) {
	raw := string(fixture(t, "yaml_go-yaml.json"))
	slow := func(ctx context.Context, _, _ string) ([]byte, error) { <-ctx.Done(); return nil, ctx.Err() }
	for name, run := range map[string]ScorecardRunner{
		"scorecard error":   returns(nil, errors.New("exit status 1")),
		"scorecard timeout": slow,
		"other version":     returns([]byte(strings.Replace(raw, `"version":"v5.7.0"`, `"version":"v5.8.0"`, 1)), nil),
		"unknown check":     returns([]byte(strings.Replace(raw, `"name":"Fuzzing"`, `"name":"New-Check"`, 1)), nil),
		"commit moved":      returns([]byte(strings.Replace(raw, goYamlSHA, strings.Repeat("a", 40), 1)), nil),
	} {
		ver, err := verifier(fakeGitHub(t, 4000, false), run).Verify(context.Background(), "https://github.com/yaml/go-yaml")
		if err == nil || ver == nil || ver.Status != "failed" || ver.Evidence.Security != nil {
			t.Errorf("%s: want failed block without security, got %+v (err %v)", name, ver, err)
			continue
		}
		if ver.CheckedAt != "2026-12-06T21:00:00Z" || len(ver.Engines) != 1 {
			t.Errorf("%s: %+v", name, ver)
		}
		mustValidate(t, ver)
	}
}

func TestVerifyNoEvidence(t *testing.T) {
	ok := returns(fixture(t, "yaml_go-yaml.json"), nil)
	for name, c := range map[string]struct {
		gh  *GitHub
		url string
	}{
		"rate limit too low": {fakeGitHub(t, MinRateBudget-1, false), "https://github.com/yaml/go-yaml"},
		"GitHub API broken":  {fakeGitHub(t, 4000, true), "https://github.com/yaml/go-yaml"},
		"non-GitHub host":    {fakeGitHub(t, 4000, false), "https://gitlab.com/yaml/go-yaml"},
	} {
		ver, err := verifier(c.gh, ok).Verify(context.Background(), c.url)
		if ver != nil || !errors.Is(err, ErrNoEvidence) {
			t.Errorf("%s: want no block and ErrNoEvidence, got %+v, %v", name, ver, err)
		}
	}
}
