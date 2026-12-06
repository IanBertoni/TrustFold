// Package scorecardtrial is throwaway trial code (ADR-0008): it shows that a Scorecard
// JSON report maps deterministically onto the `verification` block of docs/schema.md.
// Not production; the real integration comes after the trial is approved.
package scorecardtrial

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

// PinnedVersion is the only Scorecard version this mapping understands (ADR-0008).
const PinnedVersion = "v5.7.0"

// FindingThreshold: a check with 0 <= score < FindingThreshold becomes a finding.
const FindingThreshold = 5

// riskByCheck comes from Scorecard v5.7.0 docs/checks/internal/checks.yaml (`risk:` field):
// https://raw.githubusercontent.com/ossf/scorecard/v5.7.0/docs/checks/internal/checks.yaml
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

type report struct {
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

type Finding struct {
	Severity string `json:"severity"`
	Summary  string `json:"summary"`
}

type Engine struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// Verification mirrors the schema's `verification` block. Activity, license and quality
// come from the GitHub API in the real integration (ADR-0008); here they stay null.
type Verification struct {
	Status    string   `json:"status"`
	CheckedAt string   `json:"checked_at"`
	CommitSHA string   `json:"commit_sha"`
	Engines   []Engine `json:"engines"`
	Evidence  struct {
		Activity any `json:"activity"`
		License  any `json:"license"`
		Security struct {
			Score      float64   `json:"score"`
			ScoreScale string    `json:"score_scale"`
			Engine     string    `json:"engine"`
			Findings   []Finding `json:"findings"`
		} `json:"security"`
		Quality any `json:"quality"`
	} `json:"evidence"`
}

// Map converts one Scorecard JSON report. It refuses unknown versions and checks
// instead of guessing, and ignores `details` (their order varies between runs).
func Map(raw []byte) (Verification, error) {
	var r report
	var v Verification
	if err := json.Unmarshal(raw, &r); err != nil {
		return v, err
	}
	if r.Scorecard.Version != PinnedVersion {
		return v, fmt.Errorf("scorecard %s is not the pinned %s", r.Scorecard.Version, PinnedVersion)
	}
	t, err := time.Parse(time.RFC3339, r.Date)
	if err != nil {
		return v, fmt.Errorf("date: %w", err)
	}
	v.Status = "completed"
	v.CheckedAt = t.UTC().Format(time.RFC3339) // schema.md: ISO 8601 UTC
	v.CommitSHA = r.Repo.Commit
	v.Engines = []Engine{{Name: "ossf-scorecard", Version: r.Scorecard.Version}}
	sec := &v.Evidence.Security
	sec.Score, sec.ScoreScale, sec.Engine = r.Score, "0-10", "ossf-scorecard"
	sec.Findings = []Finding{}
	for _, c := range r.Checks {
		risk, ok := riskByCheck[c.Name]
		if !ok {
			return v, fmt.Errorf("unknown check %q for %s: update the risk table", c.Name, PinnedVersion)
		}
		// -1 = inconclusive (not a finding). Any known vulnerability is always reported.
		if c.Score >= 0 && (c.Score < FindingThreshold || (c.Name == "Vulnerabilities" && c.Score < 10)) {
			sec.Findings = append(sec.Findings, Finding{risk, fmt.Sprintf("%s: %s (score %d/10)", c.Name, c.Reason, c.Score)})
		}
	}
	sort.Slice(sec.Findings, func(i, j int) bool {
		a, b := sec.Findings[i], sec.Findings[j]
		if severityRank[a.Severity] != severityRank[b.Severity] {
			return severityRank[a.Severity] < severityRank[b.Severity]
		}
		return a.Summary < b.Summary
	})
	return v, nil
}
