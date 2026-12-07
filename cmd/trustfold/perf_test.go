package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestPerf measures the built binary (ADR-0016 build) the way ADR-0017 fixes it: cwd at the
// repo root, real catalog, 1 warm-up run excluded, median of 10 wall-clock runs, < 100 ms.
// It runs only when TRUSTFOLD_PERF_BIN points at the binary (CI; a relative path is taken from
// the repo root); timing inside `go test` on a dev machine would be noise.
func TestPerf(t *testing.T) {
	bin := os.Getenv("TRUSTFOLD_PERF_BIN")
	if bin == "" {
		t.Skip("TRUSTFOLD_PERF_BIN not set")
	}
	if !filepath.IsAbs(bin) {
		bin = filepath.Join("..", "..", bin) // relative to the repo root, like the CI step
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"validate", "list", "list --json", "show mcp-inspector", "show github-mcp-server --json", "search mcp", "search interfaz --json"} {
		args := strings.Fields(c)
		runOnce := func() time.Duration {
			cmd := exec.Command(bin, args...)
			cmd.Dir = "../.."
			start := time.Now()
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%s: %v\n%s", c, err, out)
			}
			return time.Since(start)
		}
		runOnce()
		var ts []time.Duration
		for range 10 {
			ts = append(ts, runOnce())
		}
		slices.Sort(ts)
		median := (ts[4] + ts[5]) / 2
		t.Logf("PERF %-30s median %6.1f ms  min %6.1f  max %6.1f", c, ms(median), ms(ts[0]), ms(ts[9]))
		if median >= 100*time.Millisecond {
			t.Errorf("%s: median %.1f ms, threshold 100 ms", c, ms(median))
		}
	}
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
