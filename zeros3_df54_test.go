package main

import (
	"fmt"
	"testing"
	"time"
)

// df54Families writes n versions of one ~96 KiB text under fam<f>/k for each family and returns the last bytes.
func df54Families(t *testing.T, s *Store, fams, n int) [][]byte {
	t.Helper()
	vs := make([][]byte, fams)
	for f := range fams {
		vs[f] = b5Text(uint64(5400+f), 96<<10)
		for v := range n {
			if v > 0 {
				vs[f] = b5Mutate(vs[f], uint64(f*100+v), 6)
			}
			_, err := s.PutObject("b", fmt.Sprintf("fam%d/k", f), vs[f], "application/octet-stream", nil)
			mustOK(t, err)
		}
	}
	return vs
}

// TestDF54ScopedSliceKeepsOtherFamilies (D54-D2): a converged family-scoped slice (pol.scopes, DF27) is not a
// complete pass, so it does not evict the plan-cache entries of families outside its scope. Before DF54 it
// did: the next whole-store pass recomputed every other family's analysis.
func TestDF54ScopedSliceKeepsOtherFamilies(t *testing.T) {
	s, err := openStoreWith(t.TempDir(), true, true, true)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	vs := df54Families(t, s, 3, 3)
	pol := defaultServeOptimizePolicy()
	rep, err := s.AuthorityOptimize(t.Context(), pol)
	mustOK(t, err)
	if rep.Reuse == nil || rep.Reuse.FeatureMisses == 0 {
		t.Fatalf("cold pass did not analyse: %+v", rep.Reuse)
	}
	// a new version of family 1 only, optimized by a scoped slice that converges
	vs[1] = b5Mutate(vs[1], 9101, 6)
	_, err = s.PutObject("b", "fam1/k", vs[1], "application/octet-stream", nil)
	mustOK(t, err)
	sp := pol
	sp.scopes = []optScope{{"b", "fam1/"}}
	rep, err = s.AuthorityOptimize(t.Context(), sp)
	mustOK(t, err)
	if rep.Deferred != 0 {
		t.Fatalf("scoped slice deferred %d", rep.Deferred)
	}
	if rep.Reuse.Evicted != 0 {
		t.Fatalf("scoped slice evicted %d entries", rep.Reuse.Evicted)
	}
	// the whole store again: families 0 and 2 are unchanged, family 1 was just analysed
	rep, err = s.AuthorityOptimize(t.Context(), pol)
	mustOK(t, err)
	// (features of contents whose stored representation changed are re-priced: those misses are inherent)
	if rep.Reuse.OptionMisses != 0 || rep.Reuse.OptionHits == 0 || rep.Reuse.FeatureHits == 0 {
		t.Fatalf("whole pass after a scoped slice recomputed options: %+v", rep.Reuse)
	}
}

// TestDF54SweepAfterRemoval (D54-D3): a maintenance pass that removes contents makes the whole store due; a pass
// that removes nothing does not. The whole-store slice is a complete pass and evicts the removed contents'
// entries. "Removes nothing" is checked on a settled store: under the G1 retire-all hook the first pass after an
// optimize also collects the bodies the optimize replaced, which is a removal and does sweep.
func TestDF54SweepAfterRemoval(t *testing.T) {
	s, err := openStoreWith(t.TempDir(), true, true, true)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	df54Families(t, s, 2, 3)
	pol := defaultServeOptimizePolicy()
	_, err = s.AuthorityOptimize(t.Context(), pol)
	mustOK(t, err)
	now := time.Unix(1_700_000_000, 0)
	q := newOptSched(pol, time.Second, time.Hour, 0)
	q.now = func() time.Time { return now }
	q.s = s // not attached: nothing is due yet
	r := &maintRunner{s: s, opt: defaultMaintOptions(), keepLast: -1}
	df54Settle(t, r)
	r.sched = q
	r.passWith(t.Context(), true)
	if q.all != nil || q.st.Sweeps != 0 {
		t.Fatalf("a pass that removed nothing made the store due (sweeps %d)", q.st.Sweeps)
	}
	// family 0 is deleted: its current object and history go
	mustOK(t, s.DeleteObject("b", "fam0/k"))
	r.keepLast = 0
	r.passWith(t.Context(), true)
	if r.last == nil || r.last.ManifestsDeleted+r.last.AuthBodiesDeleted == 0 {
		t.Fatalf("the pass removed no manifests: %+v", r.last)
	}
	if q.all == nil || q.st.Sweeps != 1 {
		t.Fatalf("removal did not make the whole store due (sweeps %d)", q.st.Sweeps)
	}
	scopes, whole, _, ok := q.take()
	if ok {
		t.Fatalf("due before the settle time: %v %v", scopes, whole)
	}
	now = now.Add(2 * time.Second)
	if _, whole, _, ok = q.take(); !ok || !whole {
		t.Fatalf("whole store not due after settle: ok %v whole %v", ok, whole)
	}
	rep, err := s.AuthorityOptimize(t.Context(), pol)
	mustOK(t, err)
	if rep.Reuse == nil || rep.Reuse.Evicted == 0 {
		t.Fatalf("complete pass after removal evicted nothing: %+v", rep.Reuse)
	}
	// a second pass with nothing removed does not sweep again
	q.finish(nil, true, optConverged, 0, &OptSliceReport{})
	r.sched = nil
	df54Settle(t, r)
	r.sched = q
	r.passWith(t.Context(), true)
	if q.all != nil || q.st.Sweeps != 1 {
		t.Fatalf("sweep without removal (sweeps %d)", q.st.Sweeps)
	}
}

// df54Settle runs passes (without a scheduler) until one removes nothing.
func df54Settle(t *testing.T, r *maintRunner) {
	t.Helper()
	for range 4 {
		r.passWith(t.Context(), true)
		if r.last != nil && r.last.ManifestsDeleted+r.last.AuthBodiesDeleted == 0 {
			return
		}
	}
	t.Fatalf("store did not settle: %+v", r.last)
}
