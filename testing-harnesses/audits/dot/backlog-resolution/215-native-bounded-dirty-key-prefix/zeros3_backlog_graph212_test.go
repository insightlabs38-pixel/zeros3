package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

func graph212OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func df49Mark(t *testing.T, s *Store, reuse bool) (reachabilityResult, MaintReport) {
	t.Helper()
	return df49MarkDuring(t, s, reuse, nil)
}

// df49MarkDuring runs during after the mark's T0 and before the journal is reconciled: its writes are roots of
// frames after T0 (the mark's transient roots).
func df49MarkDuring(t *testing.T, s *Store, reuse bool, during func()) (reachabilityResult, MaintReport) {
	t.Helper()
	s.maintMu.Lock()
	defer s.maintMu.Unlock()
	ep, err := s.maintBegin()
	graph212OK(t, err)
	defer s.maintEnd(ep)
	if during != nil {
		during()
	}
	jEnd, _ := s.journalEnd()
	mans, parts, err := s.journalRoots(ep.jOff, jEnd, ep.jSeq)
	graph212OK(t, err)
	opt := defaultMaintOptions()
	opt.reuse = reuse
	var rep MaintReport
	rr, err := s.markLive(ep, &maintMark{ep: ep, mans: mans, parts: parts, jEnd: jEnd}, opt, nil, &rep)
	graph212OK(t, err)
	if rr.OK() {
		s.maintPackUsages(s.packSnap(), rr.liveSet()) // as the pass's selection does (verified by df49Verify)
	}
	return rr, rep
}

// df49Verify makes every incremental pack usage be compared with the full walk for the rest of the test.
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

// df49Sets enumerates a mark's live set: chunks with lengths and manifest digests.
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

// df49Counts is the exact multiset of the persistent roots, computed from scratch: the visible namespace, the
// retained history and every snapshot, each manifest read and decoded once.
type df49Counts struct {
	mans   map[[32]byte]uint32
	chunks map[[32]byte]uint32
	lens   map[[32]byte]int64
	uuids  map[string]uint32
}

func df49Oracle(t *testing.T, s *Store) (df49Counts, reachabilityResult) {
	t.Helper()
	rr, err := s.reachabilityScan(false, nil)
	graph212OK(t, err)
	if !rr.OK() {
		t.Fatalf("oracle scan has issues: %+v", rr.Issues)
	}
	c := df49Counts{mans: map[[32]byte]uint32{}, chunks: map[[32]byte]uint32{}, lens: map[[32]byte]int64{}, uuids: map[string]uint32{}}
	ids := map[[32]byte]string{}
	root := func(id string, sha [32]byte) {
		c.mans[sha]++
		c.uuids[id]++
		ids[sha] = id
	}
	objs, err := s.snapshotNamespace()
	graph212OK(t, err)
	for _, o := range objs {
		root(o.entry.manifestUUID, o.entry.manifestSHA256)
	}
	hist, err := s.snapshotHistory()
	graph212OK(t, err)
	for _, o := range hist {
		root(o.entry.manifestUUID, o.entry.manifestSHA256)
	}
	snaps, issues := s.scanSnapshots()
	if len(issues) > 0 {
		t.Fatalf("oracle snapshots: %+v", issues)
	}
	for _, sn := range snaps {
		for _, e := range sn.Entries {
			sha, err := decodeHexSHA256(e.ManifestSHA256)
			graph212OK(t, err)
			root(e.ManifestUUID, sha)
		}
	}
	for sha, id := range ids {
		m, _, err := s.readManifestSHA(id, sha)
		graph212OK(t, err)
		for _, ch := range m.Chunks {
			d, err := decodeHexSHA256(ch.SHA256)
			graph212OK(t, err)
			c.chunks[d]++
			c.lens[d] = ch.Length
		}
	}
	return c, rr
}

// df49Check compares the graph (exact counts) and the mark's live set with the oracle.
func df49Check(t *testing.T, s *Store, name string, rr reachabilityResult) {
	t.Helper()
	want, orr := df49Oracle(t, s)
	gotChunks, gotMans := df49Sets(rr)
	wantChunks := map[[32]byte]int64{}
	for i, k := range orr.tbl.keys {
		wantChunks[k] = orr.tbl.lens[i]
	}
	if !maps.Equal(gotChunks, wantChunks) {
		t.Fatalf("%s: live chunks (%d) differ from the full scan (%d)", name, len(gotChunks), len(wantChunks))
	}
	wantMans := map[[32]byte]bool{}
	for _, sha := range orr.ManifestSHA {
		wantMans[sha] = true
	}
	if !maps.Equal(gotMans, wantMans) {
		t.Fatalf("%s: live manifests (%d) differ from the full scan (%d)", name, len(gotMans), len(wantMans))
	}
	for id := range orr.ReferencedManifests {
		if !rr.refManifest(id) {
			t.Fatalf("%s: manifest UUID %s live in the full scan, not in the mark", name, id)
		}
	}
	df49CheckGraph(t, s, name, want)
}

// df49CheckGraph compares the graph's exact counts with the oracle's.
func df49CheckGraph(t *testing.T, s *Store, name string, want df49Counts) {
	t.Helper()
	g := s.graph
	if g == nil {
		t.Fatalf("%s: no graph after the mark", name)
	}
	gm, gc, gu := map[[32]byte]uint32{}, map[[32]byte]uint32{}, map[string]uint32{}
	for i, k := range g.mans.keys {
		if g.mans.cnt[i] > 0 {
			gm[k] = g.mans.cnt[i]
		}
	}
	for i, k := range g.chunks.keys {
		if g.chunks.cnt[i] > 0 {
			gc[k] = g.chunks.cnt[i]
			if g.chunks.lens[i] != want.lens[k] {
				t.Fatalf("%s: chunk %x length %d, want %d", name, k[:4], g.chunks.lens[i], want.lens[k])
			}
		}
	}
	for u, n := range g.uuids {
		gu[string(nsAppendUUID(nil, u[:]))] = n
	}
	maps.Copy(gu, g.oddIDs)
	if !maps.Equal(gm, want.mans) {
		t.Fatalf("%s: manifest root counts differ (%d vs %d manifests)", name, len(gm), len(want.mans))
	}
	if !maps.Equal(gc, want.chunks) {
		t.Fatalf("%s: chunk closure counts differ (%d vs %d chunks)", name, len(gc), len(want.chunks))
	}
	if !maps.Equal(gu, want.uuids) {
		t.Fatalf("%s: manifest UUID counts differ (%d vs %d)", name, len(gu), len(want.uuids))
	}
	if g.chunks.live != len(gc) || g.mans.live != len(gm) {
		t.Fatalf("%s: live counters %d/%d, entries %d/%d", name, g.chunks.live, g.mans.live, len(gc), len(gm))
	}
}

func TestBacklogGraph212RepeatedKeys(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	old := graphLogCap
	defer func() { graphLogCap = old }()
	for _, hot := range []int{1, 16, 128, 2048} {
		t.Run(fmt.Sprint(hot), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for i := 0; i < 2048; i++ {
				off := i * 1024
				if _, e = seal199Put(s, "b", fmt.Sprintf("k/%05d", i), raw[off:off+1024], "application/octet-stream", nil); e != nil {
					t.Fatal(e)
				}
			}
			graphLogCap = 1024
			rr, rep := df49Mark(t, s, true)
			if !rr.OK() || s.graph == nil {
				t.Fatal(rep.GraphMark, rr.Issues)
			}
			df49Check(t, s, "initial", rr)
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			at := time.Now()
			for i := 0; i < 4096; i++ {
				off := (i + 2048) * 1024
				if _, e = seal199Put(s, "b", fmt.Sprintf("k/%05d", i%hot), raw[off:off+1024], "application/octet-stream", nil); e != nil {
					t.Fatal(e)
				}
			}
			writeWall := time.Since(at)
			runtime.ReadMemStats(&b)
			s.mu.Lock()
			n := len(s.ns.dirtyObj) + len(s.ns.dirtyHist)
			over := s.ns.dirtyOver
			s.mu.Unlock()
			runtime.GC()
			var c, d runtime.MemStats
			runtime.ReadMemStats(&c)
			at = time.Now()
			rr, rep = df49Mark(t, s, true)
			markWall := time.Since(at)
			runtime.ReadMemStats(&d)
			if !rr.OK() {
				t.Fatal(rr.Issues)
			}
			df49Check(t, s, "after mutations", rr)
			t.Logf("hot_keys=%d writes=4096 cap=%d logged=%d overflow=%t mark=%q write_wall=%s write_alloc=%d mark_wall=%s mark_alloc=%d roots=%d reads=%d", hot, graphLogCap, n, over, rep.GraphMark, writeWall, b.TotalAlloc-a.TotalAlloc, markWall, d.TotalAlloc-c.TotalAlloc, rep.GraphRoots, rep.GraphReads)
		})
	}
}

func TestBacklogGraph212DefaultCap(t *testing.T) {
	old := graphLogCap
	defer func() { graphLogCap = old }()
	graphLogCap = 1 << 18
	const events = 600000
	for _, hot := range []int{1, 16, 4096, events} {
		t.Run(fmt.Sprint(hot), func(t *testing.T) {
			keys := make([]string, hot)
			for i := range keys {
				keys[i] = fmt.Sprintf("bucket\x00object/%09d", i)
			}
			ns := &nsState{track: true}
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			at := time.Now()
			var maxAtCap, maxAtProbe time.Duration
			probeAt := min(16<<10, max(64, graphLogCap/16))
			probed := false
			for i := 0; i < events; i++ {
				if len(ns.dirtyObj)+len(ns.dirtyHist) >= graphLogCap {
					tick := time.Now()
					ns.noteDirty(&ns.dirtyObj, keys[i%hot])
					if d := time.Since(tick); d > maxAtCap {
						maxAtCap = d
					}
				} else if !probed && len(ns.dirtyObj)+len(ns.dirtyHist) >= probeAt {
					tick := time.Now()
					ns.noteDirty(&ns.dirtyObj, keys[i%hot])
					maxAtProbe = time.Since(tick)
					probed = true
				} else {
					ns.noteDirty(&ns.dirtyObj, keys[i%hot])
				}
			}
			wall := time.Since(at)
			runtime.ReadMemStats(&b)
			if !ns.dirtyOver {
				got := map[string]bool{}
				for _, k := range ns.dirtyObj {
					got[k] = true
				}
				if len(got) != hot {
					t.Fatal("lost keys", len(got), hot)
				}
				for _, k := range keys {
					if !got[k] {
						t.Fatal("missing key", k)
					}
				}
			} else if len(ns.dirtyObj) != 0 {
				t.Fatal("overflow must select full rebuild")
			}
			if hot == events && !ns.dirtyOver {
				t.Fatal("distinct-key cap not enforced")
			}
			t.Logf("hot=%d events=%d overflow=%t retained=%d wall=%s alloc_bytes=%d max_at_cap=%s early_probe=%s", hot, events, ns.dirtyOver, len(ns.dirtyObj), wall, b.TotalAlloc-a.TotalAlloc, maxAtCap, maxAtProbe)
		})
	}
}

func TestBacklogGraph215CaptureReset(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 128; i++ {
		if _, e = seal199Put(s, "b", fmt.Sprintf("k/%03d", i), []byte(fmt.Sprintf("initial/%d", i)), "text/plain", nil); e != nil {
			t.Fatal(e)
		}
	}
	old := graphLogCap
	defer func() { graphLogCap = old }()
	graphLogCap = 128
	rr, rep := df49Mark(t, s, true)
	if !rr.OK() || s.graph == nil {
		t.Fatal(rep.GraphMark, rr.Issues)
	}
	df49Check(t, s, "initial", rr)
	for epoch := 0; epoch < 3; epoch++ {
		for i := 0; i < 512; i++ {
			if _, e = seal199Put(s, "b", fmt.Sprintf("k/%03d", i%16), []byte(fmt.Sprintf("epoch/%d/write/%d", epoch, i)), "text/plain", nil); e != nil {
				t.Fatal(e)
			}
		}
		s.mu.Lock()
		over, n := s.ns.dirtyOver, len(s.ns.dirtyObj)+len(s.ns.dirtyHist)
		s.mu.Unlock()
		rr, rep = df49Mark(t, s, true)
		if !rr.OK() {
			t.Fatal(rr.Issues)
		}
		df49Check(t, s, fmt.Sprintf("epoch-%d", epoch), rr)
		t.Logf("epoch=%d logged=%d overflow=%t mark=%s", epoch, n, over, rep.GraphMark)
	}
}

func TestBacklogGraph215Pruned(t *testing.T) {
	old := graphLogCap
	defer func() { graphLogCap = old }()
	for _, hot := range []int{16, 128} {
		t.Run(fmt.Sprint(hot), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for i := 0; i < 8192; i++ {
				if _, e = seal199Put(s, "b", fmt.Sprintf("k/%05d", i), []byte(fmt.Sprintf("baseline/%05d", i)), "text/plain", nil); e != nil {
					t.Fatal(e)
				}
			}
			graphLogCap = 1024
			rr, rep := df49Mark(t, s, true)
			if !rr.OK() || s.graph == nil {
				t.Fatal(rep.GraphMark, rr.Issues)
			}
			df49Check(t, s, "initial", rr)
			for epoch := 0; epoch < 2; epoch++ {
				for i := 0; i < 4096; i++ {
					if _, e = seal199Put(s, "b", fmt.Sprintf("k/%05d", i%hot), []byte(fmt.Sprintf("epoch/%d/write/%d", epoch, i)), "text/plain", nil); e != nil {
						t.Fatal(e)
					}
				}
				keep := 2
				pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
				if e != nil {
					t.Fatal(e)
				}
				if e = s.ApplyHistoryPrune(&pr); e != nil {
					t.Fatal(e)
				}
				s.mu.Lock()
				over, n := s.ns.dirtyOver, len(s.ns.dirtyObj)+len(s.ns.dirtyHist)
				s.mu.Unlock()
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				rr, rep = df49Mark(t, s, true)
				wall := time.Since(at)
				runtime.ReadMemStats(&b)
				if !rr.OK() {
					t.Fatal(rr.Issues)
				}
				df49Check(t, s, fmt.Sprintf("pruned-%d", epoch), rr)
				t.Logf("hot=%d epoch=%d after_prune logged=%d overflow=%t mark=%q mark_wall=%s alloc_bytes=%d roots=%d reads=%d", hot, epoch, n, over, rep.GraphMark, wall, b.TotalAlloc-a.TotalAlloc, rep.GraphRoots, rep.GraphReads)
			}
		})
	}
}

func TestBacklogGraph215ConcurrentCapture(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 256; i++ {
		if _, e = seal199Put(s, "b", fmt.Sprintf("k/%03d", i), []byte(fmt.Sprintf("initial/%d", i)), "text/plain", nil); e != nil {
			t.Fatal(e)
		}
	}
	old := graphLogCap
	defer func() { graphLogCap = old }()
	graphLogCap = 128
	rr, rep := df49Mark(t, s, true)
	if !rr.OK() || s.graph == nil {
		t.Fatal(rep.GraphMark, rr.Issues)
	}
	df49Check(t, s, "initial", rr)
	for epoch := 0; epoch < 2; epoch++ {
		rr, _ := df49MarkDuring(t, s, true, func() {
			var wg sync.WaitGroup
			errs := make(chan error, 4)
			for j := range 4 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for i := 0; i < 128; i++ {
						key := fmt.Sprintf("k/%03d", j*4+i%4)
						body := []byte(fmt.Sprintf("epoch/%d/worker/%d/write/%d", epoch, j, i))
						if _, e := seal199Put(s, "b", key, body, "text/plain", nil); e != nil {
							errs <- e
							return
						}
					}
				}()
			}
			wg.Wait()
			close(errs)
			for e := range errs {
				t.Error(e)
			}
		})
		if !rr.OK() {
			t.Fatal(rr.Issues)
		}
		rr, rep = df49Mark(t, s, true)
		if !rr.OK() {
			t.Fatal(rr.Issues)
		}
		df49Check(t, s, fmt.Sprintf("epoch-%d", epoch), rr)
		t.Logf("epoch=%d concurrent capture exact mark=%s", epoch, rep.GraphMark)
	}
}
