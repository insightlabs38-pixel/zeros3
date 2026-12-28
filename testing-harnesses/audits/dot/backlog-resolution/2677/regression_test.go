package main

import (
	"bytes"
	"fmt"
	"os"
	"testing"
)

func TestBacklogMemoPruneHandoff2677(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	root := t.TempDir()
	s, e := openStoreWith(root, true, nsCheckpointDefault(), true)
	must(e)
	defer s.Close()
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	const n = 96
	bodies := make([][]byte, n)
	for i := 0; i < n; i++ {
		old := src[i*8192 : (i+1)*8192]
		key := fmt.Sprintf("source/%03d", i)
		_, e = s.PutObject("fixture", key, old, "", nil)
		must(e)
		bodies[i] = append(bytes.Clone(old), []byte("\n// later native version\n")...)
		_, e = s.PutObject("fixture", key, bodies[i], "", nil)
		must(e)
	}
	// No maintenance publication: exercise the exact fallback memo handoff
	// around real native scans and prune, with a deterministic interleaving.
	first := s.markMemoFor(MaintOptions{reuse: true})
	rr, e := s.reachabilityScanOpts(reachOpts{memo: first})
	must(e)
	if !rr.OK() {
		t.Fatal(rr.Issues)
	}
	s.markMemoDone(first, &rr)
	pending := s.markMemoFor(MaintOptions{reuse: true})
	rr, e = s.reachabilityScanOpts(reachOpts{memo: pending})
	must(e)
	if !rr.OK() {
		t.Fatal(rr.Issues)
	}
	keep := 0
	plan, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "fixture", KeepLast: &keep})
	must(e)
	if len(plan.Versions) != n {
		t.Fatal("prune cohort", len(plan.Versions))
	}
	actual := 0
	for _, v := range plan.Versions {
		if pending.next.m[v.manSHA] != nil {
			actual++
		}
	}
	if actual != n {
		t.Fatal("old native entries", actual)
	}
	must(s.ApplyHistoryPrune(&plan))
	count := func(m *markMemo) (n int, b int64) {
		if m != nil {
			for _, v := range plan.Versions {
				if x := m.m[v.manSHA]; x != nil {
					n++
					b += markMemoCost(x)
				}
			}
		}
		return
	}
	a, ab := count(s.markMemo.Load())
	s.markMemoDone(pending, &rr)
	b, bb := count(s.markMemo.Load())
	if a != 0 || b != n {
		t.Fatal("old owner handoff", a, b)
	}
	next := s.markMemoFor(MaintOptions{reuse: true})
	fresh, e := s.reachabilityScanOpts(reachOpts{memo: next})
	must(e)
	if !fresh.OK() {
		t.Fatal(fresh.Issues)
	}
	s.markMemoDone(next, &fresh)
	c, cb := count(s.markMemo.Load())
	if c != 0 {
		t.Fatal("next fresh scan", c)
	}
	for i, want := range bodies {
		_, got, e := s.GetObject("fixture", fmt.Sprintf("source/%03d", i))
		must(e)
		if !bytes.Equal(got, want) {
			t.Fatal(i)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual %d pruned native manifest closures immediately=%d/%dB after prior mark publication=%d/%dB after next scan=%d/%dB; native full current and deep exact", len(plan.Versions), a, ab, b, bb, c, cb)
}
