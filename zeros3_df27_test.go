package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// df27Clock is a virtual clock for the scheduler's rules.
type df27Clock struct{ t time.Time }

func (c *df27Clock) now() time.Time      { return c.t }
func (c *df27Clock) add(d time.Duration) { c.t = c.t.Add(d) }
func df27Sched(settle, maxDelay time.Duration) (*optSched, *df27Clock) {
	c := &df27Clock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	q := newOptSched(OptimizePolicy{}, settle, maxDelay, 0)
	q.now = c.now
	return q, c
}

func df27Take(t *testing.T, q *optSched) ([]optScope, bool, bool) {
	t.Helper()
	sc, whole, _, ok := q.take()
	return sc, whole, ok
}

// TestDF27SchedulerRules checks the scheduling rules under a virtual clock:
// reconstruction after open, settle, the maximum delay of a family that never
// goes quiet, changes during a slice, deferred work, failures, the duty gap and
// the bounded table.
func TestDF27SchedulerRules(t *testing.T) {
	q, c := df27Sched(10*time.Minute, time.Hour)
	q.attach(&Store{})
	if _, _, ok := df27Take(t, q); ok {
		t.Fatal("whole store due before settling")
	}
	c.add(10 * time.Minute)
	sc, whole, ok := df27Take(t, q)
	if !ok || !whole || sc != nil {
		t.Fatalf("after open: %v %v %v", sc, whole, ok)
	}
	q.finish(sc, whole, optConverged, time.Second, &OptSliceReport{})
	if st := q.status(); st.PendingWhole || st.PendingFams != 0 {
		t.Fatalf("converged whole slice left %+v", st)
	}

	// A busy family and a family that goes quiet.
	a, b := nsKey("b", "busy/v"), nsKey("b", "quiet/v")
	q.note(a, 100)
	q.note(b, 200)
	q.note(nsKey("b", "quiet/w"), 1)
	if st := q.status(); st.PendingFams != 2 || st.PendingBytes != 301 {
		t.Fatalf("families: %+v", st)
	}
	for range 5 { // busy changes every 5 minutes; quiet settles after 10
		c.add(5 * time.Minute)
		q.note(a, 100)
		sc, _, ok := df27Take(t, q)
		if c.t.Sub(time.Date(2026, 1, 1, 0, 10, 0, 0, time.UTC)) < 10*time.Minute {
			if ok {
				t.Fatalf("due before settle: %v", sc)
			}
			continue
		}
		if !ok || !slices.Equal(sc, []optScope{{"b", "quiet/"}}) {
			t.Fatalf("quiet family not due alone: %v %v", sc, ok)
		}
		q.finish(sc, false, optConverged, time.Second, &OptSliceReport{})
		break
	}
	if st := q.status(); st.PendingFams != 1 {
		t.Fatalf("pending after quiet slice: %+v", st)
	}
	// Quiet-only would starve busy; the maximum delay serves it.
	for c.t.Add(5*time.Minute).Sub(time.Date(2026, 1, 1, 0, 10, 0, 0, time.UTC)) < time.Hour {
		c.add(5 * time.Minute)
		q.note(a, 100)
		if sc, _, ok := df27Take(t, q); ok {
			t.Fatalf("busy due early at %v: %v", c.t, sc)
		}
	}
	c.add(5 * time.Minute)
	sc, _, ok = df27Take(t, q)
	if !ok || !slices.Equal(sc, []optScope{{"b", "busy/"}}) {
		t.Fatalf("busy family not due at the maximum delay: %v %v", sc, ok)
	}
	// A change during the slice keeps the family pending from that change on.
	c.add(time.Minute)
	q.note(a, 7)
	q.finish(sc, false, optConverged, time.Minute, &OptSliceReport{})
	st := q.status()
	if st.PendingFams != 1 || st.PendingBytes != 7 || st.OldestPending != 0 {
		t.Fatalf("change during slice: %+v", st)
	}
	// Deferred work stays due; the duty gap delays the next slice.
	q.duty = 25
	c.add(time.Hour)
	sc, _, ok = df27Take(t, q)
	if !ok {
		t.Fatal("not due")
	}
	q.finish(sc, false, optDeferred, time.Minute, &OptSliceReport{Deferred: 3})
	if _, _, ok := df27Take(t, q); ok {
		t.Fatal("no duty gap after a deferred slice")
	}
	if at, ok := q.nextDue(); !ok || at.Sub(time.Now()) < 2*time.Minute || at.Sub(time.Now()) > 4*time.Minute {
		t.Fatalf("next due in %v", at.Sub(time.Now()))
	}
	c.add(3 * time.Minute)
	sc, _, ok = df27Take(t, q)
	if !ok {
		t.Fatal("deferred work not resumed after the gap")
	}
	// A failed slice backs off and keeps its work.
	q.finish(sc, false, optFailed, time.Second, &OptSliceReport{Error: "x"})
	if _, _, ok := df27Take(t, q); ok {
		t.Fatal("no backoff after failure")
	}
	c.add(time.Minute)
	sc, _, ok = df27Take(t, q)
	if !ok {
		t.Fatal("failed work not retried")
	}
	q.finish(sc, false, optConverged, time.Second, &OptSliceReport{})
	if st := q.status(); st.PendingFams != 0 || st.Failures != 1 || st.DeferredSlices != 1 {
		t.Fatalf("after retry: %+v", st)
	}
	// The table is bounded: past the limit it collapses into the whole store.
	q.limit = 8
	for i := range 20 {
		q.note(nsKey("b", fmt.Sprintf("f%d/x", i)), 1)
	}
	if st := q.status(); !st.PendingWhole || st.PendingFams > 8 || st.PendingBytes != 20 || st.Overflows == 0 {
		t.Fatalf("overflow: %+v", st)
	}
	c.add(10 * time.Minute)
	sc, whole, ok = df27Take(t, q)
	if !ok || !whole {
		t.Fatal("collapsed table is not one whole-store slice")
	}
	q.finish(sc, whole, optConverged, time.Second, &OptSliceReport{})
	if st := q.status(); st.PendingWhole || st.PendingFams != 0 {
		t.Fatalf("after whole slice: %+v", st)
	}
	// Top-level keys scope their bucket.
	if sc := optScopeOf(nsKey("b", "top")); sc != (optScope{"b", ""}) {
		t.Fatal(sc)
	}
}

// df27Store opens a maintained store with the optimizer scheduled.
func df27Store(t *testing.T, dir string, settle, maxDelay time.Duration, work int64) (*Store, *optSched) {
	t.Helper()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	pol := defaultServeOptimizePolicy()
	pol.WorkBudget = work
	q := newOptSched(pol, settle, maxDelay, 0)
	opt := defaultMaintOptions()
	opt.Wait = 30 * time.Second
	mustOK(t, s.startMaintenanceWith(opt, 0, -1, q))
	t.Cleanup(s.stopMaintenance) // runs before TempDir removal, also on a failed test
	return s, q
}

// df27Drain waits until nothing is pending or running. It fails when no slice
// finishes within limit (a stall), or when the whole drain exceeds limit
// (no convergence; 10x limit under the race detector, where a progressing
// drain is that much slower, so an instrumented build is not mistaken for a
// stuck scheduler and a normal build keeps its original bound).
func df27Drain(t *testing.T, s *Store, q *optSched, limit time.Duration) OptSchedStatus {
	t.Helper()
	end := time.Now().Add(limit)
	if testRace {
		end = time.Now().Add(10 * limit)
	}
	deadline, slices := time.Now().Add(limit), ^uint64(0)
	for time.Now().Before(deadline) && time.Now().Before(end) {
		st := q.status()
		ms := s.maintenanceStatus()
		if !st.Running && !ms.Running && st.PendingFams == 0 && !st.PendingWhole {
			return st
		}
		if st.Slices != slices {
			deadline, slices = time.Now().Add(limit), st.Slices
		}
		time.Sleep(20 * time.Millisecond)
	}
	st := q.status()
	t.Fatalf("scheduler did not drain: %+v\nlast %+v reuse %+v", st, st.Last, st.Last.Reuse)
	return OptSchedStatus{}
}

// TestDF27OnlineOptimizeChurn runs the scheduled optimizer and maintenance on
// a live store while signed clients write new versions, read and delete. Every
// read must return bytes some writer sent for that key; afterwards every live
// key reads back its last acknowledged version, deep verify passes, and a
// restart re-checks the whole store once without changing anything.
func TestDF27OnlineOptimizeChurn(t *testing.T) {
	planEveryFamily(t)
	g1CDCSpecific(t, "hook") // DF39: the hook publishes a body record at every commit, racing the serving optimizer's transitions of the same content (stale generation, depth refusals); production has no commit-time publisher
	dir := t.TempDir()
	s, q := df27Store(t, dir, 30*time.Millisecond, 150*time.Millisecond, 8<<20)
	mustOK(t, s.CreateBucket("b"))
	c, stopHTTP := newDF20Client(t, s, 8)
	const fams = 4
	base := make([][]byte, fams)
	for f := range fams {
		base[f] = b5Text(uint64(2700+f), 96<<10)
	}
	var mu sync.Mutex
	sent := map[string][][]byte{} // every body a writer sent, per key
	acked := map[string][]byte{}  // the last acknowledged body; nil once deleted
	var bad atomic.Value
	fail := func(err error) { bad.CompareAndSwap(nil, err) }
	var wg sync.WaitGroup
	stop := make(chan struct{})
	for f := range fams {
		wg.Add(1)
		go func() { // one writer per family: ordered versions, occasional deletes
			defer wg.Done()
			rnd := rand.New(rand.NewPCG(uint64(f), 27))
			v := base[f]
			for i := 0; ; i++ {
				select {
				case <-stop:
					return
				default:
				}
				key := fmt.Sprintf("fam%d/k%d", f, rnd.IntN(2))
				if rnd.IntN(10) == 0 {
					if _, _, err := c.do("DELETE", "/b/"+key, nil); err != nil {
						fail(err)
						return
					}
					mu.Lock()
					acked[key] = nil
					mu.Unlock()
					continue
				}
				v = b5Mutate(v, uint64(f*1000+i), 6)
				mu.Lock()
				sent[key] = append(sent[key], v)
				mu.Unlock()
				if err := c.put(key, v, 0); err != nil {
					fail(err)
					return
				}
				mu.Lock()
				acked[key] = v
				mu.Unlock()
				time.Sleep(time.Duration(50+rnd.IntN(100)) * time.Millisecond)
			}
		}()
	}
	var reads atomic.Int64
	for r := range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rnd := rand.New(rand.NewPCG(uint64(r), 72))
			for {
				select {
				case <-stop:
					return
				default:
				}
				key := fmt.Sprintf("fam%d/k%d", rnd.IntN(fams), rnd.IntN(2))
				got, _, err := c.do("GET", "/b/"+key, nil)
				if err != nil {
					continue // not yet written, or deleted
				}
				mu.Lock()
				ok := slices.ContainsFunc(sent[key], func(b []byte) bool { return bytes.Equal(b, got) })
				mu.Unlock()
				if !ok {
					fail(fmt.Errorf("GET %s returned %d bytes no writer sent", key, len(got)))
					return
				}
				reads.Add(1)
			}
		}()
	}
	time.Sleep(3 * time.Second)
	close(stop)
	wg.Wait()
	if err, _ := bad.Load().(error); err != nil {
		t.Fatal(err)
	}
	st := df27Drain(t, s, q, 2*time.Minute)
	ms := s.maintenanceStatus()
	recs, err := s.authFiles()
	mustOK(t, err)
	t.Logf("reads %d, slices %d (converged %d, deferred %d, failures %d), max waited %.2fs, passes %d, records %d",
		reads.Load(), st.Slices, st.Converged, st.DeferredSlices, st.Failures, st.MaxWaited, ms.Passes, len(recs))
	if st.Slices < 2 || st.Failures != 0 || ms.Passes == 0 || len(recs) == 0 || reads.Load() == 0 {
		t.Fatalf("scheduler did not optimize under load: %+v passes %d records %d", st, ms.Passes, len(recs))
	}
	check := func(stage string) {
		t.Helper()
		for key, want := range acked {
			got, _, err := c.do("GET", "/b/"+key, nil)
			switch {
			case want == nil && err == nil:
				t.Fatalf("%s: deleted %s reads back", stage, key)
			case want != nil && (err != nil || !bytes.Equal(got, want)):
				t.Fatalf("%s: %s: %v (%d bytes, want %d)", stage, key, err, len(got), len(want))
			}
		}
		res, err := s.Verify(true)
		if err != nil || !res.OK() {
			t.Fatalf("%s: deep verify: %v %v", stage, err, res.Issues)
		}
	}
	check("after churn")
	stopHTTP()
	s.stopMaintenance()
	mustOK(t, s.Close())

	// Restart: the whole store is due once; a converged store changes nothing.
	s, q = df27Store(t, dir, 30*time.Millisecond, 150*time.Millisecond, 0)
	defer func() { s.stopMaintenance(); s.Close() }()
	if st := q.status(); !st.PendingWhole {
		t.Fatalf("restart did not reconstruct pending work: %+v", st)
	}
	c, stopHTTP = newDF20Client(t, s, 2)
	defer stopHTTP()
	st = df27Drain(t, s, q, time.Minute)
	// "keep-pin -> cdc" entries whose chunks are packed are reported but publish nothing.
	if st.Slices != 1 || st.Last == nil || !st.Last.Whole || st.Last.Applied+st.Last.Retired+st.Last.Failed != 0 {
		t.Fatalf("restart slice: %+v last %+v", st, st.Last)
	}
	check("after restart")
}

// TestDF27ShutdownDuringSlice cancels a slice mid-flight: the runner stops
// promptly, the store verifies, and the next start converges.
func TestDF27ShutdownDuringSlice(t *testing.T) {
	planEveryFamily(t)
	dir := t.TempDir()
	s, q := df27Store(t, dir, time.Hour, 0, 0)
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{}
	v := b5Text(2790, 400<<10)
	for i := range 6 {
		key := fmt.Sprintf("d/v%d", i)
		_, err := s.PutObject("b", key, v, "application/octet-stream", nil)
		mustOK(t, err)
		want[key] = v
		v = b5Mutate(v, uint64(2791+i), 10)
	}
	started := make(chan struct{})
	var once sync.Once
	withTestHook(t, func(point string) {
		if point == hookAuthAfterFormat {
			once.Do(func() { close(started) })
		}
	})
	q.mu.Lock()
	q.settle = 0 // due now
	q.mu.Unlock()
	q.wake()
	select {
	case <-started:
	case <-time.After(time.Minute):
		t.Fatal("slice never published")
	}
	t0 := time.Now()
	s.stopMaintenance()
	if d := time.Since(t0); d > 30*time.Second {
		t.Fatalf("shutdown took %v", d)
	}
	mustOK(t, s.Close())
	s, q = df27Store(t, dir, 0, 0, 0)
	defer func() { s.stopMaintenance(); s.Close() }()
	df27Drain(t, s, q, time.Minute)
	for key, w := range want {
		_, got, err := s.GetObject("b", key)
		mustOK(t, err)
		if !bytes.Equal(got, w) {
			t.Fatalf("%s differs after interrupted slice", key)
		}
	}
	res, err := s.Verify(true)
	if err != nil || !res.OK() {
		t.Fatalf("deep verify: %v %v", err, res.Issues)
	}
}

// TestDF27KeptRecordDepth is a regression for an optimizer defect the
// scheduler exposed: a kept delta whose own base later became shallower keeps
// its recorded depth, which publication checks, while the planner modeled the
// shallower chain. A dependent planned on it at the policy's maximum depth then
// failed with "no base record is shallow enough" on every pass.
func TestDF27KeptRecordDepth(t *testing.T) {
	s, err := openStoreWith(t.TempDir(), true, true, true)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	pol := defaultServeOptimizePolicy()
	pol.WorkBudget = 8 << 20
	vs := make([][]byte, 4)
	for f := range 4 {
		vs[f] = b5Text(uint64(2700+f), 96<<10)
	}
	rnd := rand.New(rand.NewPCG(4, 9)) // reproduced the failure from step 83 before the fix
	for step := range 90 {
		f := rnd.IntN(4)
		key := fmt.Sprintf("fam%d/k%d", f, rnd.IntN(2))
		if rnd.IntN(10) == 0 {
			s.DeleteObject("b", key)
		} else {
			vs[f] = b5Mutate(vs[f], uint64(f*1000+step), 6)
			_, err := s.PutObject("b", key, vs[f], "application/octet-stream", nil)
			mustOK(t, err)
		}
		if step%3 != 2 {
			continue
		}
		p := pol
		if rnd.IntN(2) == 0 {
			p.scopes = []optScope{{"b", fmt.Sprintf("fam%d/", f)}}
		}
		rep, err := s.AuthorityOptimize(t.Context(), p)
		mustOK(t, err)
		for _, c := range rep.Changes {
			if c.Status != "done" {
				t.Fatalf("step %d: %s %s->%s depth %d: %s", step, c.Key, c.From, c.To, c.Depth, c.Status)
			}
		}
		if rnd.IntN(3) == 0 {
			_, err := s.maintainOnline(t.Context(), defaultMaintOptions())
			mustOK(t, err)
		}
	}
	res, err := s.Verify(true)
	if err != nil || !res.OK() {
		t.Fatalf("deep verify: %v %v", err, res.Issues)
	}
}

// TestDF27SweepRemoteStaging: online maintenance reclaims staging that a
// killed recall or offload left (audit F8-003), by the same age rule.
func TestDF27SweepRemoteStaging(t *testing.T) {
	s, err := openStoreWith(t.TempDir(), true, true, true)
	mustOK(t, err)
	defer s.Close()
	dir := s.tmpDirs()[0]
	mustOK(t, os.MkdirAll(dir, 0o755))
	old := time.Now().Add(-time.Hour)
	for _, n := range []string{"recall-1.tmp", "stub-1.tmp", "keep-1.tmp"} {
		p := filepath.Join(dir, n)
		mustOK(t, os.WriteFile(p, []byte("x"), 0o644))
		mustOK(t, os.Chtimes(p, old, old))
	}
	if n, _ := s.maintSweepTmp(time.Now()); n != 2 {
		t.Fatalf("swept %d", n)
	}
	if _, err := os.Stat(filepath.Join(dir, "keep-1.tmp")); err != nil {
		t.Fatal("unrelated staging removed")
	}
}
