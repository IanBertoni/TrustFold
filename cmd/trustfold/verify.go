package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/IanBertoni/TrustFold/internal/evidence"
	"github.com/IanBertoni/TrustFold/internal/validator"
	"go.yaml.in/yaml/v4"
)

// runVerify prints a `verification:` block for a catalog id or a repo URL. It never writes
// the catalog (ADR-0012): the block is pasted into the entry, which goes through Write + hook.
// Exit codes: 0 completed, 1 failed block printed, 2 no evidence or usage error.
func runVerify(args []string) int {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	timeout := fs.Duration("timeout", 5*time.Minute, "Scorecard time limit")
	scorecard := fs.String("scorecard", os.Getenv("TRUSTFOLD_SCORECARD"), "path to the Scorecard "+evidence.ScorecardVersion+" executable (default: scorecard on PATH)")
	catalog := fs.String("catalog", filepath.Join("catalog", "tools"), "catalog directory, to resolve an <id>")
	if err := fs.Parse(args); err != nil || fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: trustfold verify [flags] <id | https://github.com/owner/repo>")
		return 2
	}
	repoURL, err := repoURLFor(fs.Arg(0), *catalog)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	token := os.Getenv("GITHUB_AUTH_TOKEN")
	if token == "" {
		token = os.Getenv("GITHUB_TOKEN")
	}
	if token == "" {
		fmt.Fprintln(os.Stderr, `no GitHub token: export GITHUB_AUTH_TOKEN="$(gh auth token)"`)
		return 2
	}
	path := *scorecard
	if path == "" {
		if path, err = exec.LookPath("scorecard"); err != nil {
			fmt.Fprintf(os.Stderr, "Scorecard %s not found: install it from https://github.com/ossf/scorecard/releases/tag/%s or pass --scorecard\n",
				evidence.ScorecardVersion, evidence.ScorecardVersion)
			return 2
		}
	}
	run, err := evidence.LocalScorecard(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	v := &evidence.Verifier{
		GitHub:    &evidence.GitHub{BaseURL: "https://api.github.com", Token: token},
		Scorecard: run, Timeout: *timeout, Now: time.Now,
	}
	fmt.Fprintf(os.Stderr, "verifying %s with Scorecard %s (5-60 s depending on PR history)...\n", repoURL, evidence.ScorecardVersion)
	block, verr := v.Verify(context.Background(), repoURL)
	if block == nil {
		fmt.Fprintf(os.Stderr, "%v\nNo block printed: the catalog entry keeps its current verification (pending for a new tool).\n", verr)
		return 2
	}
	out, err := yaml.Marshal(map[string]any{"verification": block})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	os.Stdout.Write(out)
	if verr != nil {
		fmt.Fprintf(os.Stderr, "WARNING: verification FAILED: %v\nThe block above has status `failed` and no security evidence: it cannot back a positive verdict (R1).\n", verr)
		return 1
	}
	return 0
}

// repoURLFor accepts a repo URL as is, or resolves a catalog id to the repo_url of its
// entry, which must itself be valid.
func repoURLFor(arg, catalog string) (string, error) {
	if strings.HasPrefix(arg, "https://") {
		return arg, nil
	}
	data, err := os.ReadFile(filepath.Join(catalog, arg+".yaml"))
	if err != nil {
		return "", fmt.Errorf("no catalog entry %q: %w", arg, err)
	}
	val, err := validator.New()
	if err != nil {
		return "", err
	}
	if _, err := val.ValidateEntry(arg+".yaml", data); err != nil {
		return "", fmt.Errorf("catalog entry %q is invalid: %w", arg, err)
	}
	doc, _ := validator.LoadYAML(data)
	u, _ := doc.(map[string]any)["repo_url"].(string)
	if u == "" {
		return "", errors.New("entry has no repo_url")
	}
	return u, nil
}
