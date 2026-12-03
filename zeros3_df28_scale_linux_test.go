package main

// DF28 scaling control (generated families, not authentic data): CPU of an unchanged whole-store pass, a
// pass after one new version, and a slice scoped to one family (DF27's scheduler unit), against N.

import (
	"context"
	"fmt"
	"os"
	"runtime/pprof"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestDF28Scale: for each N in ZEROS3_DF28_SCALE, N families of three edited 192 KiB versions, optimized,
// reclaimed and warmed; then one version is added to f000 and the state is planned: whole store (new
// version), whole store unchanged, then twice scoped to f000. Rows are DF28_SCALE JSON lines.
func TestDF28Scale(t *testing.T) {
	spec := os.Getenv("ZEROS3_DF28_SCALE")
	if spec == "" {
		t.Skip("set ZEROS3_DF28_SCALE")
	}
	for _, f := range strings.Split(spec, ",") {
		n, err := strconv.Atoi(f)
		mustOK(t, err)
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			l := newAuthLab(t)
			for fam := range n {
				v := b5Text(uint64(9000+fam), 192<<10)
				for i := range 3 {
					l.put(fmt.Sprintf("f%03d/k", fam), v)
					v = b5Mutate(v, uint64(fam*100+i), 10)
				}
			}
			l.reclaim()
			df24Optimize(t, l, OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true}})
			l.reclaim()
			df24Optimize(t, l, OptimizePolicy{})
			l.put("f000/k", b5Mutate(l.want["f000/k"], 99999, 10))
			l.reclaim()
			l.offline(func() {}) // a fresh process: no in-memory state survives
			run := func(mode string, p OptimizePolicy) {
				if f := os.Getenv("ZEROS3_DF28_PROFILE"); f != "" && mode == "unchanged" {
					out, err := os.Create(f)
					mustOK(t, err)
					mustOK(t, pprof.StartCPUProfile(out))
					defer func() { pprof.StopCPUProfile(); out.Close() }()
				}
				cpu, t0 := fb13CPU(), time.Now()
				rd0 := df28ReadBytes()
				rep, err := l.s.AuthorityOptimize(context.Background(), df24Policy(p))
				mustOK(t, err)
				row := map[string]any{"families": n, "contents": n*3 + 1, "mode": mode, "cpu_s": (fb13CPU() - cpu).Seconds(),
					"wall_s": time.Since(t0).Seconds(), "candidate_s": rep.CandidateSeconds, "search_s": rep.SearchSeconds,
					"encodes": rep.Encodes, "changes": len(rep.Changes), "planned_bytes": rep.Planned.Bytes, "rchar": df28ReadBytes() - rd0}
				df20Emit(t, "DF28_SCALE", row)
			}
			run("incremental", OptimizePolicy{})
			run("unchanged", OptimizePolicy{})
			scoped := OptimizePolicy{AuthPolicy: AuthPolicy{Bucket: "b", Prefix: "f000/"}}
			run("scoped", scoped)
			run("scoped-again", scoped)
		})
	}
}

func df28ReadBytes() int64 {
	b, _ := os.ReadFile("/proc/self/io")
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, "rchar: "); ok {
			n, _ := strconv.ParseInt(v, 10, 64)
			return n
		}
	}
	return 0
}
