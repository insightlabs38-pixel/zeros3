package main

import (
	"bytes"
	"encoding/json"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestMA686ReportHeapBoundary(t *testing.T) {
	manifest := os.Getenv("MA686_MANIFEST")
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
	mode := os.Getenv("MA686_MODE")
	defer func() { testOptSample686 = nil }()
	for rep := range 4 {
		var gc, stats time.Duration
		var heap, pause uint64
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		testOptSample686 = func(g *rgGraph, ms *runtime.MemStats) {
			start := time.Now()
			if mode != "no-force" {
				runtime.GC()
			}
			gc = time.Since(start)
			start = time.Now()
			runtime.ReadMemStats(ms)
			stats = time.Since(start)
			if mode == "hold-graph" {
				runtime.KeepAlive(g)
			}
			heap = ms.HeapAlloc
			pause = ms.PauseTotalNs - before.PauseTotalNs
		}
		start := time.Now()
		got, e := l.s.AuthorityOptimize(t.Context(), p)
		wall := time.Since(start)
		testOptSample686 = nil
		mustOK(t, e)
		runtime.ReadMemStats(&after)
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
		t.Logf("MA686 mode=%s rep=%d keys=%d elapsed_ns=%d force_ns=%d stats_ns=%d heap=%d reported_mib=%d total_alloc=%d collections=%d pause_ns=%d exact=true", mode, rep, len(last), wall.Nanoseconds(), gc.Nanoseconds(), stats.Nanoseconds(), heap, got.HeapMiB, after.TotalAlloc-before.TotalAlloc, after.NumGC-before.NumGC, pause)
	}
}
