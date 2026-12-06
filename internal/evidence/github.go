package evidence

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// GitHubAPIVersion is sent as X-GitHub-Api-Version and recorded in engines[] (ADR-0008).
const GitHubAPIVersion = "2022-11-28"

// GitHub is a minimal REST client for the facts ADR-0008 takes from the API.
type GitHub struct {
	BaseURL string // https://api.github.com in production; an httptest server in tests
	Token   string
	HTTP    *http.Client
}

var errNotFound = errors.New("not found")

func (g *GitHub) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(g.BaseURL, "/")+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", GitHubAPIVersion)
	req.Header.Set("Authorization", "Bearer "+g.Token)
	client := g.HTTP
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return errNotFound
	case resp.StatusCode != http.StatusOK:
		return fmt.Errorf("GET %s: HTTP %d", path, resp.StatusCode)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// RateBudget returns the remaining core requests and when the window resets.
func (g *GitHub) RateBudget(ctx context.Context) (int, time.Time, error) {
	var r struct {
		Resources struct {
			Core struct {
				Remaining int   `json:"remaining"`
				Reset     int64 `json:"reset"`
			} `json:"core"`
		} `json:"resources"`
	}
	if err := g.get(ctx, "/rate_limit", &r); err != nil { // /rate_limit itself is not counted
		return 0, time.Time{}, fmt.Errorf("rate limit: %w", err)
	}
	return r.Resources.Core.Remaining, time.Unix(r.Resources.Core.Reset, 0).UTC(), nil
}

// RepoFacts are the raw GitHub facts mapped into activity, license and quality.
type RepoFacts struct {
	HeadSHA       string
	LastCommitAt  string // RFC 3339, UTC
	Archived      bool
	OpenIssues    int // issues only, not pull requests
	SPDX          string
	HasReadme     bool
	HasCI         bool
	LatestRelease *string
}

// Facts reads ~7 REST endpoints for owner/repo. Any error except an expected 404 is returned:
// without these facts there is no evidence (ADR-0008, degradation table).
func (g *GitHub) Facts(ctx context.Context, owner, repo string) (RepoFacts, error) {
	var f RepoFacts
	base := "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(repo)
	var meta struct {
		Archived      bool   `json:"archived"`
		DefaultBranch string `json:"default_branch"`
		License       *struct {
			SPDX string `json:"spdx_id"`
		} `json:"license"`
	}
	if err := g.get(ctx, base, &meta); err != nil {
		return f, fmt.Errorf("repository %s/%s: %w", owner, repo, err)
	}
	f.Archived = meta.Archived
	f.SPDX = "NOASSERTION"
	if meta.License != nil && meta.License.SPDX != "" {
		f.SPDX = meta.License.SPDX
	}
	var head struct {
		SHA    string `json:"sha"`
		Commit struct {
			Committer struct {
				Date string `json:"date"`
			} `json:"committer"`
		} `json:"commit"`
	}
	if err := g.get(ctx, base+"/commits/"+url.PathEscape(meta.DefaultBranch), &head); err != nil {
		return f, fmt.Errorf("head commit: %w", err)
	}
	t, err := time.Parse(time.RFC3339, head.Commit.Committer.Date)
	if err != nil {
		return f, fmt.Errorf("head commit date: %w", err)
	}
	f.HeadSHA, f.LastCommitAt = head.SHA, t.UTC().Format(time.RFC3339)
	var search struct {
		Total int `json:"total_count"`
	}
	q := url.QueryEscape("repo:" + owner + "/" + repo + " type:issue state:open")
	if err := g.get(ctx, "/search/issues?per_page=1&q="+q, &search); err != nil {
		return f, fmt.Errorf("open issues: %w", err)
	}
	f.OpenIssues = search.Total
	if f.HasReadme, err = g.exists(ctx, base+"/readme"); err != nil {
		return f, err
	}
	if f.HasCI, err = g.exists(ctx, base+"/contents/.github/workflows"); err != nil {
		return f, err
	}
	var rel struct {
		Tag string `json:"tag_name"`
	}
	switch err := g.get(ctx, base+"/releases/latest", &rel); {
	case errors.Is(err, errNotFound):
	case err != nil:
		return f, fmt.Errorf("latest release: %w", err)
	default:
		f.LatestRelease = &rel.Tag
	}
	return f, nil
}

func (g *GitHub) exists(ctx context.Context, path string) (bool, error) {
	switch err := g.get(ctx, path, nil); {
	case err == nil:
		return true, nil
	case errors.Is(err, errNotFound):
		return false, nil
	default:
		return false, fmt.Errorf("%s: %w", path, err)
	}
}

var githubRepo = regexp.MustCompile(`^https://github\.com/([A-Za-z0-9_.-]+)/([A-Za-z0-9_.-]+?)(?:\.git)?/?$`)

// ParseGitHubURL accepts https://github.com/<owner>/<repo>; other hosts are not supported in Phase 1 (ADR-0008).
func ParseGitHubURL(u string) (owner, repo string, err error) {
	m := githubRepo.FindStringSubmatch(u)
	if m == nil {
		return "", "", fmt.Errorf("%q: only https://github.com/<owner>/<repo> is supported in Phase 1 (ADR-0008)", u)
	}
	return m[1], m[2], nil
}
