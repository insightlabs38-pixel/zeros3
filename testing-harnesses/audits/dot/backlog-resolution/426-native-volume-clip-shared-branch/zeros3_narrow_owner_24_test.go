package main

// Exact owner test helper declarations extracted from zeros3_df49_test.go.
import (
	"testing"
)

func df49Mark(t *testing.T, s *Store, reuse bool) (reachabilityResult, MaintReport) {
	t.Helper()
	return df49MarkDuring(t, s, reuse, nil)
}

func df49MarkDuring(t *testing.T, s *Store, reuse bool, during func()) (reachabilityResult, MaintReport) {
	t.Helper()
	s.maintMu.Lock()
	defer s.maintMu.Unlock()
	ep, err := s.maintBegin()
	mustOK(t, err)
	defer s.maintEnd(ep)
	if during != nil {
		during()
	}
	jEnd, _ := s.journalEnd()
	mans, parts, err := s.journalRoots(ep.jOff, jEnd, ep.jSeq)
	mustOK(t, err)
	opt := defaultMaintOptions()
	opt.reuse = reuse
	var rep MaintReport
	rr, err := s.markLive(ep, &maintMark{ep: ep, mans: mans, parts: parts, jEnd: jEnd}, opt, nil, &rep)
	mustOK(t, err)
	if rr.OK() {
		s.maintPackUsages(s.packSnap(), rr.liveSet()) // as the pass's selection does (verified by df49Verify)
	}
	return rr, rep
}

func df49Verify(t *testing.T) {
	graphUsageVerify = true
	graphUsageMismatch.Store(0)
	graphUsageDeltas.Store(0)
	t.Cleanup(func() {
		t.Logf("pack usages: %d incremental, verified against the full walk", graphUsageDeltas.Load())
		graphUsageVerify = false
		if n := graphUsageMismatch.Load(); n != 0 {
			t.Errorf("%d incremental pack usages differed from the full walk", n)
		}
	})
}

func df49Sets(rr reachabilityResult) (map[[32]byte]int64, map[[32]byte]bool) {
	l := rr.liveSet()
	chunks, mans := map[[32]byte]int64{}, map[[32]byte]bool{}
	for i, k := range l.chunks.keys {
		chunks[k] = l.chunks.lens[i]
	}
	for _, k := range l.manifests.keys {
		mans[k] = true
	}
	if g := l.g; g != nil {
		for i, k := range g.chunks.keys {
			if g.chunks.cnt[i] > 0 {
				chunks[k] = g.chunks.lens[i]
			}
		}
		for i, k := range g.mans.keys {
			if g.mans.cnt[i] > 0 {
				mans[k] = true
			}
		}
	}
	return chunks, mans
}
