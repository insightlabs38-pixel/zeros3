package main

// DF34: root-aware discovery (audit F18-010). Under -order newest a key's newest version stays CDC; it is
// offered to every older version of the key as a base even when pairwise ranking leaves it out.

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

// df34Hub stores one key whose middle version is the best base of the oldest (a hub), so a one-base
// shortlist of the oldest names the hub and not the key's root (the newest).
func df34Hub(t *testing.T) *authLab {
	l := newAuthLab(t)
	hub := b5Text(3401, 256<<10)
	old := b5Mutate(hub, 3402, 6)
	newest := b5Mutate(hub, 3403, 40)
	l.put("k", old)
	l.put("k", hub)
	l.put("k", newest)
	l.put("other", b5Text(3404, 64<<10))
	l.reclaim()
	return l
}

func df34Discovery(t *testing.T, l *authLab, p OptimizePolicy) (map[[32]byte][][32]byte, *rgGraph, OptimizeReport) {
	t.Helper()
	found := map[[32]byte][][32]byte{}
	var graph *rgGraph
	p.observeDiscovery = func(g *rgGraph, v int32, cs rgCandSet) {
		graph = g
		for _, u := range cs.singles {
			found[g.nodes[v].sha] = append(found[g.nodes[v].sha], g.nodes[u].sha)
		}
	}
	rep, err := l.s.AuthorityOptimize(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	return found, graph, rep
}

func TestDF34RootCandidate(t *testing.T) {
	l := df34Hub(t)
	pol := OptimizePolicy{AllowDelta: true, Order: "newest", Candidates: 1}
	off := pol
	off.noRootCand = true
	fOff, gOff, rOff := df34Discovery(t, l, off)
	fOn, g, rOn := df34Discovery(t, l, pol)
	if gOff == nil || g == nil {
		t.Fatal("discovery not observed")
	}
	var root, oldest int32 = -1, -1
	for i, nd := range g.nodes {
		if nd.obj == nil || nd.obj.key != "k" {
			continue
		}
		if nd.newest {
			root = int32(i)
		} else if oldest < 0 || nd.obj.t.Before(g.nodes[oldest].obj.t) {
			oldest = int32(i)
		}
	}
	if root < 0 || oldest < 0 {
		t.Fatal("key k has no forced root")
	}
	rs, os := g.nodes[root].sha, g.nodes[oldest].sha
	if slices.Contains(fOff[os], rs) {
		t.Fatalf("control: the one-base shortlist already holds the root: %x", fOff[os])
	}
	if !slices.Contains(fOn[os], rs) || len(fOn[os]) != len(fOff[os])+1 {
		t.Fatalf("root not offered once beyond the shortlist: off %d on %d", len(fOff[os]), len(fOn[os]))
	}
	if _, ok := fOn[rs]; ok {
		t.Fatal("the forced root itself was given candidates")
	}
	if rOn.Discovery.RootCandidates == 0 || rOff.Discovery.RootCandidates != 0 {
		t.Fatalf("root_candidates off %d on %d", rOff.Discovery.RootCandidates, rOn.Discovery.RootCandidates)
	}
	// an option over the root exists for the oldest version
	var over bool
	for _, o := range g.nodes[oldest].opts {
		over = over || slices.Equal(o.bases, []int32{root})
	}
	if !over {
		t.Fatal("no option encodes the oldest version against the root")
	}
	if rOn.Planned.Objective > rOff.Planned.Objective+1 {
		t.Fatalf("more candidates planned worse: %.0f > %.0f", rOn.Planned.Objective, rOff.Planned.Objective)
	}
	// a shortlist that already holds the root gains nothing
	wide := pol
	wide.Candidates = 4
	if _, _, rep := df34Discovery(t, l, wide); rep.Discovery.RootCandidates != 0 {
		t.Fatalf("root added twice: %d", rep.Discovery.RootCandidates)
	}
	// archive order has no forced root
	arch := pol
	arch.Order = "oldest"
	if _, _, rep := df34Discovery(t, l, arch); rep.Discovery.RootCandidates != 0 {
		t.Fatalf("root offered under archive order: %d", rep.Discovery.RootCandidates)
	}
	pol.Apply = true
	if _, _, rep := df34Discovery(t, l, pol); rep.Failed != 0 {
		t.Fatalf("publication failed: %+v", rep.Changes)
	}
	l.offline(func() {})
	l.verifyOK("DF34 root candidate")
	l.exact("DF34 root candidate")
}

// TestDF34GraceKeepsTimedOutEpoch (Dot MA17-001): a grace period that timed out stays pending. The next wait
// must still cover the operation that entered before the first one, not only the operations since.
func TestDF34GraceKeepsTimedOutEpoch(t *testing.T) {
	var g opGate
	ctx := context.Background()
	a := g.enter() // an operation older than the first grace period
	if err := g.wait(ctx, time.Millisecond); !errors.Is(err, errMaintWait) {
		t.Fatalf("first wait: %v, want errMaintWait", err)
	}
	b := g.enter() // entered after the first wait, already finished
	g.exit(b)
	if err := g.wait(ctx, 5*time.Millisecond); !errors.Is(err, errMaintWait) {
		t.Fatalf("second wait returned %v while the older operation is still running", err)
	}
	g.exit(a)
	if err := g.wait(ctx, time.Second); err != nil {
		t.Fatalf("wait after every operation exited: %v", err)
	}
	if g.pending != nil {
		t.Fatal("a drained grace period stayed pending")
	}
	// cancellation keeps the pending period too
	c := g.enter()
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	if err := g.wait(cctx, time.Second); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled wait: %v", err)
	}
	if err := g.wait(ctx, time.Millisecond); !errors.Is(err, errMaintWait) {
		t.Fatalf("wait with the operation still running: %v", err)
	}
	g.exit(c)
	if err := g.wait(ctx, time.Second); err != nil {
		t.Fatal(err)
	}
}
