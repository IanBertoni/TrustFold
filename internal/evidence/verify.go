package evidence

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Types mirror the `verification` block of docs/schema.md 0.3.0. Field order is the
// output order. Nil pointers are printed as null ("not evaluated").
type Engine struct {
	Name    string `yaml:"name" json:"name"`
	Version string `yaml:"version" json:"version"`
}

type Finding struct {
	Severity string `yaml:"severity" json:"severity"`
	Summary  string `yaml:"summary" json:"summary"`
}

type Activity struct {
	LastCommitAt    string `yaml:"last_commit_at" json:"last_commit_at"`
	Archived        bool   `yaml:"archived" json:"archived"`
	OpenIssues      int    `yaml:"open_issues" json:"open_issues"`
	Contributors90d *int   `yaml:"contributors_90d" json:"contributors_90d"` // not computed in Phase 1: null
}

type License struct {
	SPDX string `yaml:"spdx_id" json:"spdx_id"` // osi_approved omitted: no verified OSI list embedded yet
}

type Security struct {
	Score      float64   `yaml:"score" json:"score"`
	ScoreScale string    `yaml:"score_scale" json:"score_scale"`
	Engine     string    `yaml:"engine" json:"engine"`
	Findings   []Finding `yaml:"findings" json:"findings"`
}

type Quality struct { // has_tests omitted: not reliably detectable from the API (unknown != false)
	HasCI         bool    `yaml:"has_ci" json:"has_ci"`
	HasReadme     bool    `yaml:"has_readme" json:"has_readme"`
	LatestRelease *string `yaml:"latest_release" json:"latest_release"`
}

type Evidence struct {
	Activity *Activity `yaml:"activity" json:"activity"`
	License  *License  `yaml:"license" json:"license"`
	Security *Security `yaml:"security" json:"security"`
	Quality  *Quality  `yaml:"quality" json:"quality"`
}

type Verification struct {
	Status    string   `yaml:"status" json:"status"`
	CheckedAt string   `yaml:"checked_at" json:"checked_at"`
	CommitSHA string   `yaml:"commit_sha" json:"commit_sha"`
	Engines   []Engine `yaml:"engines" json:"engines"`
	Evidence  Evidence `yaml:"evidence" json:"evidence"`
}

// MinRateBudget: a run costs ~70 REST calls for Scorecard plus ~7 for the facts (D-029).
const MinRateBudget = 150

// Verifier wires the evidence sources; tests replace them with fakes.
type Verifier struct {
	GitHub    *GitHub
	Scorecard ScorecardRunner
	Timeout   time.Duration
	Now       func() time.Time
}

// ErrNoEvidence means nothing trustworthy could be produced: no block is returned and the
// catalog entry keeps whatever verification it had (pending for a new tool).
var ErrNoEvidence = errors.New("no evidence produced")

// Verify returns a `completed` block, or a `failed` block plus the cause (ADR-0008 degradation),
// or ErrNoEvidence when even the GitHub facts are unavailable. It never invents data.
func (v *Verifier) Verify(ctx context.Context, repoURL string) (*Verification, error) {
	owner, repo, err := ParseGitHubURL(repoURL)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNoEvidence, err)
	}
	left, reset, err := v.GitHub.RateBudget(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNoEvidence, err)
	}
	if left < MinRateBudget {
		return nil, fmt.Errorf("%w: GitHub rate limit: %d requests left (need %d); resets at %s",
			ErrNoEvidence, left, MinRateBudget, reset.Format(time.RFC3339))
	}
	facts, err := v.GitHub.Facts(ctx, owner, repo)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNoEvidence, err)
	}
	ver := &Verification{
		CommitSHA: facts.HeadSHA,
		Engines:   []Engine{{Name: "github-api", Version: GitHubAPIVersion}},
		Evidence: Evidence{
			Activity: &Activity{LastCommitAt: facts.LastCommitAt, Archived: facts.Archived, OpenIssues: facts.OpenIssues},
			License:  &License{SPDX: facts.SPDX},
			Quality:  &Quality{HasCI: facts.HasCI, HasReadme: facts.HasReadme, LatestRelease: facts.LatestRelease},
		},
	}
	fail := func(cause error) (*Verification, error) {
		ver.Status = "failed"
		ver.CheckedAt = v.Now().UTC().Format(time.RFC3339)
		return ver, cause
	}
	runCtx, cancel := context.WithTimeout(ctx, v.Timeout)
	defer cancel()
	raw, err := v.Scorecard(runCtx, "github.com/"+owner+"/"+repo, v.GitHub.Token)
	if err != nil {
		return fail(err)
	}
	sc, err := mapScorecard(raw)
	if err != nil {
		return fail(err)
	}
	if sc.Commit != facts.HeadSHA { // ADR-0008: both sources must describe the same commit
		return fail(fmt.Errorf("commit moved during verification: GitHub %s, Scorecard %s", facts.HeadSHA, sc.Commit))
	}
	ver.Status = "completed"
	ver.CheckedAt = sc.CheckedAt
	ver.Engines = append(ver.Engines,
		Engine{Name: "ossf-scorecard", Version: ScorecardVersion},
		Engine{Name: "trustfold-scorecard-map", Version: MappingVersion})
	ver.Evidence.Security = &sc.Security
	return ver, nil
}
