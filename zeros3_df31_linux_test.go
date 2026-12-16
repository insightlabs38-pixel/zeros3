package main

// DF31: tier placement, remote offload and collection run online, beside
// readers and writers (section 13d5). testing-harnesses/deep-frontier/DF31.

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// df31Body is deterministic incompressible content of key/version i.
func df31Body(seed uint64, size int) []byte {
	rng := rand.New(rand.NewPCG(seed, 31))
	b := make([]byte, size)
	for i := range b {
		b[i] = byte(rng.IntN(256))
	}
	return b
}

// df31Fixture writes keys with three versions each (history is cold by the
// built-in policy, current versions hot) and configures the remote.
func df31Fixture(t *testing.T, r *df22Remote, keys int) (string, map[string][]byte) {
	t.Helper()
	dir := t.TempDir()
	oldSeg, oldMin := segTargetBytes, segMinSealBytes
	segTargetBytes, segMinSealBytes = 3<<20, 1<<20 // several sealed segments
	defer func() { segTargetBytes, segMinSealBytes = oldSeg, oldMin }()
	s, err := openStoreWith(dir, true, true, false) // ingest as a server does
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	cur := map[string][]byte{}
	for v := range 3 {
		for k := range keys {
			key := fmt.Sprintf("k%02d", k)
			body := df31Body(uint64(k*10+v), 400_000+k*1000)
			_, err := s.PutObject("b", key, body, "application/octet-stream", nil)
			mustOK(t, err)
			cur[key] = body
		}
	}
	mustOK(t, s.Close())
	if r != nil {
		df22Init(t, dir, r, "df31")
	}
	return dir, cur
}

func df31Read(s *Store, key string) ([]byte, error) {
	entry, sm, err := s.headServed("b", key)
	if err != nil {
		return nil, err
	}
	rd := s.openServedReader(sm, byteRange{0, entry.size - 1})
	defer rd.close()
	var got []byte
	for {
		d, err := rd.next()
		if err == io.EOF {
			return got, nil
		}
		if err != nil {
			return nil, err
		}
		got = append(got, d...)
	}
}

// df31Traffic reads and writes beside the passes until stop: every read must
// return the current or a previously acknowledged body of its key.
type df31Traffic struct {
	mu       sync.Mutex
	acked    map[string][][]byte // every body acknowledged for a key, in order
	reads    atomic.Int64
	writes   atomic.Int64
	failures []string
}

func (tr *df31Traffic) admissible(key string, got []byte) bool {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	for _, b := range tr.acked[key] {
		if bytes.Equal(b, got) {
			return true
		}
	}
	return false
}

func (tr *df31Traffic) fail(format string, args ...any) {
	tr.mu.Lock()
	tr.failures = append(tr.failures, fmt.Sprintf(format, args...))
	tr.mu.Unlock()
}

func (tr *df31Traffic) run(s *Store, stop <-chan struct{}, wg *sync.WaitGroup, readers int) {
	keys := make([]string, 0, len(tr.acked))
	for k := range tr.acked {
		keys = append(keys, k)
	}
	for w := range readers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := w; ; i++ {
				select {
				case <-stop:
					return
				default:
				}
				key := keys[i%len(keys)]
				got, err := df31Read(s, key)
				if err != nil {
					tr.fail("read %s: %v", key, err)
					return
				}
				if !tr.admissible(key, got) {
					tr.fail("read %s: %d bytes never acknowledged", key, len(got))
					return
				}
				tr.reads.Add(1)
			}
		}()
	}
	wg.Add(1)
	go func() { // a writer of new versions and new keys
		defer wg.Done()
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			key := keys[i%len(keys)]
			if i%3 == 0 {
				key = fmt.Sprintf("new%03d", i)
			}
			body := df31Body(uint64(1000+i), 200_000)
			// A body is admissible from the moment its PUT starts: the
			// commit makes it visible before the call returns.
			tr.mu.Lock()
			tr.acked[key] = append(tr.acked[key], body)
			tr.mu.Unlock()
			if _, err := s.PutObject("b", key, body, "application/octet-stream", nil); err != nil {
				tr.fail("put %s: %v", key, err)
				return
			}
			tr.writes.Add(1)
			time.Sleep(2 * time.Millisecond)
		}
	}()
}

func df31Converge(t *testing.T, s *Store, opt MaintOptions, max int) []MaintReport {
	t.Helper()
	var reps []MaintReport
	for range max {
		rep, err := s.maintainOnline(context.Background(), opt)
		if err != nil {
			t.Fatalf("pass: %v (%+v)", err, rep)
		}
		reps = append(reps, rep)
		p := rep.Placement
		if p == nil || p.PolicyError != "" || p.RemoteError != "" || p.OffloadError != "" || p.CollectError != "" {
			t.Fatalf("placement report: %+v", p)
		}
		if rep.Deferred == "" && p.MisplacedPacks+p.CompactPacks == 0 && (p.Offload == nil || p.Offload.Packs == 0 && p.Offload.PendingPacks == 0) {
			return reps
		}
	}
	t.Fatalf("placement did not converge in %d passes: %+v", max, reps[len(reps)-1].Placement)
	return nil
}

func df31Census(s *Store) (hot, cold, stubs int) {
	st := s.packSnap()
	for i, p := range st.packs {
		switch {
		case st.isGone(uint32(i)):
		case p.tier == tierHot:
			hot++
		case p.tier == tierCold && remoteBodyAt(p.path) != nil:
			stubs++
		case p.tier == tierCold:
			cold++
		}
	}
	return
}

func df31RemoteKeys(t *testing.T, r *df22Remote) int {
	t.Helper()
	page, err := r.store.ListObjectsV2(r.bucket, "", "", "", 10000)
	mustOK(t, err)
	n := 0
	for _, c := range page.contents {
		if !strings.Contains(c.key, "/meta/") { // payload only: DF38's registry lives in meta/
			n++
		}
	}
	return n
}

// TestDF31OnlinePlacementLifecycle: with traffic running, passes move history
// to cold, offload it, keep reads exact; after deletion and pruning they
// retire the stubs and collect the remote objects. No pass needs exclusivity.
func TestDF31OnlinePlacementLifecycle(t *testing.T) {
	g1CDCSpecific(t, "layout") // DF39: asserts the physical placement of CDC chunks (packs, segments, tiers, dictionaries, descriptors, remote spans)
	r := newDF22Remote(t)
	dir, cur := df31Fixture(t, r, 8)
	oldGrace := remoteGrace
	t.Cleanup(func() { remoteGrace = oldGrace })
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer s.Close()
	hot0, cold0, _ := df31Census(s)
	t.Logf("fixture: %d hot packs", hot0)
	if cold0 != 0 || hot0 < 2 {
		t.Fatalf("fixture packs: hot %d cold %d", hot0, cold0)
	}

	tr := &df31Traffic{acked: map[string][][]byte{}}
	for k, b := range cur {
		tr.acked[k] = [][]byte{b}
	}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	tr.run(s, stop, &wg, 3)
	opt := defaultMaintOptions()
	opt.Placement, opt.Wait, opt.MaxSourcePacks = true, time.Minute, 1
	reps := df31Converge(t, s, opt, 20)
	close(stop)
	wg.Wait()
	if len(tr.failures) > 0 {
		t.Fatalf("traffic: %v", tr.failures)
	}
	moved, offloaded := 0, 0
	for _, rep := range reps {
		moved += rep.Placement.Packs
		if rep.Placement.Offload != nil {
			offloaded += rep.Placement.Offload.Packs
		}
	}
	_, cold, stubs := df31Census(s)
	t.Logf("%d passes, %d packs placed, %d offloaded; %d reads, %d writes; cold local %d, stubs %d",
		len(reps), moved, offloaded, tr.reads.Load(), tr.writes.Load(), cold, stubs)
	if moved < 2 || stubs == 0 || offloaded != stubs || cold > len(s.offloadKept) {
		t.Fatalf("placement: moved %d, stubs %d, offloaded %d, local cold %d", moved, stubs, offloaded, cold)
	}
	if reps[0].Placement.MisplacedPacks < 2 || reps[0].Placement.PendingPacks == 0 {
		t.Fatalf("the first pass should see the whole debt and defer most of it: %+v", reps[0].Placement)
	}
	for k := range tr.acked {
		got, err := df31Read(s, k)
		if err != nil || !tr.admissible(k, got) || !bytes.Equal(got, tr.acked[k][len(tr.acked[k])-1]) {
			t.Fatalf("%s after placement: %v", k, err)
		}
	}
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("deep verify: %v %+v", err, res.Issues)
	}
	objects := df31RemoteKeys(t, r)
	mustOK(t, s.Close())

	// Reopen: the stubs serve; history versions are remote.
	s, err = openStoreWith(dir, true, true, true)
	mustOK(t, err)
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("deep verify after reopen: %v %+v", err, res.Issues)
	}
	// Delete everything old and prune: the stubs die, their sidecars retire,
	// and collection deletes the remote objects after the grace (zero here).
	for k := range cur {
		mustOK(t, s.DeleteObject("b", k))
	}
	s.maintPruneHistory(1)
	remoteGrace = 0
	reps = df31Converge(t, s, opt, 10)
	deleted, uploaded := 0, 0
	for _, rep := range reps {
		if c := rep.Placement.Collect; c != nil {
			deleted += len(c.Deleted)
		}
		if o := rep.Placement.Offload; o != nil {
			uploaded += o.Objects
		}
	}
	left := df31RemoteKeys(t, r)
	st := s.remoteStatus()
	t.Logf("after delete: %d of %d remote objects deleted, %d uploaded, %d left (%d referenced, %d stubs)", deleted, objects, uploaded, left, st.RemoteObjects, st.RemotePacks)
	if deleted == 0 || left != objects-deleted+uploaded || left != st.RemoteObjects || st.LocalCold > len(s.offloadKept) {
		t.Fatalf("collection: deleted %d of %d, uploaded %d, %d left: %+v", deleted, objects, uploaded, left, st)
	}
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("deep verify after collection: %v %+v", err, res.Issues)
	}
	mustOK(t, s.Close())
}

// TestDF31SharedOpenerDefersStubs: another process's shared open holds the
// reader lease; a pass must not publish stubs it cannot see, and nothing it
// uploaded is left live.
func TestDF31SharedOpenerDefersStubs(t *testing.T) {
	g1CDCSpecific(t, "layout") // DF39: asserts the physical placement of CDC chunks (packs, segments, tiers, dictionaries, descriptors, remote spans)
	r := newDF22Remote(t)
	dir, cur := df31Fixture(t, r, 3)
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer s.Close()
	opt := defaultMaintOptions()
	opt.Placement, opt.Wait = true, time.Minute
	// First converge placement only (no shared opener), but keep the cold
	// packs local by withholding credentials.
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", "")
	closeRemoteStore(s.root)
	rep, err := s.maintainOnline(context.Background(), opt)
	mustOK(t, err)
	if rep.Placement.Packs == 0 || !strings.Contains(rep.Placement.RemoteError, "not set") {
		t.Fatalf("pass without credentials: %+v", rep.Placement)
	}
	_, cold, _ := df31Census(s)
	if cold == 0 {
		t.Fatal("no cold pack to offload")
	}
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", "AKIADF22REMOTEACCESS1")
	closeRemoteStore(s.root)
	lease, err := flockStore(dir, readerLeaseDir, 1 /* LOCK_SH */, false)
	mustOK(t, err)
	rep, err = s.maintainOnline(context.Background(), opt)
	mustOK(t, err)
	if !strings.Contains(rep.Deferred, "shared opener") || rep.Placement.Offload != nil {
		t.Fatalf("pass under a shared opener: %q %+v", rep.Deferred, rep.Placement)
	}
	if _, _, stubs := df31Census(s); stubs != 0 || df31RemoteKeys(t, r) != 0 {
		t.Fatalf("stubs %d / remote objects %d published under a shared opener", stubs, df31RemoteKeys(t, r))
	}
	lease.release()
	reps := df31Converge(t, s, opt, 5)
	if _, cold2, stubs := df31Census(s); stubs == 0 || cold2 != 0 {
		t.Fatalf("after the opener left: %d stubs, %d local cold (%+v)", stubs, cold2, reps[len(reps)-1].Placement)
	}
	for k, want := range cur {
		got, err := df31Read(s, k)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s: %v", k, err)
		}
	}
}

// TestDF31OffloadCuts interrupts the online offload at each publication
// boundary while readers run, then reopens: reads are exact, verify passes,
// and the next passes converge with nothing stranded.
func TestDF31OffloadCuts(t *testing.T) {
	g1CDCSpecific(t, "layout") // DF39: asserts the physical placement of CDC chunks (packs, segments, tiers, dictionaries, descriptors, remote spans)
	for _, point := range []string{hookRemoteAfterUpload, hookRemoteVerified, hookRemoteAfterSidecar, hookRemoteAfterStub} {
		t.Run(point, func(t *testing.T) {
			r := newDF22Remote(t)
			dir, cur := df31Fixture(t, r, 3)
			oldGrace := remoteGrace
			remoteGrace = 0
			t.Cleanup(func() { remoteGrace = oldGrace })
			s, err := openStoreWith(dir, true, true, true)
			mustOK(t, err)
			opt := defaultMaintOptions()
			opt.Placement, opt.Wait = true, time.Minute
			// A cut is a death of everything after the hook: the hook panics,
			// the panic is caught here as a process death would end it, and
			// the store is reopened. The hook is installed before the traffic
			// starts and removed after it stops.
			var fired atomic.Bool
			old := testHook
			testHook = func(p string) {
				if p == point && fired.CompareAndSwap(false, true) {
					panic(simulatedCrash{point: p})
				}
			}
			tr := &df31Traffic{acked: map[string][][]byte{}}
			for k, b := range cur {
				tr.acked[k] = [][]byte{b}
			}
			stop := make(chan struct{})
			var wg sync.WaitGroup
			tr.run(s, stop, &wg, 2)
			func() {
				defer func() {
					if r := recover(); r != nil {
						if _, ok := r.(simulatedCrash); !ok {
							panic(r)
						}
					}
				}()
				for range 6 {
					if _, err := s.maintainOnline(context.Background(), opt); err != nil {
						t.Fatalf("pass: %v", err)
					}
				}
			}()
			close(stop)
			wg.Wait()
			testHook = old
			if !fired.Load() {
				t.Fatalf("%s never reached", point)
			}
			if len(tr.failures) > 0 {
				t.Fatalf("traffic: %v", tr.failures)
			}
			s.Close()
			s, err = openStoreWith(dir, true, true, true)
			mustOK(t, err)
			defer s.Close()
			for k, bodies := range tr.acked {
				got, err := df31Read(s, k)
				if err != nil || !bytes.Equal(got, bodies[len(bodies)-1]) {
					t.Fatalf("%s after the cut: %v", k, err)
				}
			}
			if res, err := s.Verify(true); err != nil || !res.OK() {
				t.Fatalf("deep verify after the cut: %v %+v", err, res.Issues)
			}
			df31Converge(t, s, opt, 8)
			// Converged: every remote object is named by a live sidecar.
			st := s.remoteStatus()
			if n := df31RemoteKeys(t, r); n != st.RemoteObjects {
				t.Fatalf("%d remote objects, %d referenced (%+v)", n, st.RemoteObjects, st)
			}
			left, _ := filepath.Glob(filepath.Join(tierTmpDir(dir, tierCold), "*"))
			if len(left) != 0 {
				t.Fatalf("staging left: %v", left)
			}
		})
	}
}

var _ = os.Remove

// TestDF31RemoteCompaction: a bundle of one key's versions loses most members
// to pruning (F8-004). Online passes carry its live member into a new object,
// retire the bundle and collect it; nothing live is lost.
func TestDF31RemoteCompaction(t *testing.T) {
	g1CDCSpecific(t, "layout") // DF39: asserts the physical placement of CDC chunks (packs, segments, tiers, dictionaries, descriptors, remote spans)
	r := newDF22Remote(t)
	dir, bodies := df22Store(t, 16, 1_200_000)
	df22Init(t, dir, r, "compact")
	// Everything stays cold: this test is about the remote objects only.
	mustOK(t, saveTierPolicy(dir, tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "b", Tier: "cold"}, {Scope: "history", Bucket: "b", Tier: "cold"}}}))
	oldGrace, oldHold := remoteGrace, remoteBundleHold
	// DF118: compaction's small output offloads in the pass that wrote it, as
	// df31Converge expects (the online bundle hold has its own test).
	remoteGrace, remoteBundleHold = 0, 0
	t.Cleanup(func() { remoteGrace, remoteBundleHold = oldGrace, oldHold })
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer s.Close()
	off := DefaultRemoteOffloadOptions()
	off.Apply, off.BundleBelow, off.BundleTarget = true, 2<<20, 5<<20
	orep, err := s.remoteOffload(off)
	mustOK(t, err)
	if orep.Bundles == 0 {
		t.Fatalf("no bundle: %+v", orep)
	}
	before := df31RemoteKeys(t, r)
	s.maintPruneHistory(1) // keeps the current version and one older one per key
	opt := defaultMaintOptions()
	opt.Placement, opt.Wait = true, time.Minute
	reps := df31Converge(t, s, opt, 10)
	compacted, deleted := 0, 0
	for _, rep := range reps {
		compacted += rep.Placement.CompactPacks
		if c := rep.Placement.Collect; c != nil {
			deleted += len(c.Deleted)
		}
	}
	st := s.remoteStatus()
	after := df31RemoteKeys(t, r)
	t.Logf("bundles %d; compacted %d member packs; %d -> %d remote objects (%d deleted); referenced %d", orep.Bundles, compacted, before, after, deleted, st.RemoteObjects)
	if compacted == 0 || deleted == 0 || after != st.RemoteObjects || st.DeadMemberBytes*2 > st.RemoteBytes {
		t.Fatalf("compaction: compacted %d, deleted %d, remote %d, referenced %d", compacted, deleted, after, st.RemoteObjects)
	}
	// No remote object is left mostly dead.
	live, size := map[string]int64{}, map[string]int64{}
	for _, p := range s.packSnap().packs {
		if b := remoteBodyAt(p.path); b != nil {
			live[b.side.Key] += b.side.Size
			size[b.side.Key] = b.side.ObjectSize
		}
	}
	for k, n := range live {
		if n*100 < int64(opt.MaxLivePercent)*size[k] {
			t.Fatalf("object %s still %d%% live", k, n*100/size[k])
		}
	}
	for key, want := range bodies {
		got, err := df31Read(s, key)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s: %v", key, err)
		}
	}
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("deep verify: %v %+v", err, res.Issues)
	}
}
