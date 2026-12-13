package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMA2727WholeVerifyAttribution(t *testing.T) {
	names := []string{"stock", "planner", "all", "parallel"}
	bins := []string{os.Getenv("MA2727_STOCK"), os.Getenv("MA2727_PLANNER"), os.Getenv("MA2727_ALL"), os.Getenv("MA2727_PARALLEL")}
	for _, p := range bins {
		if p == "" {
			t.Skip("four pinned binaries required")
		}
	}
	// A Williams block balances arm position and directed carryover.
	order := [4][4]int{{0, 1, 3, 2}, {1, 2, 0, 3}, {2, 3, 1, 0}, {3, 0, 2, 1}}
	for _, lane := range []string{"cmake-member-mix", "curl-version-aliases", "unique-objects"} {
		t.Run(lane, func(t *testing.T) {
			dir := ma2718Corpus(t, lane)
			for _, worker := range []string{"1", "4"} {
				run := func(arm int) ([]byte, int64, int64) {
					ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
					defer cancel()
					child := exec.CommandContext(ctx, bins[arm], "verify", "-store", dir, "-deep", "-json")
					child.Env = append(os.Environ(), "ZEROS3_MAINT_WORKERS="+worker)
					begin := time.Now()
					raw, e := child.Output()
					elapsed := time.Since(begin)
					if e != nil {
						if x, ok := e.(*exec.ExitError); ok {
							t.Fatal(e, string(x.Stderr), string(raw))
						}
						t.Fatal(e)
					}
					cpu := child.ProcessState.UserTime() + child.ProcessState.SystemTime()
					return raw, elapsed.Nanoseconds(), cpu.Nanoseconds()
				}
				want, _, _ := run(0)
				for arm := 1; arm < len(bins); arm++ {
					got, _, _ := run(arm)
					if !bytes.Equal(want, got) {
						t.Fatal("warmup report differs", names[arm])
					}
				}
				for block := 0; block < 8; block++ {
					for _, arm := range order[block%4] {
						got, elapsed, cpu := run(arm)
						if !bytes.Equal(want, got) {
							t.Fatal("timed report differs", names[arm])
						}
						t.Logf("MA2727 lane=%s worker=%s block=%d arm=%s elapsed_ns=%d cpu_ns=%d sha256=%x", lane, worker, block, names[arm], elapsed, cpu, sha256.Sum256(got))
					}
				}
				// Diagnostics are separate from the timed blocks. The external
				// executable also avoids inheriting the benchmark Go heap at fork.
				if python, e := exec.LookPath("python3"); e == nil {
					for arm, bin := range bins {
						d := filepath.Join(t.TempDir(), "rss.txt")
						ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
						probe := "import pathlib, resource, subprocess, sys; r=subprocess.run(sys.argv[2:]); pathlib.Path(sys.argv[1]).write_text(str(resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss)); sys.exit(r.returncode)"
						cmd := exec.CommandContext(ctx, python, "-c", probe, d, bin, "verify", "-store", dir, "-deep", "-json")
						cmd.Env = append(os.Environ(), "ZEROS3_MAINT_WORKERS="+worker, "GODEBUG=gctrace=1")
						var log bytes.Buffer
						cmd.Stderr = &log
						got, e := cmd.Output()
						cancel()
						if e != nil || !bytes.Equal(want, got) {
							t.Fatal("diagnostic report changed", e, log.String())
						}
						rss, e := os.ReadFile(d)
						if e != nil {
							t.Fatal(e)
						}
						n := 0
						for _, line := range strings.Split(log.String(), "\n") {
							if strings.HasPrefix(line, "gc ") {
								n++
							}
						}
						t.Logf("MA2727 diagnostic lane=%s worker=%s arm=%s gc_cycles=%d child_rss_kib=%s", lane, worker, names[arm], n, strings.TrimSpace(string(rss)))
					}
				} else {
					t.Logf("Python unavailable; separate GC/RSS diagnostics omitted")
				}

			}
		})
	}
}
