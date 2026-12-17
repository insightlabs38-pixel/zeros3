package main

import (
	"context"
	"reflect"
	"runtime"
	"sync"
	"testing"
)

// TestQ60PanicFrameStackObject pins the Q60-1 repair. On go1.22 through at
// least go1.27.5 the runtime holds _panic.sp and _panic.fp as pointers, and a
// frame boundary is also the address of the first stack-passed argument of the
// callee. While a panic runs a frame's deferred calls, the stack scan therefore
// treats a dead, address-taken argument that starts at that boundary as live
// and marks the stale (already freed) objects it still names: "found pointer
// to free object", "found bad pointer in Go heap" or SIGSEGV in the GC
// (go.dev/issue/82394, go.dev/issue/82917; fixed for go1.28, backports open).
// repack's reachability result, passed by value, was exactly such an argument
// (TestP3_RepackCrashPointsWithPipelinedStaging under GOGC=5; DF79 README and
// DF79/code/q60repro). Maintenance passes with deferred cleanup that crash
// tests unwind by panic take it by pointer instead.
func TestQ60PanicFrameStackObject(t *testing.T) {
	want := reflect.TypeFor[*reachabilityResult]()
	for name, fn := range map[string]any{
		"repack":           (*Store).repack,
		"rebalance":        (*Store).rebalance,
		"summarizeTargets": (*Store).summarizeTargets,
	} {
		if got := reflect.TypeOf(fn).In(1); got != want {
			t.Errorf("%s takes its reachability result as %v: a by-value argument with deferred cleanup on a panic path reopens Q60-1", name, got)
		}
	}
}

// TestDF79ReviveIntoIdenticalPack: a pass carries revived dead content into a
// fresh pack; the content dies again and the next pass dooms that pack while a
// writer revives the same content, so the carry stages a pack identical to the
// doomed one (pack ids are body digests). The carried records are the doomed
// pack's own records, republished: the pass must count them readable, retire
// nothing it still needs and leave the store exact.
func TestDF79ReviveIntoIdenticalPack(t *testing.T) {
	dir, want, dead := b4DeadFixture(t)
	s := b4OpenMaint(t, dir)
	defer s.Close()
	revive := func(pass string) MaintReport {
		t.Helper()
		var once sync.Once
		testHook = func(p string) {
			if p == hookMaintCondemned {
				once.Do(func() {
					_, err := s.PutObject("b", "reborn", dead, "application/octet-stream", nil)
					mustOK(t, err)
				})
			}
		}
		defer func() { testHook = nil }()
		rep, err := s.maintainOnline(context.Background(), b4Opts())
		testHook = nil
		if err != nil {
			t.Fatalf("%s pass: %v", pass, err)
		}
		if rep.RevivedRecords == 0 {
			t.Fatalf("nothing revived: %+v", rep)
		}
		return rep
	}
	packIDs := func() map[string]bool {
		ids := map[string]bool{}
		st := s.packSnap()
		for i, p := range st.packs {
			if !st.isGone(uint32(i)) {
				ids[p.id] = true
			}
		}
		return ids
	}
	revive("first")
	b4Check(t, s, map[string][]byte{"reborn": dead})
	before := packIDs()
	mustOK(t, s.DeleteObject("b", "reborn"))
	b4Prune(t, s)
	rep := revive("second")
	after := packIDs()
	same := 0
	for id := range after {
		if before[id] {
			same++
		}
	}
	if same == 0 || rep.PacksWritten == 0 {
		t.Fatalf("the second carry did not republish an identical pack (kept %d, written %d): the case is not exercised", same, rep.PacksWritten)
	}
	b4Check(t, s, map[string][]byte{"reborn": dead})
	if _, err := s.maintainOnline(context.Background(), b4Opts()); err != nil {
		t.Fatalf("a later pass: %v", err)
	}
	want["reborn"] = dead
	b4Check(t, s, want)
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}

// TestDF79DefaultPassConvergesOnRetiredContent is the authority-lane counterpart
// of the DF72 default-pass tests, whose own assertions are about the physical
// raw packs of CDC chunks and so run CDC-authoritative. The logical invariants
// hold in either lane and are asserted here: the default pass completes, at most
// one more pass samples what is left, the pass after that is idle without
// probing again (a declined pack is remembered), and the store reads exactly and
// verifies deeply. In the retire-all lane the objects' CDC chunks are retired
// (checked) and the first pass reclaims them.
func TestDF79DefaultPassConvergesOnRetiredContent(t *testing.T) {
	dir := t.TempDir()
	s, want := df72Segments(t, dir, 64, 20<<10, df72Text)
	retired := 0
	for k := range want {
		_, m, err := s.HeadObject("b", k)
		mustOK(t, err)
		for _, c := range m.Chunks {
			if sum, _ := decodeHexSHA256(c.SHA256); s.chunkRetired(sum) {
				retired++
			}
		}
	}
	if authCommitHook != nil && retired == 0 {
		t.Fatal("retire-all lane: no CDC chunk of the fixture was retired; the authority path is not exercised")
	}
	var reps []MaintReport
	for len(reps) < 3 {
		rep, err := s.maintainOnline(context.Background(), df72TestOpts())
		mustOK(t, err)
		reps = append(reps, rep)
		if rep.foundNothing() {
			break
		}
	}
	if !reps[len(reps)-1].foundNothing() {
		t.Fatalf("maintenance did not converge in %d passes: %+v", len(reps), reps)
	}
	if retired > 0 && reps[0].BytesReclaimed == 0 {
		t.Fatalf("the first pass reclaimed none of the %d retired chunks: %+v", retired, reps[0])
	}
	again, err := s.maintainOnline(context.Background(), df72TestOpts())
	mustOK(t, err)
	if !again.foundNothing() || again.RawProbeBytes != 0 || again.PacksWritten != 0 {
		t.Fatalf("a converged store was probed or rewritten again: %+v", again)
	}
	if !s.maintIdle() {
		t.Fatal("store not idle after a pass that found nothing")
	}
	t.Logf("retired chunks %d; passes to converge %d; first pass reclaimed %d bytes", retired, len(reps), reps[0].BytesReclaimed)
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}

// TestDF79PrefetchFlightRegistered: DF70's accounting equality on one P, where a prefetch worker runs
// only after the reader has gone on. A piece prefetchPieces probed and handed to a worker must already
// be in flight when it returns; before DF79 it was registered by the worker, so the reader and later
// prefetch calls probed the store chunk cache for it again and counted extra misses (4 of 5 runs failed).
func TestDF79PrefetchFlightRegistered(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	TestDF70PrefetchCachedPieces(t)
}
