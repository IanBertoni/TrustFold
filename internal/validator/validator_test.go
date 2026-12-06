package validator

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mustNew(t *testing.T) *Validator {
	t.Helper()
	v, err := New()
	if err != nil {
		t.Fatalf("schema does not compile: %v", err)
	}
	return v
}

func validateFile(t *testing.T, v *Validator, file string) error {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	_, err = v.ValidateEntry(filepath.Base(file), data)
	return err
}

func TestValidFixtures(t *testing.T) {
	v := mustNew(t)
	files, _ := filepath.Glob("testdata/valid/*.yaml")
	if len(files) == 0 {
		t.Fatal("no valid fixtures")
	}
	for _, f := range files {
		if err := validateFile(t, v, f); err != nil {
			t.Errorf("%s should be valid: %v", filepath.Base(f), err)
		}
	}
}

// Each invalid fixture starts with "# expect: <substring of the error>".
func TestInvalidFixtures(t *testing.T) {
	v := mustNew(t)
	files, _ := filepath.Glob("testdata/invalid/*.yaml")
	if len(files) == 0 {
		t.Fatal("no invalid fixtures")
	}
	for _, f := range files {
		fh, err := os.Open(f)
		if err != nil {
			t.Fatal(err)
		}
		line, _ := bufio.NewReader(fh).ReadString('\n')
		fh.Close()
		exp, ok := strings.CutPrefix(strings.TrimSpace(line), "# expect: ")
		if !ok {
			t.Fatalf("%s: missing '# expect:' header", f)
		}
		switch err := validateFile(t, v, f); {
		case err == nil:
			t.Errorf("%s should be invalid (%s)", filepath.Base(f), exp)
		case !strings.Contains(err.Error(), exp):
			t.Errorf("%s failed for the wrong reason: want %q in:\n%v", filepath.Base(f), exp, err)
		}
	}
}

func TestUniqueIDs(t *testing.T) {
	v := mustNew(t)
	if n, errs := v.ValidateDir("testdata/catalogs/unique"); n != 2 || len(errs) != 0 {
		t.Errorf("unique catalog: n=%d errs=%v", n, errs)
	}
	_, errs := v.ValidateDir("testdata/catalogs/duplicate")
	found := false
	for _, e := range errs {
		found = found || strings.Contains(e.Error(), `R5: id "dup-tool" is not unique: dup-tool.yaml, other-tool.yaml`)
	}
	if !found {
		t.Errorf("duplicate id not reported; got %v", errs)
	}
	if err := CheckUnique("testdata/catalogs/duplicate", "dup-tool.yaml", "dup-tool"); err == nil {
		t.Error("CheckUnique missed other-tool.yaml claiming dup-tool")
	}
	if err := CheckUnique("testdata/catalogs/unique", "gamma-tool.yaml", "gamma-tool"); err != nil {
		t.Errorf("CheckUnique false positive: %v", err)
	}
}

func TestMissingDirIsEmptyCatalog(t *testing.T) {
	if n, errs := mustNew(t).ValidateDir("testdata/does-not-exist"); n != 0 || len(errs) != 0 {
		t.Errorf("n=%d errs=%v", n, errs)
	}
}
