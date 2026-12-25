package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// DF82: the live graph follows authority records. Every mark it advances is compared with an independent full
// scan of the same store (live chunks with lengths, manifests, manifest UUIDs, live records and orphan records)
// and its exact counts with counts computed from scratch here: roots per manifest and UUID, per live manifest
// the side it is counted on, per live record its served manifests and dependent records, per chunk the closure
// entries naming it.

type df82Counts struct {
	df49Counts
	served map[[32]byte]uint32 // object -> live manifests its record serves
	deps   map[[32]byte]uint32 // record -> live records naming it as a base
	side   map[[32]byte]bool   // live manifest -> served by its object's record
	reps   map[string]bool     // live manifest UUIDs with a representation root
}

func df82Oracle(t *testing.T, s *Store) (df82Counts, reachabilityResult) {
	t.Helper()
	rr, err := s.reachabilityScan(false, nil)
	mustOK(t, err)
	if !rr.OK() {
		t.Fatalf("oracle scan has issues: %+v", rr.Issues)
	}
	c := df82Counts{df49Counts: df49Counts{mans: map[[32]byte]uint32{}, chunks: map[[32]byte]uint32{}, lens: map[[32]byte]int64{},
		uuids: map[string]uint32{}}, served: map[[32]byte]uint32{}, deps: map[[32]byte]uint32{}, side: map[[32]byte]bool{}}
	ids := map[[32]byte]string{}
	root := func(id string, sha [32]byte) {
		c.mans[sha]++
		c.uuids[id]++
		ids[sha] = id
	}
	objs, err := s.snapshotNamespace()
	mustOK(t, err)
	for _, o := range objs {
		root(o.entry.manifestUUID, o.entry.manifestSHA256)
	}
	hist, err := s.snapshotHistory()
	mustOK(t, err)
	for _, o := range hist {
		root(o.entry.manifestUUID, o.entry.manifestSHA256)
	}
	snaps, issues := s.scanSnapshots()
	if len(issues) > 0 {
		t.Fatalf("oracle snapshots: %+v", issues)
	}
	nodes := map[[32]byte]bool{}
	for _, sn := range snaps {
		if df182Closure(t, s, sn.SnapshotID, nodes, root, func(sum [32]byte, n int64) { c.chunks[sum]++; c.lens[sum] = n }) {
			continue // a catalog: each of its nodes once, however many snapshots share it
		}
		for _, e := range sn.Entries {
			sha, err := decodeHexSHA256(e.ManifestSHA256)
			mustOK(t, err)
			root(e.ManifestUUID, sha)
		}
	}
	chunk := func(sum [32]byte, n int64) {
		c.chunks[sum]++
		c.lens[sum] = n
	}
	recs, lists := map[[32]byte]*authRecord{}, map[[32]byte]bool{}
	for sha, id := range ids {
		m, _, err := s.readManifestSHA(id, sha)
		mustOK(t, err)
		obj, err := decodeHexSHA256(m.ObjectSHA256)
		mustOK(t, err)
		rec, err := s.authLoad(obj)
		mustOK(t, err)
		_, rows := df145Nodes(t, s, id, sha)
		if rows != nil { // DF170: its nodes are live on either side, what they name only on its own
			raw := df145Raw(t, s, id, sha)
			df170Closure(t, s, [32]byte(raw[6:]), rec == nil, lists, chunk)
		}
		if rec != nil {
			c.side[sha] = true
			c.served[obj]++
			recs[obj] = rec
			continue
		}
		for _, ch := range m.Chunks[len(rows):] {
			d, err := decodeHexSHA256(ch.SHA256)
			mustOK(t, err)
			chunk(d, ch.Length)
		}
	}
	// Records reached, then counted from the deepest down.
	for work := slices.Collect(maps.Keys(recs)); len(work) > 0; {
		sha := work[len(work)-1]
		work = work[:len(work)-1]
		for _, b := range recs[sha].Bases {
			if recs[b.SHA] == nil {
				rec, err := s.authLoad(b.SHA)
				mustOK(t, err)
				if rec == nil {
					t.Fatalf("oracle: base %x missing", b.SHA[:4])
				}
				recs[b.SHA] = rec
				work = append(work, b.SHA)
			}
		}
	}
	order := slices.SortedFunc(maps.Keys(recs), func(x, y [32]byte) int { return cmp.Compare(recs[y].Depth, recs[x].Depth) })
	for _, sha := range order {
		if c.served[sha]+c.deps[sha] == 0 {
			continue
		}
		rec := recs[sha]
		own, err := s.authOwnChunks(rec)
		mustOK(t, err)
		for _, o := range own {
			d, err := decodeHexSHA256(o.SHA256)
			mustOK(t, err)
			chunk(d, o.Length)
		}
		for _, b := range rec.Bases {
			c.deps[b.SHA]++
		}
	}
	// Representation roots: one closure per live UUID that has a root.
	c.reps = map[string]bool{}
	for id := range c.uuids {
		root, err := s.loadRepRoot(id)
		if err != nil {
			continue // none (the scan, which is OK, reported no faulty root)
		}
		cl, err := s.repClosureOf(root)
		mustOK(t, err)
		c.reps[id] = true
		for _, o := range cl.chunks {
			d, err := decodeHexSHA256(o.SHA256)
			mustOK(t, err)
			chunk(d, o.Length)
		}
	}
	return c, rr
}

// df82Check compares the mark's live set with the full scan and the graph's exact counts with the oracle's.
func df82Check(t *testing.T, s *Store, name string, rr reachabilityResult) {
	t.Helper()
	want, orr := df82Oracle(t, s)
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
	if !slices.Equal(rr.RepOrphanRoots, orr.RepOrphanRoots) || rr.RepRoots != orr.RepRoots {
		t.Fatalf("%s: representation roots %d (orphans %d), full scan %d (orphans %d)", name, rr.RepRoots, len(rr.RepOrphanRoots), orr.RepRoots, len(orr.RepOrphanRoots))
	}
	if !slices.Equal(rr.AuthOrphans, orr.AuthOrphans) {
		t.Fatalf("%s: orphan records %d, full scan %d", name, len(rr.AuthOrphans), len(orr.AuthOrphans))
	}
	g := s.graph
	if g == nil {
		t.Fatalf("%s: no graph after the mark", name)
	}
	gm, gc, gu := map[[32]byte]uint32{}, map[[32]byte]uint32{}, map[string]uint32{}
	for i, k := range g.mans.keys {
		if g.mans.cnt[i] > 0 {
			gm[k] = g.mans.cnt[i]
			if body := g.mans.aux[i]&1 == 1; body != want.side[k] {
				t.Fatalf("%s: manifest %x counted on the %v side, oracle %v", name, k[:4], body, want.side[k])
			}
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
	if !maps.Equal(gm, want.mans) || !maps.Equal(gu, want.uuids) {
		t.Fatalf("%s: manifest root counts differ", name)
	}
	if !maps.Equal(gc, want.chunks) {
		t.Fatalf("%s: chunk closure counts differ (%d vs %d chunks)", name, len(gc), len(want.chunks))
	}
	if g.chunks.live != len(gc) || g.mans.live != len(gm) {
		t.Fatalf("%s: live counters %d/%d, entries %d/%d", name, g.chunks.live, g.mans.live, len(gc), len(gm))
	}
	if !maps.Equal(maps.Collect(func(yield func(string, bool) bool) {
		for u := range g.reps {
			yield(u, true)
		}
	}), want.reps) {
		t.Fatalf("%s: counted representation roots %d, oracle %d", name, len(g.reps), len(want.reps))
	}
	gs, gd := map[[32]byte]uint32{}, map[[32]byte]uint32{}
	for sha, b := range g.bodies {
		if b.nMan+b.nBase == 0 {
			t.Fatalf("%s: record %x kept with no in-edge", name, sha[:4])
		}
		if b.nMan > 0 {
			gs[sha] = b.nMan
		}
		if b.nBase > 0 {
			gd[sha] = b.nBase
		}
	}
	if !maps.Equal(gs, want.served) || !maps.Equal(gd, want.deps) {
		t.Fatalf("%s: record in-counts differ (served %d vs %d, dependents %d vs %d)", name, len(gs), len(want.served), len(gd), len(want.deps))
	}
}

// df82Version is a version of a 96 KiB family body with a few edits (deltas against older versions pay).
func df82Version(family, v int) []byte {
	b := b4Body(7000+family, 96<<10)
	for e := range v {
		off := (e*7919 + v*104729) % (len(b) - 64)
		copy(b[off:], b4Body(v*31+e, 48))
	}
	return b
}

// df82Delta publishes a delta record for data against a shared base pin (g1Pin), as an optimization would.
func df82Delta(t *testing.T, s *Store, base, data []byte) [32]byte {
	t.Helper()
	bsha, depth := sha256Sum(base), byte(1)
	if br, err := s.authLoad(bsha); err != nil || br != nil {
		mustOK(t, err)
		depth = br.Depth + 1 // a chain: the base is itself served by a record
	} else {
		_, err = g1Pin(s, base)
		mustOK(t, err)
	}
	sha := sha256Sum(data)
	if rec, err := s.authLoad(sha); err != nil || rec != nil {
		mustOK(t, err)
		return sha
	}
	blob, refs, err := xdEncode([]xdSrc{{bsha, base}}, data, 0)
	mustOK(t, err)
	rec := &authRecord{SHA: sha, Size: int64(len(data)), Gen: 1, Form: authFormDelta, Depth: depth, Bases: refs}
	rec.Pieces, err = s.authWritePieces(t.Context(), blob)
	mustOK(t, err)
	mustOK(t, s.authPublish(rec))
	return sha
}

// Over a chronological authority history (migration of version families, shared-base deltas with fan-in,
// replacement, retirement, revert, an orphan record, snapshots, multipart, GC passes, writes across epochs and
// a restart), every scheduled mark advances the graph by delta and agrees exactly with the full scan; explicit
// marks audit it.
func TestDF82GraphAuthorityMatchesFullScan(t *testing.T) {
	df49Verify(t)
	s, dir := df48Store(t)
	defer func() { s.Close() }()
	put := func(b, k string, data []byte) {
		_, err := s.PutObject(b, k, data, "application/octet-stream", nil)
		mustOK(t, err)
	}
	for f := range 4 {
		for v := range 4 {
			put("b", fmt.Sprintf("fam%d", f), df82Version(f, v))
		}
	}
	for i := range 12 {
		put("c", fmt.Sprintf("s%03d", i), b4Body(i, 300+37*i))
	}
	base := b4Body(4242, 6000)
	variant := func(i int) []byte {
		b := slices.Clone(base)
		b[100+i] ^= 0x5a
		return append(b, byte(i))
	}
	var snaps []string
	snap := func(bucket string) {
		entries, err := s.captureSnapshotEntries(bucket, "")
		mustOK(t, err)
		id := newUUIDv7()
		mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
			CreatedAt: time.Now().UTC(), SourceBucket: bucket, Entries: entries}))
		snaps = append(snaps, id)
	}
	maintain := func() {
		opt := defaultMaintOptions()
		opt.reuse = true
		_, err := s.maintainOnline(t.Context(), opt)
		mustOK(t, err)
	}
	var upload string
	steps := []struct {
		name    string
		do      func()
		rebuild bool
	}{
		{"none", func() {}, false},
		{"migrate", func() {
			r, err := s.AuthorityMigrate(AuthPolicy{MinSaving: 0.01, MaxDepth: 2, Apply: true, AllowRep: true, AllowDelta: true, Order: "oldest"})
			mustOK(t, err)
			if r.Admitted == 0 && authCommitHook == nil {
				t.Fatal("migration admitted nothing")
			}
		}, false},
		{"fan-in", func() { // eight objects served by deltas against one shared base pin
			for i := range 8 {
				put("c", fmt.Sprintf("v%02d", i), variant(i))
				df82Delta(t, s, base, variant(i))
			}
		}, false},
		{"chain", func() { // v08 -> v09 -> v10: a served record that is also a base, depth 3
			df82Delta(t, s, variant(7), variant(8)) // records first: orphans until the objects are written
			df82Delta(t, s, variant(8), variant(9))
			df82Delta(t, s, variant(9), variant(10))
			for i := 8; i <= 10; i++ {
				put("c", fmt.Sprintf("v%02d", i), variant(i))
			}
		}, false},
		{"gc", maintain, false},
		{"snapshot", func() { snap("c") }, false},
		{"delete-served", func() { // the snapshot still holds them
			for i := range 4 {
				mustOK(t, s.DeleteObject("c", fmt.Sprintf("v%02d", i)))
			}
		}, false},
		{"replace", func() { // a served record that is also a base: revert publishes its next generation (a pin)
			files, err := s.authFiles()
			mustOK(t, err)
			bases := map[[32]byte]bool{}
			for _, f := range files {
				r, err := s.authLoad(f)
				mustOK(t, err)
				for _, b := range r.Bases {
					bases[b.SHA] = true
				}
			}
			for _, f := range files {
				if r, _ := s.authLoad(f); bases[f] && r.Form != authFormPin {
					mustOK(t, s.AuthorityRevert(f))
					if r2, _ := s.authLoad(f); r2 == nil || r2.Gen != r.Gen+1 {
						t.Fatalf("revert of a base did not replace it")
					}
					return
				}
			}
			t.Fatal("no delta record is a base")
		}, false},
		{"retire", func() { mustOK(t, s.AuthorityRevert(sha256Sum(variant(6)))) }, false},
		{"orphan", func() { // a record nothing references, then one for an object written later
			df82Delta(t, s, base, variant(40))
			df82Delta(t, s, base, variant(41))
		}, false},
		{"serve-orphan", func() { put("c", "late", variant(41)) }, false},
		{"same-content", func() { put("c", "v07-copy", variant(7)) }, false},
		{"multipart-part", func() {
			id, err := s.CreateMultipartUpload("c", "mp", "application/octet-stream", nil)
			mustOK(t, err)
			upload = id
			_, err = s.UploadPart("c", "mp", id, 1, b4Body(77, 6<<20))
			mustOK(t, err)
		}, false},
		{"multipart-complete", func() {
			_, err := s.UploadPart("c", "mp", upload, 2, b4Body(78, 1<<20))
			mustOK(t, err)
			parts := []completedPart{}
			for _, p := range s.uploads[upload].parts {
				parts = append(parts, completedPart{PartNumber: p.partNumber, ETag: p.etag})
			}
			slices.SortFunc(parts, func(a, b completedPart) int { return cmp.Compare(a.PartNumber, b.PartNumber) })
			_, _, err = s.CompleteMultipartUpload("c", "mp", upload, parts)
			mustOK(t, err)
		}, false},
		{"more-versions", func() {
			for f := range 2 {
				put("b", fmt.Sprintf("fam%d", f), df82Version(f, 9))
			}
			_, err := s.AuthorityMigrate(AuthPolicy{MinSaving: 0.01, MaxDepth: 2, Apply: true, AllowRep: true, AllowDelta: true, Order: "oldest"})
			mustOK(t, err)
		}, false},
		{"gc2", maintain, false},
		{"snapshot-drop", func() { mustOK(t, s.deleteSnapshot(snaps[0])); snaps = snaps[1:] }, false},
		{"prune", func() { // the deleted served objects leave the history: their records die unlogged, orphans
			zero := 0
			res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "c", KeepLast: &zero})
			mustOK(t, err)
			mustOK(t, s.ApplyHistoryPrune(&res))
		}, false},
		{"gc3", maintain, false},
		{"revert-all", func() {
			_, err := s.AuthorityRevertAll()
			mustOK(t, err)
		}, true}, // lowering the format floor names no record: the log is incomplete
		{"gc4", maintain, false},
		{"reopen", func() {
			mustOK(t, s.Close())
			var err error
			s, err = openStoreWith(dir, true, true, true)
			mustOK(t, err)
		}, true},
		{"none2", func() {}, false},
	}
	deltas, flips, recReads := 0, 0, 0
	for _, st := range steps {
		st.do()
		for k := range markMemoRotation + 1 {
			rr, rep := df49Mark(t, s, true)
			if !rr.OK() {
				t.Fatalf("%s: scheduled mark has issues: %+v", st.name, rr.Issues)
			}
			expect := "delta"
			if k == 0 && (st.rebuild || st.name == "none") {
				expect = "rebuild"
			}
			if !strings.HasPrefix(rep.GraphMark, expect) {
				t.Fatalf("%s mark %d: graph %q, want %s", st.name, k, rep.GraphMark, expect)
			}
			if rep.GraphMark == "delta" {
				deltas++
			}
			flips += rep.GraphFlips
			recReads += rep.GraphRecordReads
			df82Check(t, s, fmt.Sprintf("%s mark %d", st.name, k), rr)
		}
		rr, rep := df49Mark(t, s, false)
		if rep.GraphMark != "audit" {
			t.Fatalf("%s: explicit mark %q", st.name, rep.GraphMark)
		}
		df82Check(t, s, st.name+" explicit", rr)
	}
	g := s.graph
	t.Logf("delta marks %d, side moves %d, record reads %d; live records %d", deltas, flips, recReads, len(g.bodies))
	if deltas == 0 || flips == 0 {
		t.Fatalf("the authority path was not exercised: %d delta marks, %d side moves", deltas, flips)
	}
}

// df82DeltaErr is df82Delta for goroutines: errors are returned.
func df82DeltaErr(s *Store, base, data []byte) error {
	bsha := sha256Sum(base)
	if br, err := s.authLoad(bsha); err != nil {
		return err
	} else if br == nil {
		if _, err := g1Pin(s, base); err != nil {
			return err
		}
	}
	sha := sha256Sum(data)
	if rec, err := s.authLoad(sha); err != nil || rec != nil {
		return err
	}
	blob, refs, err := xdEncode([]xdSrc{{bsha, base}}, data, 0)
	if err != nil {
		return err
	}
	rec := &authRecord{SHA: sha, Size: int64(len(data)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: refs}
	if rec.Pieces, err = s.authWritePieces(context.Background(), blob); err != nil {
		return err
	}
	if err := s.authPublish(rec); errors.Is(err, errAuthStale) {
		return nil // another writer published it first
	} else {
		return err
	}
}

// Records published and served objects written after T0 (transient roots) are live in the mark through their
// records; the next mark counts them persistently.
func TestDF82GraphTransientRecords(t *testing.T) {
	df49Verify(t)
	s, _ := df48Store(t)
	defer s.Close()
	base := b4Body(4243, 6000)
	variant := func(i int) []byte {
		b := slices.Clone(base)
		b[200+i] ^= 0x33
		return append(b, byte(i))
	}
	for i := range 6 {
		_, err := s.PutObject("b", fmt.Sprintf("k%02d", i), variant(i), "application/octet-stream", nil)
		mustOK(t, err)
	}
	df49Mark(t, s, true)
	rr, rep := df49MarkDuring(t, s, true, func() {
		for i := 6; i < 10; i++ {
			_, err := s.PutObject("b", fmt.Sprintf("k%02d", i), variant(i), "application/octet-stream", nil)
			mustOK(t, err)
			mustOK(t, df82DeltaErr(s, base, variant(i)))
		}
		mustOK(t, df82DeltaErr(s, base, variant(1))) // a persistent root's object gains a record after T0
	})
	if rep.GraphMark != "delta" || rr.JournalRootCount == 0 {
		t.Fatalf("mark %q, %d journal roots", rep.GraphMark, rr.JournalRootCount)
	}
	orr, err := s.reachabilityScan(false, nil)
	mustOK(t, err)
	got, _ := df49Sets(rr)
	for i, k := range orr.tbl.keys {
		if got[k] != orr.tbl.lens[i] {
			t.Fatalf("chunk %x live in the full scan, not in the mark", k[:4])
		}
	}
	if !slices.Equal(rr.AuthOrphans, orr.AuthOrphans) {
		t.Fatalf("orphan records %v, full scan %v (records reached by transient roots are not orphans)", rr.AuthOrphans, orr.AuthOrphans)
	}
	for k := range 2 {
		rr, rep = df49Mark(t, s, true)
		if rep.GraphMark != "delta" {
			t.Fatalf("mark %d: %q", k, rep.GraphMark)
		}
		df82Check(t, s, fmt.Sprintf("after transient %d", k), rr)
	}
}

// Writers write and delete objects while scheduled passes (graph marks, GC of orphan records and reclaimed CDC
// chunks, repack) run; between passes, as the server's optimize slices do, records are published for recent
// contents. Every acknowledged object reads back, the graph after the last mark matches
// the full scan exactly, and verify -deep is clean.
func TestDF82GraphConcurrentAuthority(t *testing.T) {
	if os.Getenv("DF82_BASE") != "" {
		graphAuthOn = false
		defer func() { graphAuthOn = true }()
	}
	df49Verify(t)
	s, _ := df48Store(t)
	defer s.Close()
	const keys = 32
	base := b4Body(4244, 8000)
	body := func(w, n int) []byte {
		b := slices.Clone(base)
		b[(w*977+n*31)%7000] ^= byte(n) | 1
		return append(b, byte(w), byte(n), byte(n>>8))
	}
	_, err := s.PutObject("c", "base", base, "application/octet-stream", nil) // keeps the shared base pin served
	mustOK(t, err)
	var mu sync.Mutex
	want := make([][]byte, keys)
	stop := make(chan struct{})
	done := make(chan error, 4)
	for w := range 4 {
		go func() {
			for n := 0; ; n++ {
				select {
				case <-stop:
					done <- nil
					return
				default:
				}
				k := w*(keys/4) + n%(keys/4)
				data := body(w, n)
				var err error
				if n%9 == 4 {
					err = s.DeleteObject("b", fmt.Sprintf("k%02d", k))
					data = nil
				} else {
					_, err = s.PutObject("b", fmt.Sprintf("k%02d", k), data, "application/octet-stream", nil)
				}
				if err != nil {
					done <- fmt.Errorf("worker %d op %d: %w", w, n, err)
					return
				}
				mu.Lock()
				want[k] = data
				mu.Unlock()
			}
		}()
	}
	// Records for some current contents, as an optimize slice publishes them while writers continue. (Revert is
	// an offline command: the store is exclusively locked, so it never races writers; the sequential oracle test
	// covers it. Raced against writers under ZEROS3_G1_RETIRE_ALL, the hook's stand-in gc retires chunks revert
	// has just rematerialized, with the graph off as well: 4/16 runs.)
	slice := func(p int) {
		mu.Lock()
		cur := slices.Clone(want)
		mu.Unlock()
		for k, data := range cur {
			if data != nil && (k+p)%3 == 0 {
				mustOK(t, df82DeltaErr(s, base, data))
			}
		}
	}
	deltas, inconclusive := 0, 0
	for p := range 30 {
		opt := defaultMaintOptions()
		opt.reuse = p%5 != 4
		rep, err := s.maintainOnline(t.Context(), opt)
		if err != nil {
			close(stop)
			t.Fatalf("pass %d: %v (graph %q, issues %+v)", p, err, rep.GraphMark, rep.Issues)
		}
		if rep.GraphMark == "delta" {
			deltas++
		}
		t.Logf("pass %d: %s", p, rep.GraphMark)
		if strings.HasPrefix(rep.GraphMark, "none") {
			t.Fatalf("pass %d dropped the graph: %s", p, rep.GraphMark)
		}
		if rep.GraphAudit != "" {
			inconclusive++
		}
		slice(p)
		if p%3 == 0 {
			zero := 1
			res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
			mustOK(t, err)
			mustOK(t, s.ApplyHistoryPrune(&res))
		}
	}
	close(stop)
	for range 4 {
		mustOK(t, <-done)
	}
	if deltas == 0 {
		t.Fatal("no delta mark under concurrent authority changes")
	}
	rr, rep := df49Mark(t, s, true)
	if rep.GraphMark != "delta" {
		t.Fatalf("final mark %q", rep.GraphMark)
	}
	df82Check(t, s, "after concurrent authority changes", rr)
	opt := defaultMaintOptions()
	opt.reuse = true
	_, err = s.maintainOnline(t.Context(), opt)
	mustOK(t, err)
	for i := range keys {
		_, got, err := s.GetObject("b", fmt.Sprintf("k%02d", i))
		if want[i] == nil {
			if err == nil {
				t.Fatalf("k%02d: deleted object reads", i)
			}
			continue
		}
		mustOK(t, err)
		if !slices.Equal(got, want[i]) {
			t.Fatalf("k%02d: content differs", i)
		}
	}
	res, err := s.Verify(true)
	mustOK(t, err)
	if !res.OK() {
		t.Fatalf("verify -deep: %+v", res.Issues)
	}
	t.Logf("%d delta marks, %d explicit audits inconclusive (records changed during the scan)", deltas, inconclusive)
}

// Representation roots (shadow mode, SQLite objects): roots built with objects, kept by retained versions and
// snapshots, retired, rebuilt and orphaned by pruning; every scheduled mark advances the graph by delta and agrees
// exactly with the full scan.
func TestDF82GraphRepresentationRoots(t *testing.T) {
	df49Verify(t)
	s, dir := df48Store(t)
	defer func() { s.Close() }()
	s.setRepMode(repModeShadow)
	put := func(k string, data []byte) {
		_, err := s.PutObject("b", k, data, "application/octet-stream", nil)
		mustOK(t, err)
	}
	for i := range 6 {
		put(fmt.Sprintf("db%d", i), repTestSQLite(40+i, 4096, int64(i)))
	}
	if !s.rep.mayHaveRoots.Load() {
		t.Fatal("no representation root was built")
	}
	head := func(k string) manifestV1 {
		e, _, err := s.HeadObject("b", k)
		mustOK(t, err)
		m, _, err := s.readManifestSHA(e.manifestUUID, e.manifestSHA256)
		mustOK(t, err)
		return m
	}
	maintain := func() {
		opt := defaultMaintOptions()
		opt.reuse = true
		_, err := s.maintainOnline(t.Context(), opt)
		mustOK(t, err)
	}
	var snapID string
	steps := []struct {
		name    string
		do      func()
		rebuild bool
	}{
		{"none", func() {}, true},
		{"add", func() { put("db6", repTestSQLite(47, 4096, 6)) }, false},
		{"overwrite", func() { put("db0", repTestSQLiteUpdate(repTestSQLite(40, 4096, 0), 4096, []int{2, 5}, 99)) }, false},
		{"retire-root", func() { mustOK(t, s.retireRepRoot(head("db1").ManifestUUID)) }, false},
		{"rebuild-root", func() { mustOK(t, s.repBuild(head("db1"))) }, false},
		{"snapshot", func() {
			entries, err := s.captureSnapshotEntries("b", "")
			mustOK(t, err)
			snapID = newUUIDv7()
			mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snapID,
				CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}))
		}, false},
		{"delete", func() { mustOK(t, s.DeleteObject("b", "db2")) }, false},
		{"prune", func() {
			zero := 0
			res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
			mustOK(t, err)
			mustOK(t, s.ApplyHistoryPrune(&res))
		}, false},
		{"snapshot-drop", func() { mustOK(t, s.deleteSnapshot(snapID)) }, false},
		{"gc", maintain, false},
		{"reopen", func() {
			mustOK(t, s.Close())
			var err error
			s, err = openStoreWith(dir, true, true, true)
			mustOK(t, err)
			s.setRepMode(repModeShadow)
		}, true},
		{"after-reopen", func() { put("db7", repTestSQLite(49, 4096, 7)) }, false},
	}
	deltas, orphaned := 0, 0
	for _, st := range steps {
		st.do()
		for k := range markMemoRotation + 1 {
			rr, rep := df49Mark(t, s, true)
			if !rr.OK() {
				t.Fatalf("%s: scheduled mark has issues: %+v", st.name, rr.Issues)
			}
			if k == 0 {
				t.Logf("%s: %s, %d live roots, %d orphan roots", st.name, rep.GraphMark, rr.RepRoots, len(rr.RepOrphanRoots))
			}
			orphaned += len(rr.RepOrphanRoots)
			expect := "delta"
			if k == 0 && st.rebuild {
				expect = "rebuild"
			}
			if !strings.HasPrefix(rep.GraphMark, expect) {
				t.Fatalf("%s mark %d: graph %q, want %s", st.name, k, rep.GraphMark, expect)
			}
			if rep.GraphMark == "delta" {
				deltas++
			}
			df82Check(t, s, fmt.Sprintf("%s mark %d", st.name, k), rr)
		}
		rr, rep := df49Mark(t, s, false)
		if rep.GraphMark != "audit" {
			t.Fatalf("%s: explicit mark %q", st.name, rep.GraphMark)
		}
		df82Check(t, s, st.name+" explicit", rr)
	}
	if len(s.graph.reps) == 0 || deltas == 0 || orphaned == 0 {
		t.Fatalf("roots %d, delta marks %d, orphan roots %d: the representation path was not exercised", len(s.graph.reps), deltas, orphaned)
	}
}
