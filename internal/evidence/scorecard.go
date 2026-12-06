// Package evidence produces the `verification` block of docs/schema.md from
// OpenSSF Scorecard (pinned) and the GitHub REST API (ADR-0008, ADR-0013).
// It never writes the catalog: callers print the block; writes go through Write + hook (ADR-0012).
package evidence

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
)

// ScorecardVersion is the only Scorecard release this mapping understands (ADR-0008).
const ScorecardVersion = "v5.7.0"

// MappingVersion identifies the threshold rule and risk table (ADR-0013). Changing either
// bumps it, and D-015 then requires re-verifying the whole catalog.
const MappingVersion = "1"

// binarySHA256 pins the Scorecard v5.7.0 executable per platform: computed from the release
// tarballs after verifying them against the release's scorecard_checksums.txt (D-031).
var binarySHA256 = map[string]string{
	"windows/amd64": "e7373c59662395a2390f0934cb351bd9b29b04bb7901fd74b8aca1311d28cdf6",
	"windows/arm64": "3867c206d16f9df29b09367a1e0e09b02ace512255a621ab719ea330332b3d84",
	"linux/amd64":   "9b2868dec1ca9f9c32fda97caeb7f3aba28bc74c1f982bd222f16749fe4b9211",
	"linux/arm64":   "69d55bb217095449f9de544ba40871cb145c68d0ead2ee36791f9c3b2e7c9ac0",
	"darwin/amd64":  "2d1703748b8403470a97ff59f3eaefdea7bb6664fdf8920ec2ea97abeb5bbe73",
	"darwin/arm64":  "db2928f13b02368c23bf534fce0e0ee4098dc262a4353aea0412aa58cf4e2d7e",
}

// riskByCheck: `risk:` of each check in Scorecard v5.7.0 docs/checks/internal/checks.yaml
// (https://raw.githubusercontent.com/ossf/scorecard/v5.7.0/docs/checks/internal/checks.yaml).
// Lowercased, these are exactly the schema's severity enum.
var riskByCheck = map[string]string{
	"Binary-Artifacts": "high", "Branch-Protection": "high", "CI-Tests": "low",
	"CII-Best-Practices": "low", "Code-Review": "high", "Contributors": "low",
	"Dangerous-Workflow": "critical", "Dependency-Update-Tool": "high", "Fuzzing": "medium",
	"License": "low", "Maintained": "high", "Packaging": "medium", "Pinned-Dependencies": "medium",
	"SAST": "medium", "SBOM": "medium", "Security-Policy": "medium", "Signed-Releases": "high",
	"Token-Permissions": "high", "Vulnerabilities": "high", "Webhooks": "critical",
}

var severityRank = map[string]int{"critical": 0, "high": 1, "medium": 2, "low": 3}

// isFinding is the ADR-0013 rule: Critical/High below 10, Medium/Low below 5; -1 is inconclusive.
func isFinding(risk string, score int) bool {
	if score < 0 {
		return false
	}
	if risk == "critical" || risk == "high" {
		return score < 10
	}
	return score < 5
}

var tokenLike = regexp.MustCompile(`gh[opsur]_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}`)

type scorecardReport struct {
	Date      string `json:"date"`
	Repo      struct{ Name, Commit string }
	Scorecard struct{ Version, Commit string }
	Score     float64 `json:"score"`
	Checks    []struct {
		Name   string `json:"name"`
		Score  int    `json:"score"`
		Reason string `json:"reason"`
	} `json:"checks"`
}

// scorecardResult is the mapped part of a Scorecard report.
type scorecardResult struct {
	Commit    string
	CheckedAt string
	Security  Security
}

// mapScorecard converts one report. It refuses unpinned versions, unknown checks and
// token-like content, and ignores `details` (their order varies between runs, D-029).
func mapScorecard(raw []byte) (scorecardResult, error) {
	var res scorecardResult
	if tokenLike.Match(raw) {
		return res, errors.New("scorecard output contains something that looks like a GitHub token; refusing it")
	}
	var r scorecardReport
	if err := json.Unmarshal(raw, &r); err != nil {
		return res, fmt.Errorf("scorecard output: %w", err)
	}
	if r.Scorecard.Version != ScorecardVersion {
		return res, fmt.Errorf("scorecard %q is not the pinned %s", r.Scorecard.Version, ScorecardVersion)
	}
	t, err := time.Parse(time.RFC3339, r.Date)
	if err != nil {
		return res, fmt.Errorf("scorecard date: %w", err)
	}
	res.Commit = r.Repo.Commit
	res.CheckedAt = t.UTC().Format(time.RFC3339) // schema.md: ISO 8601 UTC
	res.Security = Security{Score: r.Score, ScoreScale: "0-10", Engine: "ossf-scorecard", Findings: []Finding{}}
	for _, c := range r.Checks {
		risk, ok := riskByCheck[c.Name]
		if !ok {
			return res, fmt.Errorf("unknown check %q for scorecard %s: update the risk table (ADR-0013)", c.Name, ScorecardVersion)
		}
		if isFinding(risk, c.Score) {
			res.Security.Findings = append(res.Security.Findings, Finding{
				Severity: risk,
				Summary:  fmt.Sprintf("%s (risk %s, score %d/10): %s", c.Name, risk, c.Score, c.Reason),
			})
		}
	}
	sort.Slice(res.Security.Findings, func(i, j int) bool {
		a, b := res.Security.Findings[i], res.Security.Findings[j]
		if severityRank[a.Severity] != severityRank[b.Severity] {
			return severityRank[a.Severity] < severityRank[b.Severity]
		}
		return a.Summary < b.Summary
	})
	return res, nil
}

// ScorecardRunner runs Scorecard for a github.com/<owner>/<repo> and returns its JSON output.
type ScorecardRunner func(ctx context.Context, repo, token string) ([]byte, error)

// LocalScorecard returns a runner for the executable at path, after checking its SHA-256
// against the pinned hash for this platform. An unknown platform or hash fails closed.
func LocalScorecard(path string) (ScorecardRunner, error) {
	want, ok := binarySHA256[runtime.GOOS+"/"+runtime.GOARCH]
	if !ok {
		return nil, fmt.Errorf("no pinned Scorecard %s hash for %s/%s", ScorecardVersion, runtime.GOOS, runtime.GOARCH)
	}
	got, err := fileSHA256(path)
	if err != nil {
		return nil, err
	}
	if got != want {
		return nil, fmt.Errorf("%s is not Scorecard %s for this platform (sha256 %s, want %s)", path, ScorecardVersion, got, want)
	}
	return func(ctx context.Context, repo, token string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, path, "--repo="+repo, "--format=json", "--show-details")
		cmd.Env = append(os.Environ(), "GITHUB_AUTH_TOKEN="+token)
		var stderr strings.Builder
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if ctx.Err() != nil {
			return nil, fmt.Errorf("scorecard timed out: %w", ctx.Err())
		}
		if err != nil {
			msg := strings.TrimSpace(stderr.String())
			if len(msg) > 300 {
				msg = msg[len(msg)-300:]
			}
			return nil, fmt.Errorf("scorecard failed: %w: %s", err, tokenLike.ReplaceAllString(msg, "[redacted]"))
		}
		return out, nil
	}, nil
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
