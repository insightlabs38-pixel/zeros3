package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"
)

// df104LowDebtFloor makes the byte-debt trigger (DF104) fire after a few KiB of journal.
func df104LowDebtFloor(t *testing.T, floor int64) {
	old := nsDebtFloor
	nsDebtFloor = floor
	t.Cleanup(func() { nsDebtFloor = old })
}

// df104Churn writes n PUTs over keys k/0..k/(keys-1) with a keep-last-1 prune every pruneEvery PUTs (0:
// none) and an upload, part and abort every 50 PUTs: the namespace stays small while the journal grows.
func df104Churn(t *testing.T, s *Store, from, n, keys, pruneEvery int) {
	t.Helper()
	for i := from; i < from+n; i++ {
		_, err := s.PutObject("b", fmt.Sprintf("k/%d", i%keys), []byte(fmt.Sprintf("v%d", i)), "text/plain", nil)
		mustOK(t, err)
		if pruneEvery > 0 && (i+1)%pruneEvery == 0 {
			res := mustPrunePlan(t, s, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(1)})
			mustOK(t, s.ApplyHistoryPrune(&res))
		}
		if i%50 == 49 {
			id, err := s.CreateMultipartUpload("b", fmt.Sprintf("m/%d", i), "text/plain", nil)
			mustOK(t, err)
			_, err = s.UploadPart("b", fmt.Sprintf("m/%d", i), id, 1, []byte("part"))
			mustOK(t, err)
			if i%100 == 99 {
				mustOK(t, s.AbortMultipartUpload("b", fmt.Sprintf("m/%d", i), id))
			}
		}
	}
}

// df104Published is the checkpoint the open publishes or adopted: its covered offset and file size.
func df104Published(s *Store) (int64, int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ns.pubEnd, s.ns.pubBytes
}

// TestDF104DebtCheckpoint: journal written behind a small namespace (pruned versions, a hot key, aborted
// uploads) publishes a checkpoint once the suffix reaches the floor and the checkpoint's size, so the
// suffix an open replays stays bounded; the reopened namespace equals an independent full replay.
func TestDF104DebtCheckpoint(t *testing.T) {
	t.Run("bounded suffix", func(t *testing.T) {
		df104LowDebtFloor(t, 8<<10)
		dir := t.TempDir()
		s, err := OpenStore(dir)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		published := 0
		var last int64
		for round := 0; round < 6; round++ {
			df104Churn(t, s, round*150, 150, 3, 20)
			s.ns.wg.Wait()
			end, size := df104Published(s)
			if end > last {
				published++
				last = end
			}
			// The trigger runs at each namespace change; once quiet, the suffix is below the bound plus the
			// frames written after the last change that could fire it.
			if suffix := s.journal.end.Load() - end; suffix >= max(nsDebtFloor, size)+4<<10 {
				t.Fatalf("round %d: suffix %d bytes, checkpoint %d bytes", round, suffix, size)
			}
		}
		t.Logf("%d checkpoints published over %d journal bytes", published, s.journal.end.Load())
		if published < 3 {
			t.Fatalf("%d checkpoints published", published)
		}
		if g := s.ns.gen; g == nil || !g.meta.Published || g.meta.Offset != last {
			t.Fatal("the recorded checkpoint is not the published generation")
		}
		want := nsDump(t, s)
		mustOK(t, s.Close())
		assertCheckpointState(t, dir)
		if got := nsDump(t, checkpointTestOpen(t, dir, true)); got != want {
			t.Fatal("reopened namespace differs from the live one")
		}
		o, err := OpenStore(dir)
		mustOK(t, err)
		defer o.Close()
		if end, size := df104Published(o); end != last || size <= 0 {
			t.Fatalf("adoption recorded %d/%d, want offset %d", end, size, last)
		}
		v, err := o.Verify(true)
		if err != nil || !v.OK() {
			t.Fatalf("verify: %v %+v", err, v.Issues)
		}
	})
	t.Run("large checkpoint waits", func(t *testing.T) {
		// Every version retained: the checkpoint grows with the journal, and a new one is published only
		// after as many journal bytes as the last one holds, so checkpoint bytes stay about one per journal byte.
		df104LowDebtFloor(t, 4<<10)
		dir := t.TempDir()
		s, err := OpenStore(dir)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		var written int64
		var mu sync.Mutex
		testHook = func(point string) {
			if point == hookNamespaceSwapped {
				s.mu.Lock()
				size := s.ns.pubBytes
				s.mu.Unlock()
				mu.Lock()
				written += size
				mu.Unlock()
			}
		}
		t.Cleanup(func() { testHook = nil })
		df104Churn(t, s, 0, 1500, 40, 0)
		s.ns.wg.Wait()
		end, size := df104Published(s)
		if end == 0 || size == 0 {
			t.Fatal("nothing published")
		}
		mu.Lock()
		amp := float64(written) / float64(s.journal.end.Load())
		mu.Unlock()
		t.Logf("checkpoint bytes per journal byte %.2f (%d / %d)", amp, written, s.journal.end.Load())
		if amp > 2 {
			t.Fatalf("checkpoint bytes %d for %d journal bytes", written, s.journal.end.Load())
		}
		want := nsDump(t, s)
		mustOK(t, s.Close())
		testHook = nil
		assertCheckpointState(t, dir)
		if got := nsDump(t, checkpointTestOpen(t, dir, true)); got != want {
			t.Fatal("reopened namespace differs from the live one")
		}
	})
	t.Run("checkpoints off", func(t *testing.T) {
		df104LowDebtFloor(t, 4<<10)
		dir := t.TempDir()
		s, err := openStore(dir, true, false)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		df104Churn(t, s, 0, 300, 2, 20)
		s.ns.wg.Wait()
		mustOK(t, s.Close())
		if _, err := os.Stat(filepath.Join(dir, "journal", nsGenName)); !os.IsNotExist(err) {
			t.Fatalf("an open without checkpoint publication published one: %v", err)
		}
	})
	t.Run("concurrent writes", func(t *testing.T) {
		df104LowDebtFloor(t, 4<<10)
		dir := t.TempDir()
		s, err := OpenStore(dir)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		var wg sync.WaitGroup
		for w := 0; w < 4; w++ {
			wg.Go(func() {
				for i := 0; i < 200; i++ {
					if _, err := s.PutObject("b", fmt.Sprintf("w%d/%d", w, i%3), []byte(strconv.Itoa(i)), "text/plain", nil); err != nil {
						t.Error(err)
						return
					}
					if i%40 == 39 {
						if err := s.DeleteObject("b", fmt.Sprintf("w%d/%d", w, i%3)); err != nil {
							t.Error(err)
							return
						}
					}
				}
			})
		}
		wg.Wait()
		s.ns.wg.Wait()
		if end, _ := df104Published(s); end == 0 {
			t.Fatal("nothing published")
		}
		want := nsDump(t, s)
		mustOK(t, s.Close())
		assertCheckpointState(t, dir)
		if got := nsDump(t, checkpointTestOpen(t, dir, true)); got != want {
			t.Fatal("reopened namespace differs from the live one")
		}
	})
}

// TestDF104DebtCheckpointCuts: a process killed anywhere in a debt-triggered publication reopens, from the
// checkpoint and by full replay alike, to the same namespace, which holds every acknowledged PUT.
func TestDF104DebtCheckpointCuts(t *testing.T) {
	if dir := os.Getenv("ZEROS3_TEST_DF104_CHILD"); dir != "" {
		nsDebtFloor = 4 << 10
		cut := os.Getenv("ZEROS3_TEST_DF104_CUT")
		s, err := OpenStore(dir)
		if err != nil {
			os.Exit(95)
		}
		acked := filepath.Join(dir, "acked")
		testHook = func(point string) {
			if point == cut {
				os.Exit(93)
			}
		}
		for i := 0; i < 100000; i++ {
			if _, err := s.PutObject("b", fmt.Sprintf("k/%d", i%3), []byte(fmt.Sprintf("v%d", i)), "text/plain", nil); err != nil {
				os.Exit(96)
			}
			// Renamed into place: the cut may exit the process from the consolidation goroutine at any time.
			os.WriteFile(acked+".tmp", []byte(strconv.Itoa(i)), 0o600)
			os.Rename(acked+".tmp", acked)
			if i%20 == 19 {
				res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(1)})
				if err != nil || s.ApplyHistoryPrune(&res) != nil {
					os.Exit(97)
				}
			}
		}
		os.Exit(94)
	}
	for _, cut := range []string{hookNamespaceBeforeFreeze, hookNamespaceFrozen, hookNamespaceCheckpointSynced,
		hookNamespaceCheckpointRenamed, hookNamespaceBeforeSwap, hookNamespaceSwapped} {
		t.Run(cut, func(t *testing.T) {
			dir := t.TempDir()
			s, err := OpenStore(dir)
			mustOK(t, err)
			mustOK(t, s.CreateBucket("b"))
			mustOK(t, s.Close())
			cmd := exec.Command(os.Args[0], "-test.run=^TestDF104DebtCheckpointCuts$")
			cmd.Env = append(os.Environ(), "ZEROS3_TEST_DF104_CHILD="+dir, "ZEROS3_TEST_DF104_CUT="+cut)
			out, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 93 {
				t.Fatalf("did not reach cut %s: %v %s", cut, err, out)
			}
			assertCheckpointState(t, dir)
			b, err := os.ReadFile(filepath.Join(dir, "acked"))
			mustOK(t, err)
			n, _ := strconv.Atoi(string(b))
			o := checkpointTestOpen(t, dir, true)
			for k := 0; k < 3 && k <= n; k++ {
				i := n - (n-k)%3 // the last acknowledged PUT of key k/(i%3)
				_, data, err := o.GetObject("b", fmt.Sprintf("k/%d", i%3))
				mustOK(t, err)
				if string(data) != fmt.Sprintf("v%d", i) && string(data) != fmt.Sprintf("v%d", i+3) {
					t.Fatalf("k/%d = %q, last acknowledged v%d", i%3, data, i)
				}
			}
			v, err := o.Verify(true)
			if err != nil || !v.OK() {
				t.Fatalf("verify: %v %+v", err, v.Issues)
			}
		})
	}
}

// df104Trace runs one reachability scan with an observer and returns the result (map-ordered fields
// normalized) and the ordered observation trace.
func df104Trace(t *testing.T, s *Store, o reachOpts) (reachabilityResult, []string) {
	t.Helper()
	var trace []string
	o.obs = func(scope rootScope, bucket, key string, _ rootAge, refs []chunkRef) {
		trace = append(trace, fmt.Sprint(scope, bucket, key, refs))
	}
	rr, err := s.reachabilityScanOpts(o)
	mustOK(t, err)
	cmp32 := func(x, y [32]byte) int { return slices.Compare(x[:], y[:]) }
	if rr.manTbl != nil {
		rr.manTbl.keys = slices.Clone(rr.manTbl.keys)
		slices.SortFunc(rr.manTbl.keys, cmp32)
		rr.manTbl = &digestTable{keys: rr.manTbl.keys}
	}
	rr.authListed = slices.Clone(rr.authListed)
	slices.SortFunc(rr.authListed, cmp32)
	return rr, trace
}

// df104Graph builds the live graph a scan collects (graph rebuild) and returns it.
func df104Graph(t *testing.T, s *Store, full bool) *liveGraph {
	t.Helper()
	b := &graphBuilder{g: newLiveGraph(0)}
	_, err := s.reachabilityScanOpts(reachOpts{graph: b, fullSnapshots: full})
	mustOK(t, err)
	// The graph has the scan's chunk table (DF189), some of whose digests come from maps: bring them into one order.
	old := b.g.chunks
	old.fit()
	order := make([]int, len(old.keys))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(x, y int) int { return slices.Compare(old.keys[x][:], old.keys[y][:]) })
	b.g.chunks = newRCTable(len(order), false)
	for _, i := range order {
		p := b.g.chunks.slot(old.keys[i])
		b.g.chunks.lens[p] = old.lens[i]
		if !b.g.chunks.add(p, int64(old.cnt[i])) {
			t.Fatal("chunk count")
		}
	}
	return b.g
}

// TestDF104ScanSnapshotTables: every reachability scan (verify, deep verify, gc, observed marks and graph
// builds) takes snapshot roots from validated root tables, and equals the full-decode scan exactly (result
// fields, issue order, observation order, graph snapshot counts) through the snapshot lifecycle and damage:
// cold and warm tables, a flipped and a truncated descriptor, a missing page, an unreadable stray file, a
// deleted snapshot, a replaced snapshot under the same ID, and a zero table budget.
func TestDF104ScanSnapshotTables(t *testing.T) {
	for _, paged := range []bool{false, true} {
		t.Run(fmt.Sprintf("paged=%v", paged), func(t *testing.T) {
			s, err := OpenStore(t.TempDir())
			mustOK(t, err)
			t.Cleanup(func() { s.Close() })
			if paged {
				mustOK(t, s.enableSnapshotPages())
			}
			df93Populate(t, s)
			// multipart: an empty session, one with parts uploaded out of order and one part replaced
			_, err = s.CreateMultipartUpload("b", "mp-empty", "", nil)
			mustOK(t, err)
			id, err := s.CreateMultipartUpload("b", "mp-order", "", nil)
			mustOK(t, err)
			for _, pn := range []int{3, 1, 2, 1} {
				_, err = s.UploadPart("b", "mp-order", id, pn, genRandomBytes(int64(104000+pn), 20_000+pn))
				mustOK(t, err)
			}
			modes := map[string]reachOpts{"gc": {}, "deep": {deep: true, keepManifests: true}, "deps": {dependencies: true}}
			same := func(label string) {
				t.Helper()
				for name, o := range modes {
					fo := o
					fo.fullSnapshots = true
					wantRR, wantTrace := df104Trace(t, s, fo)
					for rep := range 2 { // cold, then warm tables
						gotRR, gotTrace := df104Trace(t, s, o)
						if !slices.Equal(gotTrace, wantTrace) {
							t.Fatalf("%s/%s/%d: observation order differs", label, name, rep)
						}
						if !reflect.DeepEqual(gotRR, wantRR) {
							t.Fatalf("%s/%s/%d: scan differs from the full scan:\n got %+v\nwant %+v", label, name, rep, gotRR.Issues, wantRR.Issues)
						}
					}
				}
				want := df104Graph(t, s, true)
				for range 2 {
					if got := df104Graph(t, s, false); !reflect.DeepEqual(got, want) {
						t.Fatalf("%s: graph built from root tables differs", label)
					}
				}
			}
			same("clean")
			sets, _ := s.scanSnapshotRoots()
			if len(sets) != 3 {
				t.Fatalf("%d snapshots", len(sets))
			}
			path := s.snapshotPath(sets[0].id)
			orig, err := os.ReadFile(path)
			mustOK(t, err)
			bad := slices.Clone(orig)
			bad[len(bad)/2] ^= 1
			mustOK(t, os.WriteFile(path, bad, 0o600))
			same("flipped")
			mustOK(t, os.WriteFile(path, orig[:len(orig)-7], 0o600))
			same("truncated")
			mustOK(t, os.WriteFile(path, orig, 0o600))
			same("restored")
			if paged {
				var page string
				s.scanSnapshotsWithPages(func(sum [32]byte) {
					if page == "" {
						page = filepath.Join(s.root, snapshotPagesDir, fmt.Sprintf("%x", sum))
					}
				})
				body, err := os.ReadFile(page)
				mustOK(t, err)
				mustOK(t, os.Remove(page))
				same("missing page")
				mustOK(t, os.WriteFile(page, body, 0o600))
				same("page restored")
			}
			stray := filepath.Join(s.root, "snapshots", "stray.snap")
			mustOK(t, os.WriteFile(stray, []byte("not a snapshot"), 0o600))
			same("stray")
			mustOK(t, os.Remove(stray))
			// replace snapshot 1 under its own ID with one entry fewer
			d, err := s.readSnapshot(sets[1].id)
			mustOK(t, err)
			d.Entries = d.Entries[1:]
			d.CreatedAt = time.Now().UTC()
			mustOK(t, os.Remove(s.snapshotPath(d.SnapshotID)))
			mustOK(t, s.publishSnapshot(d))
			same("replaced")
			mustOK(t, os.Remove(s.snapshotPath(sets[2].id)))
			same("deleted")
			old := snapshotMemoMaxRootBytes
			snapshotMemoMaxRootBytes = 0
			t.Cleanup(func() { snapshotMemoMaxRootBytes = old })
			s.snapMemoMu.Lock()
			s.snapMemo, s.snapMemoPages, s.snapRootBytes = nil, 0, 0
			s.snapMemoMu.Unlock()
			same("no table budget")
		})
	}
}

// df104UnitsReference is txnUnitsOf as it was before DF104: every valid record of every unsealed segment
// is read at its own offset and decoded if its first bytes are a unit's magic.
func df104UnitsReference(t *testing.T, root string, format storeFormat) []txnUnit {
	t.Helper()
	key, err := loadTxnKey(root)
	mustOK(t, err)
	tag := txnStoreTag(format.StoreID)
	ents, err := os.ReadDir(filepath.Join(root, segDirName))
	mustOK(t, err)
	var units []txnUnit
	for _, de := range ents {
		if _, _, ok := parseSegName(de.Name()); !ok {
			continue
		}
		path := filepath.Join(root, segDirName, de.Name())
		sc, err := scanSegmentFile(path)
		mustOK(t, err)
		if sc.sealed || sc.badHdr {
			continue
		}
		data, err := os.ReadFile(path)
		mustOK(t, err)
		for _, e := range sc.entries {
			if e.stored < txnFixedBytes || string(data[e.off:e.off+4]) != txnMagic {
				continue
			}
			if u, ok := decodeTxnUnit(key, tag, slices.Clone(data[e.off:e.off+uint64(e.stored)])); ok {
				units = append(units, u)
			}
		}
	}
	slices.SortStableFunc(units, func(a, b txnUnit) int { return int(a.off - b.off) })
	return units
}

// TestDF104SharedUnits: the units a shared open reads (scan-indexed, coalesced reads, one HMAC) equal the
// incumbent's read of every record, intact and after damage to a unit record; and a forged unit that names
// a covered journal offset with other frames still makes the shared view refuse itself.
func TestDF104SharedUnits(t *testing.T) {
	useProductionLayout(t)
	df56Writer(t, true)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	for i := range 300 {
		body := []byte(fmt.Sprintf("body-%d", i))
		if i%50 == 0 {
			body = genRandomBytes(int64(i), 300_000) // chunk records between units
		}
		_, err := s.PutObject("b", fmt.Sprintf("k/%d", i%120), body, "text/plain", nil)
		mustOK(t, err)
	}
	if !s.txnFenced {
		t.Skip("the store does not publish with units")
	}
	format := s.formatSnapshot()
	same := func(label string) []txnUnit {
		t.Helper()
		got, err := txnUnitsOf(dir, format, true, nil)
		mustOK(t, err)
		want := df104UnitsReference(t, dir, format)
		if len(got) == 0 || len(got) != len(want) {
			t.Fatalf("%s: %d units, reference %d", label, len(got), len(want))
		}
		for i := range got {
			g, w := got[i], want[i]
			if g.off != w.off || g.first != w.first || g.n != w.n || !slices.Equal(g.tail, w.tail) || !slices.Equal(g.frames, w.frames) {
				t.Fatalf("%s: unit %d differs", label, i)
			}
		}
		return got
	}
	units := same("intact")
	r, err := OpenStoreShared(dir)
	mustOK(t, err)
	r.Close()

	// Damage the record of a unit in the middle: the segment's valid prefix ends there for both.
	ents, err := os.ReadDir(filepath.Join(dir, segDirName))
	mustOK(t, err)
	var path string
	var sc segScan
	for _, de := range ents {
		p := filepath.Join(dir, segDirName, de.Name())
		if c, err := scanSegmentFile(p); err == nil && !c.sealed && len(c.units) > 10 {
			path, sc = p, c
		}
	}
	if path == "" {
		t.Fatal("no unsealed segment holds units")
	}
	victim := sc.entries[sc.units[len(sc.units)/2]]
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	mustOK(t, err)
	var b [1]byte
	_, err = f.ReadAt(b[:], int64(victim.off)+40)
	mustOK(t, err)
	b[0] ^= 0x10
	_, err = f.WriteAt(b[:], int64(victim.off)+40)
	mustOK(t, err)
	f.Close()
	damaged := same("damaged")
	if len(damaged) >= len(units) {
		t.Fatal("the damaged record did not end the valid prefix")
	}
	// The first unit lost to the damage, forged with its frames altered but authentic: a covered offset
	// whose journal bytes differ from the unit an owner open would restore there.
	lost := units[len(damaged)]
	forged := lost
	forged.frames = slices.Clone(lost.frames)
	forged.frames[len(forged.frames)/2] ^= 1
	key, err := loadTxnKey(dir)
	mustOK(t, err)
	payload := encodeTxnUnit(key, txnStoreTag(format.StoreID), forged)
	e := packEntry{sha: sha256.Sum256(payload), logical: uint32(len(payload)), stored: uint32(len(payload))}
	rec := make([]byte, packRecordHeaderSize)
	putPackRecordHeader(rec, e)
	seg := slices.Concat(canonicalPackHeader[:], rec, payload)
	mustOK(t, os.WriteFile(segPath(dir, 1<<40, false), seg, 0o644))
	if u := same("forged"); len(u) != len(damaged)+1 {
		t.Fatalf("forged unit not read: %d units", len(u))
	}
	r, err = OpenStoreSharedPrefix(dir)
	mustOK(t, err)
	defer r.Close()
	if r.txnPending != -1 {
		t.Fatalf("a covered offset with other frames was accepted (pending %d)", r.txnPending)
	}
}
