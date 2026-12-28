package main

import (
	"bytes"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestBacklogMemoPruneHandoff2684(t *testing.T) {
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
	if a != 0 || b != 0 {
		t.Fatal("retired closure republished", a, b)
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

func TestBacklogMemoCaptureFence2684(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	oldGraph := liveGraphOn
	liveGraphOn = false
	defer func() { liveGraphOn = oldGraph }()
	s, e := openStoreWith(t.TempDir(), true, nsCheckpointDefault(), true)
	must(e)
	defer s.Close()
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	const n = 48
	for i := 0; i < n; i++ {
		key := fmt.Sprintf("root/%03d", i)
		raw := src[i*4096 : (i+1)*4096]
		_, e = s.PutObject("fixture", key, raw, "", nil)
		must(e)
		_, e = s.PutObject("fixture", key, append(bytes.Clone(raw), []byte("\n// later\n")...), "", nil)
		must(e)
	}
	opt := MaintOptions{reuse: true, Wait: time.Second}
	rep, e := s.maintainOnline(t.Context(), opt)
	must(e)
	if !rep.LiveSetOK || s.markMemo.Load() == nil || len(s.markMemo.Load().m) < 2*n {
		t.Fatal("native fallback initial memo", rep.LiveSetOK)
	}
	// Actual native epoch capture, then actual history prune before markLive
	// prepares its memo. Reconcile journal exactly as native maintenance.
	ep, e := s.maintBegin()
	must(e)
	keep := 0
	plan, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "fixture", KeepLast: &keep})
	must(e)
	if len(plan.Versions) != n {
		t.Fatal("actual prune", len(plan.Versions))
	}
	must(s.ApplyHistoryPrune(&plan))
	jEnd, jSeq := s.journalEnd()
	mans, parts, e := s.journalRoots(ep.jOff, jEnd, ep.jSeq)
	must(e)
	rr, e := s.markLive(ep, &maintMark{ep: ep, mans: mans, parts: parts, jEnd: jEnd}, opt, nil, &rep)
	must(e)
	s.maintEnd(ep)
	if !rr.OK() {
		t.Fatal(rr.Issues)
	}
	m := s.markMemo.Load()
	if m == nil || len(m.m) < n {
		t.Fatal("previous filtered healthy memo unnecessarily discarded")
	}
	for _, p := range plan.Versions {
		if m.m[p.manSHA] != nil {
			t.Fatal("retired manifest reinstalled after capture")
		}
	}
	rep, e = s.maintainOnline(t.Context(), opt)
	must(e)
	if !rep.LiveSetOK || s.markMemo.Load() == nil || len(s.markMemo.Load().m) != n {
		t.Fatal("fresh native memo", rep.LiveSetOK)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual pre-memo capture seq=%d reconciled=%d retired=%d preserved filtered=%d fresh=%d", ep.jSeq, jSeq, len(plan.Versions), len(m.m), len(s.markMemo.Load().m))
}
