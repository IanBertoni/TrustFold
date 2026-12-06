package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

const dialectUnderTest = 2020

// compatible implements the pseudocode in the suite's validation/README.md.
func compatible(compat string) bool {
	if compat == "" {
		return true
	}
	ok := true
	for _, c := range strings.Split(compat, ",") {
		op, num := "", c
		for _, p := range []string{"<=", "="} {
			if strings.HasPrefix(c, p) {
				op, num = p, c[len(p):]
				break
			}
		}
		v, _ := strconv.Atoi(num)
		switch op {
		case "":
			ok = dialectUnderTest >= v
		case "<=":
			ok = dialectUnderTest <= v
		case "=":
			ok = dialectUnderTest == v
		}
		if dialectUnderTest <= v {
			break
		}
	}
	return ok
}

func TestCompatibleAlgorithm(t *testing.T) {
	for compat, want := range map[string]bool{
		"": true, "4": true, "2020": true, "9999": false, "<=2019": false,
		"=2020": true, "<=3,7": true, "6,<=2019": false, "=3,7,<=2020": true,
	} {
		if got := compatible(compat); got != want {
			t.Errorf("compatible(%q) = %v, want %v", compat, got, want)
		}
	}
}

type suiteCounts struct{ run, passed, skipped int }

func runSuiteFile(t *testing.T, file string, formatFile bool) suiteCounts {
	f, err := os.Open(filepath.Join("testdata", "suite", file))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	doc, err := jsonschema.UnmarshalJSON(f)
	if err != nil {
		t.Fatal(err)
	}
	var cnt suiteCounts
	for i, tcAny := range doc.(map[string]any)["tests"].([]any) {
		tc := tcAny.(map[string]any)
		compat, _ := tc["compatibility"].(string)
		tags := map[string]bool{}
		if ts, ok := tc["tags"].([]any); ok {
			for _, x := range ts {
				tags[x.(string)] = true
			}
		}
		tests := tc["tests"].([]any)
		// We run in format-assertion mode, so annotation-only cases do not apply.
		if !compatible(compat) || (formatFile && tags["format-annotation"]) {
			cnt.skipped += len(tests)
			continue
		}
		c := jsonschema.NewCompiler()
		c.DefaultDraft(jsonschema.Draft2020)
		if formatFile || tags["format-assertion"] {
			c.AssertFormat()
		}
		if ext, ok := tc["externalSchemas"].(map[string]any); ok {
			for url, s := range ext {
				if err := c.AddResource(url, s); err != nil {
					t.Fatalf("%s case %d: external %s: %v", file, i, url, err)
				}
			}
		}
		loc := "http://trial.local/" + file + "/" + strconv.Itoa(i) + ".json"
		if err := c.AddResource(loc, tc["schema"]); err != nil {
			t.Fatal(err)
		}
		sch, err := c.Compile(loc)
		if err != nil {
			t.Errorf("%s / %s: compile: %v", file, tc["description"], err)
			cnt.run += len(tests)
			continue
		}
		for _, tAny := range tests {
			tt := tAny.(map[string]any)
			cnt.run++
			gotValid := sch.Validate(tt["data"]) == nil
			if gotValid == tt["valid"].(bool) {
				cnt.passed++
			} else {
				t.Errorf("%s / %s / %s: valid=%v, want %v", file, tc["description"], tt["description"], gotValid, tt["valid"])
			}
		}
	}
	return cnt
}

func TestCapability(t *testing.T) {
	for _, tc := range []struct {
		file   string
		format bool
	}{
		{"ref.json", false}, {"oneOf.json", false}, {"anyOf.json", false}, {"patternProperties.json", false},
		{"format-date.json", true}, {"format-date-time.json", true},
	} {
		t.Run(tc.file, func(t *testing.T) {
			c := runSuiteFile(t, tc.file, tc.format)
			t.Logf("RESULT %-24s run=%d passed=%d skipped(not 2020-12 / annotation-only)=%d", tc.file, c.run, c.passed, c.skipped)
			if c.run == 0 {
				t.Error("no applicable tests ran")
			}
		})
	}
}
