package main

import (
	"bytes"
	"crypto/sha256"
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

// df41Versions returns three related versions of a 256 KiB object: each edits a few spans of the last.
func df41Versions(seed uint64) [3][]byte {
	r := rand.New(rand.NewPCG(seed, 41))
	a := make([]byte, 256<<10)
	for i := range a {
		a[i] = byte(r.IntN(256))
	}
	var vs [3][]byte
	vs[0] = a
	for k := 1; k < 3; k++ {
		v := slices.Clone(vs[k-1])
		for j := 0; j < 6; j++ {
			off := r.IntN(len(v) - 64)
			for i := range 64 {
				v[off+i] = byte(r.IntN(256))
			}
		}
		vs[k] = v
	}
	return vs
}

// df41Store opens a maintained store with a DF27 scheduler on a virtual clock and a runner that does
// not prune by itself.
func df41Store(t *testing.T) (*Store, *optSched, *df27Clock, *maintRunner) {
	t.Helper()
	s, err := openStoreWith(t.TempDir(), true, true, true)
	mustOK(t, err)
	t.Cleanup(func() { s.Close() })
	mustOK(t, s.CreateBucket("b"))
	clock := &df27Clock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	q := newOptSched(defaultServeOptimizePolicy(), time.Minute, time.Hour, 0)
	q.now = clock.now
	q.attach(s)
	q.mu.Lock()
	q.all = nil
	q.mu.Unlock()
	return s, q, clock, &maintRunner{s: s, opt: defaultMaintOptions(), keepLast: -1, sched: q}
}

func df41Due(t *testing.T, r *maintRunner, c *df27Clock) {
	t.Helper()
	for range 2 { // what the first hour published is looked at once more (DF171)
		c.add(time.Hour)
		for r.optimizeDue(t.Context()) {
		}
	}
}

func df41Form(t *testing.T, s *Store, data []byte) *authRecord {
	t.Helper()
	rec, err := s.authLoad(sha256.Sum256(data))
	mustOK(t, err)
	if rec == nil {
		t.Fatalf("no record for %x", sha256.Sum256(data))
	}
	return rec
}

func df41ReadAll(t *testing.T, s *Store, key string, want ...[]byte) {
	t.Helper()
	_, got, err := s.GetObject("b", key)
	mustOK(t, err)
	if !bytes.Equal(got, want[len(want)-1]) {
		t.Fatal("current version differs")
	}
	vers, _, err := s.ListVersions("b", key)
	mustOK(t, err)
	if len(vers) != len(want)-1 {
		t.Fatalf("%d historical versions, want %d", len(vers), len(want)-1)
	}
	for i, v := range vers {
		man, err := s.readVerifiedManifest(v.manifestUUID, v.manifestSHA256)
		mustOK(t, err)
		b, err := s.readManifestRange(man, byteRange{0, man.TotalLength - 1})
		mustOK(t, err)
		if !bytes.Equal(b, want[i]) {
			t.Fatalf("historical version %d differs", i)
		}
	}
}

// TestDF41ReleaseAfterCollection: a pruned version's record, not yet collected, names a retained version
// as its base at depth 1, so that version must stay a root. The slice keeps the constraint (it never
// publishes the released plan) but reports the blocked partition with the released start's gap, net of
// transition writes and read cost. The maintenance pass that collects the record makes the family due
// again, and the next slice publishes the released plan. Every retained version reads back exactly.
func TestDF41ReleaseAfterCollection(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline") // DF41: asserts the CDC-then-delta forms a fresh store plans; the hook already published a record per object
	s, q, c, r := df41Store(t)
	vs := df41Versions(1)
	const key = "fam/obj"
	for _, v := range vs[:2] {
		_, err := s.PutObject("b", key, v, "application/octet-stream", nil)
		mustOK(t, err)
	}
	df41Due(t, r, c)
	if f := df41Form(t, s, vs[0]); f.Form != authFormDelta || f.Depth != 1 || f.Bases[0].SHA != sha256.Sum256(vs[1]) {
		t.Fatalf("v0 not a delta of v1: form %d depth %d", f.Form, f.Depth)
	}
	_, err := s.PutObject("b", key, vs[2], "application/octet-stream", nil)
	mustOK(t, err)
	keep := 1
	res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: key, KeepLast: &keep})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&res))
	if res.VersionsPruned != 1 {
		t.Fatalf("pruned %d", res.VersionsPruned)
	}
	// The slice runs before any collection: v0's record still names v1 at depth 1.
	pol := q.pol
	pol.Apply = false
	rep, err := s.AuthorityOptimize(t.Context(), pol)
	mustOK(t, err)
	if len(rep.Blocked) != 1 || !slices.Equal(rep.Blocked[0].Keys, []string{key}) || len(rep.Blocked[0].Records) != 1 {
		t.Fatalf("blocked: %+v", rep.Blocked)
	}
	b := rep.Blocked[0]
	if b.Bytes <= 0 || b.Gap <= 0 || b.Gap >= float64(b.Bytes) {
		t.Fatalf("released start must save bytes net of transition writes and reads: %+v", b)
	}
	// Pricing the released start leaves the graph's outside depths as they were.
	g, err := s.rgBuild(t.Context(), pol.norm())
	mustOK(t, err)
	mustOK(t, g.generate(t.Context()))
	g.markSurvivors()
	g.partition()
	e, _ := g.solve(pol.Algorithm, pol.ReadWeight)
	before := make([]int, len(g.nodes))
	for i, nd := range g.nodes {
		before[i] = nd.extDep
	}
	sel := slices.Clone(e.sel)
	if bs := g.releaseGaps(e); len(bs) != 1 {
		t.Fatalf("released partitions: %d", len(bs))
	}
	for i, nd := range g.nodes {
		if nd.extDep != before[i] {
			t.Fatalf("node %d outside depth %d after pricing, was %d", i, nd.extDep, before[i])
		}
	}
	if !slices.Equal(sel, e.sel) {
		t.Fatal("pricing the released start changed the plan")
	}
	g.close()
	df41Due(t, r, c)
	if l := q.status().Last; l == nil || l.Changes != 0 || l.Failed != 0 {
		t.Fatalf("blocked slice: %+v", l)
	}
	if f := df41Form(t, s, vs[1]); f.Depth != 0 {
		t.Fatalf("a slice published past an outside record's depth: v1 depth %d", f.Depth)
	}
	if st := q.status(); st.Blocked != 1 || st.Released != 0 {
		t.Fatalf("scheduler: %+v", st)
	}
	r.pass(t.Context())
	if st := q.status(); st.Blocked != 0 || st.Released != 1 || st.PendingFams != 1 {
		t.Fatalf("after collection: %+v", st)
	}
	df41Due(t, r, c)
	if f := df41Form(t, s, vs[1]); f.Form != authFormDelta || f.Bases[0].SHA != sha256.Sum256(vs[2]) {
		t.Fatalf("released plan not published: v1 form %d depth %d", f.Form, f.Depth)
	}
	df41ReadAll(t, s, key, vs[1], vs[2])
	r.pass(t.Context())
	df41ReadAll(t, s, key, vs[1], vs[2])
	if st := q.status(); st.Blocked != 0 || st.PendingFams != 0 {
		t.Fatalf("converged: %+v", st)
	}
}

// TestDF41ReleaseRules: a blocker whose record still exists releases nothing (no stale verdict), a gone
// one releases its families once, an error keeps it, and the table is bounded.
func TestDF41ReleaseRules(t *testing.T) {
	q, _ := df27Sched(time.Minute, time.Hour)
	q.attach(&Store{})
	q.all = nil
	x, y := [32]byte{1}, [32]byte{2}
	sa, sb := optScope{Bucket: "b", Prefix: "a/"}, optScope{Bucket: "b", Prefix: "c/"}
	q.block([]OptimizeBlock{{scopes: []optScope{sa}, shas: [][32]byte{x}}, {scopes: []optScope{sa, sb}, shas: [][32]byte{x, y}}})
	if st := q.status(); st.Blocked != 2 || st.PendingFams != 0 {
		t.Fatalf("block: %+v", st)
	}
	q.release(func([32]byte) (bool, error) { return false, nil })
	if st := q.status(); st.Blocked != 2 || st.PendingFams != 0 || st.Released != 0 {
		t.Fatalf("present records released: %+v", st)
	}
	q.release(func(sha [32]byte) (bool, error) {
		if sha == y {
			return true, errTestDF41
		}
		return sha == x, nil
	})
	if st := q.status(); st.Blocked != 1 || st.PendingFams != 2 || st.Released != 2 {
		t.Fatalf("release: %+v", st)
	}
	q.release(func([32]byte) (bool, error) { return true, nil })
	if st := q.status(); st.Blocked != 0 || st.Released != 4 {
		t.Fatalf("second release: %+v", st)
	}
	q.limit = 1
	q.block([]OptimizeBlock{{scopes: []optScope{sa}, shas: [][32]byte{x, y}}})
	if st := q.status(); st.Blocked != 1 {
		t.Fatalf("bound: %+v", st)
	}
}

var errTestDF41 = bytes.ErrTooLarge

// TestDF41PruneNotes: a history prune makes the pruned key's family due; a prune that removes nothing
// does not.
func TestDF41PruneNotes(t *testing.T) {
	s, q, c, r := df41Store(t)
	vs := df41Versions(2)
	for _, v := range vs {
		_, err := s.PutObject("b", "p/obj", v, "application/octet-stream", nil)
		mustOK(t, err)
	}
	df41Due(t, r, c)
	if st := q.status(); st.PendingFams != 0 {
		t.Fatalf("pending after slices: %+v", st)
	}
	keep := 2
	res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: "p/obj", KeepLast: &keep})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&res))
	if st := q.status(); st.PendingFams != 0 {
		t.Fatalf("empty prune noted: %+v", st)
	}
	keep = 0
	res, err = s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: "p/obj", KeepLast: &keep})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&res))
	if st := q.status(); st.PendingFams != 1 {
		t.Fatalf("prune not noted: %+v", st)
	}
	df41Due(t, r, c)
	r.pass(t.Context())
	df41ReadAll(t, s, "p/obj", vs[2])
}

// TestDF41SharedOpenAfterFormatRaise: a read-only open loads FORMAT.json, then the live owner raises the
// compact-journal feature and writes its first compact frame before the reader replays the journal. The
// reader must adopt the raised format (same store, supported) and serve the acknowledged object; before
// DF41 it failed with "compact PUT lacks its required format markers" (TestFB01SharedOpenDuringWrites,
// 15 of 200 runs under load on the DF40 engine).
func TestDF41SharedOpenAfterFormatRaise(t *testing.T) {
	dir := t.TempDir()
	w, err := OpenStore(dir)
	mustOK(t, err)
	defer w.Close()
	mustOK(t, w.CreateBucket("b"))
	// DF73: a new store's first PUT raises journalcompact2 (ZJP2) instead.
	compactFenced := func(f storeFormat) bool {
		return f.compactPutAllowed() || slices.Contains(f.Features, journalCompact2Feature)
	}
	if f, err := readStoreFormat(dir); err != nil || compactFenced(f) {
		t.Fatalf("precondition: a fresh store must not allow compact frames yet (%v)", err)
	}
	fired := false
	testHook = func(p string) {
		if p == hookOpenAfterFormat && !fired {
			fired = true
			if _, err := w.PutObject("b", "k", []byte("acknowledged"), "text/plain", nil); err != nil {
				t.Error(err)
			}
		}
	}
	defer func() { testHook = nil }()
	r, err := OpenStoreShared(dir)
	testHook = nil
	if !fired {
		t.Fatal("hook did not fire")
	}
	if f, ferr := readStoreFormat(dir); ferr != nil || !compactFenced(f) {
		t.Fatalf("the owner's PUT did not raise the compact feature (%v)", ferr)
	}
	mustOK(t, err)
	defer r.Close()
	_, got, err := r.GetObject("b", "k")
	mustOK(t, err)
	if string(got) != "acknowledged" {
		t.Fatalf("got %q", got)
	}
}
