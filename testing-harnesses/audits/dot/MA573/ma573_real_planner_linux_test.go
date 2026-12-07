package main

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA573RealPlannerControlled(t *testing.T) {
	dir := os.Getenv("LR275_INPUT")
	if dir == "" {
		t.Fatal("require authentic source release histories")
	}
	// Compact authentic planner scope: same named .c/.h/.md files in both releases.
	a := lr275Read(t, filepath.Join(dir, "curl-8.20.0.tar.gz"), 0)
	b := lr275Read(t, filepath.Join(dir, "curl-8.23.0.tar.gz"), 1)
	by := map[string]lr275File{}
	for _, f := range a {
		by[f.name] = f
	}
	cmpStr := func(a, b lr275File) int { return cmp.Compare(a.name, b.name) }
	slices.SortFunc(b, cmpStr)
	type pair struct{ old, new lr275File }
	var pairs []pair
	for _, f := range b {
		prev, ok := by[f.name]
		if ok && len(prev.data) <= 16<<10 && len(f.data) <= 16<<10 && (f.ext == ".c" || f.ext == ".h" || f.ext == ".md") {
			pairs = append(pairs, pair{prev, f})
		}
	}
	if len(pairs) < 160 {
		t.Fatal("curl exact planner set too small")
	}
	// Even spacing includes docs, lib and src, with no post-result selection.
	var selected []pair
	for i := 0; i < 160; i++ {
		selected = append(selected, pairs[i*len(pairs)/160])
	}
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	for _, discovery := range []string{"sketch", "region"} {
		t.Run(discovery, func(t *testing.T) {
			l := newAuthLab(t)
			for _, p := range selected {
				l.put(p.old.name, p.old.data)
				if p.old.sha != p.new.sha {
					l.put(p.new.name, p.new.data)
				}
			}
			l.exact("initial real source files")
			type candidate struct {
				Target [32]byte
				Single [][32]byte
			}
			for trial := 0; trial < 2; trial++ {
				var list []candidate
				pol := OptimizePolicy{
					Discovery: discovery, Profile: "mixed", Algorithm: "global", MaxEvals: 5000,
					AuthPolicy:  AuthPolicy{Order: "oldest", AllowDelta: true, MinObject: 1024, Candidates: 8, MaxDepth: 2, MaxBases: 1, MinSaving: .05},
					noPlanCache: true,
					observeDiscovery: func(g *rgGraph, v int32, found rgCandSet) {
						c := candidate{Target: g.nodes[v].sha}
						for _, u := range found.singles {
							c.Single = append(c.Single, g.nodes[u].sha)
						}
						list = append(list, c)
					},
				}
				ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				cpu, wall := ma483CPU(t), time.Now()
				report, e := l.s.AuthorityOptimize(ctx, pol)
				elapsed, used := time.Since(wall), ma483CPU(t)-cpu
				runtime.ReadMemStats(&b)
				cancel()
				mustOK(t, e)
				if report.Applied != 0 || report.Failed != 0 || report.Live < 160 || len(list) == 0 || report.Encodes == 0 {
					t.Fatal("fixture did not price a nontrivial read-only native plan")
				}
				slices.SortFunc(list, func(a, b candidate) int { return slices.Compare(a.Target[:], b.Target[:]) })
				choices, e := json.Marshal(list)
				mustOK(t, e)
				picked := slices.Clone(report.Changes)
				slices.SortFunc(picked, func(a, b OptimizeChange) int { return cmp.Compare(a.SHA, b.SHA) })
				result, e := json.Marshal(struct {
					Changes                                     []OptimizeChange
					Bytes, MetaBytes, SurvivorBytes, WriteBytes int64
					Options, Encodes                            int
				}{picked, report.Planned.Bytes, report.Planned.MetaBytes, report.Planned.SurvivorBytes, report.Planned.WriteBytes, report.Options, report.Encodes})
				mustOK(t, e)
				t.Logf("MA562 discovery=%s trial=%d candidateHash=%x planHash=%x targets=%d encodes=%d changes=%d cpuNS=%d wallNS=%d rankNS=%d plannerAllocB=%d allocs=%d", discovery, trial, sha256.Sum256(choices), sha256.Sum256(result), len(list), report.Encodes, len(picked), used.Nanoseconds(), elapsed.Nanoseconds(), int64(report.Discovery.RankSeconds*1e9), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
			l.exact("read-only optimizer did not change the real source files")
		})
	}
}
