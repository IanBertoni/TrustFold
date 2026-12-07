package validator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Trial fixtures (docs/trials.md): testdata/trials/valid is one tool directory checked
// against the catalog fixtures in testdata/valid; each testdata/trials/invalid/<case> is a
// trials root whose EXPECT file holds a substring of the error it must produce.
const trialCatalog = "testdata/valid"

func TestValidTrials(t *testing.T) {
	n, errs := ValidateTrialsDir("testdata/trials/valid", trialCatalog)
	if len(errs) > 0 || n != 2 {
		t.Fatalf("valid trials: %d files, errors %v", n, errs)
	}
}

func TestInvalidTrials(t *testing.T) {
	cases, _ := filepath.Glob("testdata/trials/invalid/*")
	if len(cases) == 0 {
		t.Fatal("no invalid trial fixtures")
	}
	for _, c := range cases {
		want, err := os.ReadFile(filepath.Join(c, "EXPECT"))
		if err != nil {
			t.Fatal(err)
		}
		exp := strings.TrimSpace(string(want))
		_, errs := ValidateTrialsDir(c, trialCatalog)
		var got []string
		for _, e := range errs {
			got = append(got, e.Error())
		}
		if !strings.Contains(strings.Join(got, "\n"), exp) {
			t.Errorf("%s: want an error containing %q, got %v", filepath.Base(c), exp, got)
		}
	}
}

// R7 also covers captured tool output: a record whose excerpt holds a credential is invalid.
// Built at run time so no secret-shaped literal sits in testdata.
func TestTrialRecordR7(t *testing.T) {
	root := t.TempDir()
	src := "testdata/trials/valid/completed-fulfilled"
	dst := filepath.Join(root, "completed-fulfilled")
	if err := os.CopyFS(dst, os.DirFS(src)); err != nil {
		t.Fatal(err)
	}
	rec := filepath.Join(dst, "2026-12-07-1.json")
	data, _ := os.ReadFile(rec)
	data = []byte(strings.Replace(string(data), `"usage: cli"`, `"`+fake("gh"+"p_", 36)+`"`, 1))
	if err := os.WriteFile(rec, data, 0o644); err != nil {
		t.Fatal(err)
	}
	_, errs := ValidateTrialsDir(root, trialCatalog)
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "R7: steps[0].stdout_excerpt contains a credential (github-token)") {
		t.Errorf("got %v", errs)
	}
}

func TestMissingTrialsDir(t *testing.T) {
	if n, errs := ValidateTrialsDir("testdata/no-such-dir", trialCatalog); n != 0 || len(errs) != 0 {
		t.Errorf("missing trials dir: %d, %v", n, errs)
	}
}
