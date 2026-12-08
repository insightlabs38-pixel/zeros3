package main

import (
	"bytes"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMA684AuthenticWarmPlans(t *testing.T) {
	manifest := os.Getenv("MA684_MANIFEST")
	if manifest == "" {
		t.Skip("supply exact authentic data receipt")
	}
	p, e := os.ReadFile(manifest)
	mustOK(t, e)
	type keyver struct {
		key, path string
		version   int
	}
	var rows []keyver
	for _, line := range strings.Split(strings.TrimSpace(string(p)), "\n") {
		f := strings.Split(line, "\t")
		v, e := strconv.Atoi(f[1])
		mustOK(t, e)
		rows = append(rows, keyver{f[0], f[5], v})
	}
	slices.SortStableFunc(rows, func(a, b keyver) int { return a.version - b.version })
	l := newAuthLab(t)
	last := map[string][]byte{}
	inputVersions := 0
	for _, r := range rows {
		v, e := os.ReadFile(r.path)
		mustOK(t, e)
		if bytes.Equal(v, last[r.key]) {
			continue
		}
		l.put(r.key, v)
		last[r.key] = v
		inputVersions++
	}
	l.reclaim()
	p0 := OptimizePolicy{Profile: "archive", MaxDepth: 4}
	want := df24Sig(df24Graph(t, l.s, df24NoCache(p0)))
	seed := df24Graph(t, l.s, p0)
	if seed.pc == nil || seed.pc.st.Written == 0 {
		t.Fatal("cache work needed")
	}
	first := df24Graph(t, l.s, p0)
	if df24Sig(first) != want || first.pc.st.OptionMisses != 0 || first.pc.st.OptionHits == 0 {
		t.Fatalf("not a warm exact graph %+v", first.pc.st)
	}
	const rounds = 8
	var stampMu sync.Mutex
	var calls, writes, dup, gets, distinct int
	var seen map[string]bool
	mode := os.Getenv("MA684_MODE")
	testPlanStamp684 = func(p string, at time.Time, hit bool) error {
		stampMu.Lock()
		defer stampMu.Unlock()
		calls++
		if hit {
			gets++
		}
		if seen[p] {
			dup++
		}
		if mode == "skip-get" && hit {
			return nil
		}
		if mode == "skip-repeat" && hit && seen[p] {
			return nil
		}
		writes++
		err := os.Chtimes(p, at, at)
		if err == nil {
			seen[p] = true
		}
		return err
	}
	defer func() { testPlanStamp684 = nil }()

	var alloc, nalloc uint64
	var ns int64
	for range rounds {
		seen = map[string]bool{}
		var m0, m1 runtime.MemStats
		runtime.ReadMemStats(&m0)
		start := time.Now()
		g := df24Graph(t, l.s, p0)
		ns += time.Since(start).Nanoseconds()
		distinct += len(seen)
		runtime.ReadMemStats(&m1)
		alloc += m1.TotalAlloc - m0.TotalAlloc
		nalloc += m1.Mallocs - m0.Mallocs
		if df24Sig(g) != want || g.pc.st.OptionMisses != 0 || g.pc.st.Written != 0 || g.pc.st.OptionHits != first.pc.st.OptionHits {
			t.Fatalf("warm exact cache parity failed %+v", g.pc.st)
		}
	}
	t.Logf("MA684 mode=%s keys=%d versions=%d passes=%d opts_each=%d cache_seed_bytes=%d alloc=%d objects=%d ns=%d stamp_calls=%d actual_stamp_calls=%d read_stamp_calls=%d duplicates=%d distinct_success_per_pass_sum=%d exact=true", os.Getenv("MA684_MODE"), len(last), inputVersions, rounds, first.pc.st.OptionHits, seed.pc.st.WrittenBytes, alloc, nalloc, ns, calls, writes, gets, dup, distinct)
}
