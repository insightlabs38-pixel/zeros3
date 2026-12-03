package main

// DF24 scaling control: does a one-object change cost work proportional to what it affects, or to the
// retained store? Generated text families (not authentic data; testing-harnesses/deep-frontier/DF24).

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestDF24Scale builds, for each N in ZEROS3_DF24_SCALE (e.g. "4,16,64"), N families of
// ZEROS3_DF24_VERSIONS (default 3) edited 192 KiB text versions, optimizes and reclaims, adds one
// version to one family, and then plans that state three ways: without reuse, with the warm plan cache,
// and with the warm cache again (unchanged). Rows are DF24_SCALE JSON lines.
func TestDF24Scale(t *testing.T) {
	spec := os.Getenv("ZEROS3_DF24_SCALE")
	if spec == "" {
		t.Skip("set ZEROS3_DF24_SCALE")
	}
	versions := df19EnvInt("ZEROS3_DF24_VERSIONS", 3)
	for _, f := range strings.Split(spec, ",") {
		n, err := strconv.Atoi(f)
		mustOK(t, err)
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			l := newAuthLab(t)
			for fam := range n {
				v := b5Text(uint64(9000+fam), 192<<10)
				for i := range versions {
					l.put(fmt.Sprintf("f%03d", fam), v)
					v = b5Mutate(v, uint64(fam*100+i), 10)
				}
			}
			l.reclaim()
			pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true}}
			df24Optimize(t, l, pol)
			l.reclaim()
			df24Optimize(t, l, OptimizePolicy{}) // settles what the transition left
			l.put("f000", b5Mutate(l.want["f000"], 99999, 10))
			l.reclaim()
			run := func(mode string, p OptimizePolicy) {
				cpu, t0 := fb13CPU(), time.Now()
				rep, err := l.s.AuthorityOptimize(context.Background(), df24Policy(p))
				mustOK(t, err)
				row := map[string]any{"families": n, "contents": n*versions + 1, "mode": mode, "cpu_s": (fb13CPU() - cpu).Seconds(),
					"wall_s": time.Since(t0).Seconds(), "candidate_s": rep.CandidateSeconds, "search_s": rep.SearchSeconds,
					"encodes": rep.Encodes, "work_bytes": rep.WorkBytes, "changes": len(rep.Changes), "partitions": rep.Partitions, "planned_bytes": rep.Planned.Bytes}
				if rep.Reuse != nil {
					row["reuse"] = rep.Reuse
				}
				df20Emit(t, "DF24_SCALE", row)
			}
			run("full", df24NoCache(OptimizePolicy{}))
			run("incremental", OptimizePolicy{})
			run("unchanged", OptimizePolicy{})
		})
	}
}
