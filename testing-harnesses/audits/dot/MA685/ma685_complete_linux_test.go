package main

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMA685CompleteWarmOptimizerBreakdown(t *testing.T) {
	manifest := os.Getenv("MA685_MANIFEST")
	if manifest == "" {
		t.Skip("supply exact npm files")
	}
	b, e := os.ReadFile(manifest)
	mustOK(t, e)
	type row struct {
		path, key string
		version   int
	}
	var rows []row
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		f := strings.Split(line, "\t")
		v, e := strconv.Atoi(f[1])
		mustOK(t, e)
		rows = append(rows, row{f[5], f[0], v})
	}
	slices.SortStableFunc(rows, func(a, b row) int { return a.version - b.version })
	l := newAuthLab(t)
	last := map[string][]byte{}
	for _, r := range rows {
		b, e := os.ReadFile(r.path)
		mustOK(t, e)
		if bytes.Equal(last[r.key], b) {
			continue
		}
		l.put(r.key, b)
		last[r.key] = b
	}
	l.reclaim()
	p := df24Policy(OptimizePolicy{Profile: "archive", MaxDepth: 4})
	no := p
	no.noPlanCache = true
	cold, e := l.s.AuthorityOptimize(t.Context(), no)
	mustOK(t, e)
	reference, e := json.Marshal(struct {
		S OptimizeState
		C []OptimizeChange
	}{cold.Planned, cold.Changes})
	mustOK(t, e)
	_, e = l.s.AuthorityOptimize(t.Context(), p)
	mustOK(t, e)
	type record struct {
		n, entries int
		ns         time.Duration
	}
	for rep := range 3 {
		result := map[string]record{}
		var mu sync.Mutex
		testPlanPhase685 = func(k string, ns time.Duration, n int) {
			mu.Lock()
			defer mu.Unlock()
			r := result[k]
			r.n++
			r.entries += n
			r.ns += ns
			result[k] = r
		}
		start := time.Now()
		got, e := l.s.AuthorityOptimize(t.Context(), p)
		wall := time.Since(start)
		testPlanPhase685 = nil
		mustOK(t, e)
		if got.Reuse == nil || got.Reuse.OptionMisses != 0 || got.Reuse.Written != 0 {
			t.Fatalf("not a warmed native pass %+v", got.Reuse)
		}
		check, e := json.Marshal(struct {
			S OptimizeState
			C []OptimizeChange
		}{got.Planned, got.Changes})
		mustOK(t, e)
		if !bytes.Equal(reference, check) {
			t.Fatal("complete warm plan changed")
		}
		get, scan, finish := result["get"], result["scan"], result["finish"]
		t.Logf("MA685 rep=%d keys=%d elapsed_ns=%d get_n=%d get_sum_ns=%d scan_n=%d scan_records=%d scan_sum_ns=%d finish_n=%d finish_sum_ns=%d option_hits=%d exact=true", rep, len(last), wall.Nanoseconds(), get.n, get.ns.Nanoseconds(), scan.n, scan.entries, scan.ns.Nanoseconds(), finish.n, finish.ns.Nanoseconds(), got.Reuse.OptionHits)
	}
}
