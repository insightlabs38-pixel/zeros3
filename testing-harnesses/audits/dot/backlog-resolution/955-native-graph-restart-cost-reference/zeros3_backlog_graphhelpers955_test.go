package main

import "testing"

func graph271Sets(rr reachabilityResult) (map[[32]byte]int64, map[[32]byte]bool) {
	l := rr.liveSet()
	c := map[[32]byte]int64{}
	m := map[[32]byte]bool{}
	for i, k := range l.chunks.keys {
		c[k] = l.chunks.lens[i]
	}
	for _, k := range l.manifests.keys {
		m[k] = true
	}
	if g := l.g; g != nil {
		for i, k := range g.chunks.keys {
			if g.chunks.cnt[i] > 0 {
				c[k] = g.chunks.lens[i]
			}
		}
		for i, k := range g.mans.keys {
			if g.mans.cnt[i] > 0 {
				m[k] = true
			}
		}
	}
	return c, m
}
func graph271Mark(t *testing.T, s *Store, reuse, track bool) (reachabilityResult, MaintReport) {
	t.Helper()
	s.maintMu.Lock()
	defer s.maintMu.Unlock()
	ep, e := s.maintBegin()
	if e != nil {
		t.Fatal(e)
	}
	defer s.maintEnd(ep)
	end, _ := s.journalEnd()
	mans, parts, e := s.journalRoots(ep.jOff, end, ep.jSeq)
	if e != nil {
		t.Fatal(e)
	}
	opt := defaultMaintOptions()
	opt.reuse = reuse
	var rep MaintReport
	var tg *tierTargets
	if track {
		opt.Placement = true
		rep.Placement = &PlacementReport{}
		tg, _ = s.maintPlacementTargets(rep.Placement)
		if tg == nil {
			t.Fatal("tier targets", rep.Placement.PolicyError)
		}
	}
	rr, e := s.markLive(ep, &maintMark{ep: ep, mans: mans, parts: parts, jEnd: end}, opt, tg, &rep)
	if e != nil || !rr.OK() {
		t.Fatal("native mark", e, rr.Issues)
	}
	return rr, rep
}
