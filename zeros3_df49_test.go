package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// DF49: the incremental live graph. Every mark the graph advances is compared with an independent full scan of
// the current namespace: live chunks with lengths, live manifest digests and UUIDs, and the exact multiplicities
// (roots per manifest, closure entries per chunk, roots per UUID).

// df49Mark runs one online mark the way maintainPass does (markLive) and returns it with its report.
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
	mustOK(t, err)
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
	lists := map[[32]byte]bool{}
	for sha, id := range ids {
		m, _, err := s.readManifestSHA(id, sha)
		mustOK(t, err)
		_, rows := df145Nodes(t, s, id, sha)
		for _, ch := range m.Chunks[len(rows):] { // a paged manifest's own rows
			d, err := decodeHexSHA256(ch.SHA256)
			mustOK(t, err)
			c.chunks[d]++
			c.lens[d] = ch.Length
		}
		if rows != nil {
			raw := df145Raw(t, s, id, sha)
			df170Closure(t, s, [32]byte(raw[6:]), true, lists, func(sum [32]byte, n int64) {
				c.chunks[sum]++
				c.lens[sum] = n
			})
		}
	}
	return c, rr
}

// df170Closure counts, from the documented node layout, every distinct node of a paged list once, however many lists
// and places name it, and with rows also each row of a leaf. seen: true when a node's rows are counted too.
func df170Closure(t testing.TB, s *Store, sum [32]byte, rows bool, seen map[[32]byte]bool, count func(sum [32]byte, n int64)) {
	had, ok := seen[sum]
	if ok && (had || !rows) {
		return
	}
	b, err := s.casRead(sum)
	if err != nil {
		t.Fatalf("list node %x: %v", sum[:4], err)
	}
	if !ok {
		count(sum, int64(len(b)))
	}
	seen[sum] = rows
	leaf := b[4] == 0
	for b = b[8:]; len(b) > 0; {
		if !leaf {
			df170Closure(t, s, [32]byte(b), rows, seen, count)
			b = b[48:]
			continue
		}
		if rows {
			count([32]byte(b), int64(binary.LittleEndian.Uint32(b[32:])))
		}
		b = b[36:]
	}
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

// df49LooseStore writes objects without segments: chunks and manifests are files.
func df49LooseStore(t *testing.T) (*Store, string) {
	t.Helper()
	old := smallObjectSegments
	smallObjectSegments = false
	t.Cleanup(func() { smallObjectSegments = old })
	return df48Store(t)
}

// Over a chronological sequence of mutations, every scheduled mark advances the graph by delta and agrees
// exactly with an independent full scan; explicit marks and graph-breaking events rebuild it.
func TestDF49GraphMatchesFullScan(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline") // DF49: the live graph is admitted only without authority bodies; the hook gives every manifest one
	df49Verify(t)
	s, dir := df48Store(t)
	defer func() { s.Close() }()
	put := func(b, k string, seed, n int) {
		_, err := s.PutObject(b, k, b4Body(seed, n), "application/octet-stream", nil)
		mustOK(t, err)
	}
	for i := range 40 {
		put("b", fmt.Sprintf("s%03d", i), i, 300+37*i)      // small: packed in segments
		put("c", fmt.Sprintf("l%03d", i), 1000+i, 70<<10+i) // larger: loose chunks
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
	var upload string
	steps := []struct {
		name    string
		do      func()
		rebuild bool // the step breaks the graph's premise: the next scheduled mark rebuilds it
	}{
		{"none", func() {}, false},
		{"overwrite", func() {
			for i := range 10 {
				put("b", fmt.Sprintf("s%03d", i), 500+i, 400)
			}
		}, false},
		{"overwrite-twice", func() {
			put("b", "s001", 900, 500)
			put("b", "s001", 901, 501)
		}, false},
		{"snapshot", func() { snap("c") }, false},
		{"delete", func() {
			for i := 5; i < 15; i++ {
				mustOK(t, s.DeleteObject("c", fmt.Sprintf("l%03d", i)))
			}
		}, false},
		{"revive-same-content", func() { put("c", "l005", 1005, 70<<10+5) }, false},
		{"prune", func() {
			zero := 0
			res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
			mustOK(t, err)
			mustOK(t, s.ApplyHistoryPrune(&res))
		}, false},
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
			if parts[0].PartNumber > parts[1].PartNumber {
				parts[0], parts[1] = parts[1], parts[0]
			}
			_, _, err = s.CompleteMultipartUpload("c", "mp", upload, parts)
			mustOK(t, err)
		}, false},
		{"multipart-abort", func() {
			id, err := s.CreateMultipartUpload("c", "mp2", "application/octet-stream", nil)
			mustOK(t, err)
			_, err = s.UploadPart("c", "mp2", id, 1, b4Body(79, 6<<20))
			mustOK(t, err)
			mustOK(t, s.AbortMultipartUpload("c", "mp2", id))
		}, false},
		{"copy-same-content", func() { put("b", "dup", 3, 300+37*3) }, false},
		{"loose-writes", func() {
			old := smallObjectSegments
			smallObjectSegments = false
			defer func() { smallObjectSegments = old }()
			put("c", "loose-a", 2000, 30<<10)
			put("c", "l020", 2001, 20<<10)
			put("b", "dup-loose", 3, 300+37*3) // same content as a packed object
		}, false},
		{"restore-version", func() {
			rows, err := s.historyRows("b", "", "s002")
			mustOK(t, err)
			if l := rows["s002"]; len(l) > 0 {
				_, _, err := s.RestoreObjectVersion("b", "s002", l[0].versionID)
				mustOK(t, err)
			}
		}, false},
		{"consolidate", func() { mustOK(t, s.nsConsolidate(false)) }, false},
		{"after-consolidate", func() {
			put("b", "s003", 950, 333)
			mustOK(t, s.DeleteObject("b", "s004"))
		}, false},
		{"maintain", func() {
			opt := defaultMaintOptions()
			opt.reuse = true
			_, err := s.maintainOnline(t.Context(), opt)
			mustOK(t, err)
		}, false},
		{"snapshot-drop", func() { mustOK(t, s.deleteSnapshot(snaps[0])); snaps = snaps[1:] }, false},
		{"reopen", func() {
			mustOK(t, s.Close())
			var err error
			s, err = openStoreWith(dir, true, true, true)
			mustOK(t, err)
		}, true},
		{"none2", func() {}, false},
	}
	deltas := 0
	for round := range 2 {
		for _, st := range steps {
			st.do()
			rebuild := st.rebuild
			if round == 1 { // an explicit mark first: it audits the delta against its full scan
				rr, rep := df49Mark(t, s, false)
				want := "audit"
				if st.name == "reopen" {
					want = "rebuild: explicit"
				}
				if rep.GraphMark != want || rr.ManifestsReused != 0 {
					t.Fatalf("%s: explicit mark %q reused %d, want %q", st.name, rep.GraphMark, rr.ManifestsReused, want)
				}
				if s.graph != nil {
					df49Check(t, s, st.name+" explicit first", rr)
				}
				rebuild = s.graph == nil
			}
			for k := range markMemoRotation + 1 { // every rotation slice
				rr, rep := df49Mark(t, s, true)
				if !rr.OK() {
					t.Fatalf("round %d %s: scheduled mark has issues: %+v", round, st.name, rr.Issues)
				}
				expect := "delta"
				if k == 0 && rebuild {
					expect = "rebuild"
				}
				if !strings.HasPrefix(rep.GraphMark, expect) && !(round == 0 && st.name == "none" && k == 0) {
					t.Fatalf("round %d %s mark %d: graph %q, want %s", round, st.name, k, rep.GraphMark, expect)
				}
				if rep.GraphMark == "delta" {
					deltas++
				}
				df49Check(t, s, fmt.Sprintf("round %d %s mark %d", round, st.name, k), rr)
			}
			if round == 1 {
				continue
			}
			rr, rep := df49Mark(t, s, false)
			if rep.GraphMark != "audit" || rr.ManifestsReused != 0 {
				t.Fatalf("%s: explicit mark %q reused %d", st.name, rep.GraphMark, rr.ManifestsReused)
			}
			df49Check(t, s, st.name+" explicit", rr)
		}
	}
	if deltas == 0 {
		t.Fatal("no mark advanced the graph by delta")
	}
}

// A log that overflowed, a mark in between and an authority body each make the next scheduled mark rebuild.
func TestDF49GraphRebuildsOnBrokenPremise(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline") // DF49: the live graph is admitted only without authority bodies; the hook gives every manifest one
	df49Verify(t)
	s, _ := df48Store(t)
	defer s.Close()
	for i := range 20 {
		_, err := s.PutObject("b", fmt.Sprintf("k%02d", i), b4Body(i, 500), "application/octet-stream", nil)
		mustOK(t, err)
	}
	df49Mark(t, s, true)
	if _, rep := df49Mark(t, s, true); rep.GraphMark != "delta" {
		t.Fatalf("second mark: %q", rep.GraphMark)
	}
	old := graphLogCap
	graphLogCap = 4
	for i := range 6 {
		_, err := s.PutObject("b", fmt.Sprintf("k%02d", i), b4Body(100+i, 500), "application/octet-stream", nil)
		mustOK(t, err)
	}
	graphLogCap = old
	rr, rep := df49Mark(t, s, true)
	if rep.GraphMark != "rebuild: namespace log incomplete" {
		t.Fatalf("after overflow: %q", rep.GraphMark)
	}
	df49Check(t, s, "overflow", rr)
	// A capture the graph did not see (a mark that failed after maintBegin).
	s.maintMu.Lock()
	ep, err := s.maintBegin()
	mustOK(t, err)
	s.maintEnd(ep)
	s.maintMu.Unlock()
	if rr, rep = df49Mark(t, s, true); rep.GraphMark != "rebuild: a mark in between" {
		t.Fatalf("after a lost capture: %q", rep.GraphMark)
	}
	df49Check(t, s, "lost capture", rr)
	// DF82: the graph follows representation roots and authority bodies, so they keep the store in the graph;
	// with that switched off (graphAuthOn, the DF49 admission) they take it out (the DF48 memo serves it).
	s.rep.mayHaveRoots.Store(true)
	if _, rep = df49Mark(t, s, true); rep.GraphMark != "delta" || s.graph == nil {
		t.Fatalf("with representation roots: %q, graph %v", rep.GraphMark, s.graph != nil)
	}
	graphAuthOn = false
	defer func() { graphAuthOn = true }()
	if _, rep = df49Mark(t, s, true); rep.GraphMark != "" || s.graph != nil {
		t.Fatalf("with representation roots, DF49 admission: %q, graph %v", rep.GraphMark, s.graph != nil)
	}
}

// Damage of a manifest the graph counts is found by the rotation within one round of slices: until then the
// graph keeps exactly the intact closure; the mark that reads it falls back to the full scan, which reports it.
func TestDF49GraphDamageWithinRotation(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline") // DF49: the live graph is admitted only without authority bodies; the hook gives every manifest one
	s, dir := df49LooseStore(t)
	defer s.Close()
	for i := range 30 {
		_, err := s.PutObject("c", fmt.Sprintf("l%02d", i), b4Body(i, 70<<10+i), "application/octet-stream", nil)
		mustOK(t, err)
	}
	df49Mark(t, s, true)
	intact, _ := df49Sets(func() reachabilityResult { rr, _ := df49Mark(t, s, true); return rr }())
	// Victim: a loose manifest file (large objects keep their manifest as a file).
	objs, err := s.snapshotNamespace()
	mustOK(t, err)
	var victim string
	for _, o := range objs {
		p := filepath.Join(dir, "manifests", o.entry.manifestUUID+".json")
		if _, err := os.Stat(p); err == nil {
			victim = p
			break
		}
	}
	if victim == "" {
		t.Fatal("fixture: no manifest file")
	}
	data, err := os.ReadFile(victim)
	mustOK(t, err)
	data[len(data)/2] ^= 0xff
	mustOK(t, os.WriteFile(victim, data, 0o644))
	found := false
	for p := range markMemoRotation + 1 {
		rr, rep := df49Mark(t, s, true)
		if !rr.OK() {
			if !strings.HasPrefix(rep.GraphMark, "none: rotation read") {
				t.Fatalf("pass %d: damage found by %q", p, rep.GraphMark)
			}
			found = true
			break
		}
		if rep.GraphMark != "delta" {
			t.Fatalf("pass %d: %q before the damage was read", p, rep.GraphMark)
		}
		if live, _ := df49Sets(rr); !maps.Equal(live, intact) {
			t.Fatalf("pass %d: live set changed before the damage was read", p)
		}
	}
	if !found {
		t.Fatal("damage not found within one rotation")
	}
	if s.graph != nil {
		t.Fatal("graph kept after damage")
	}
	// Explicit and scheduled marks keep refusing until the damage is repaired.
	if rr, _ := df49Mark(t, s, true); rr.OK() {
		t.Fatal("a later scheduled mark is clean")
	}
}

// A live loose chunk that disappears is found by the very next scheduled mark.
func TestDF49GraphLooseChunkCheckedEveryMark(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline") // DF49: the live graph is admitted only without authority bodies; the hook gives every manifest one
	s, dir := df49LooseStore(t)
	defer s.Close()
	for i := range 10 {
		_, err := s.PutObject("c", fmt.Sprintf("l%02d", i), b4Body(i, 70<<10+i), "application/octet-stream", nil)
		mustOK(t, err)
	}
	df49Mark(t, s, true)
	if _, rep := df49Mark(t, s, true); rep.GraphMark != "delta" {
		t.Fatalf("%q", rep.GraphMark)
	}
	g := s.graph
	if len(g.loose) == 0 {
		t.Fatal("fixture: no loose chunk")
	}
	sum := g.loose[0]
	mustOK(t, os.Remove(s.chunkPath(sum)))
	_ = dir
	rr, rep := df49Mark(t, s, true)
	if rr.OK() || rep.GraphMark != "none: chunk check" {
		t.Fatalf("missing loose chunk: ok %v, %q", rr.OK(), rep.GraphMark)
	}
	if rr.deletionSafe() != true || len(rr.damagedDigests()) != 1 {
		t.Fatalf("leaf damage expected: %+v", rr.Issues)
	}
}

// A deleted snapshot's roots are subtracted when the graph kept them; beyond the root budget it rebuilds.
func TestDF49GraphSnapshotDelete(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline") // DF49: the live graph is admitted only without authority bodies; the hook gives every manifest one
	df49Verify(t)
	s, _ := df48Store(t)
	defer s.Close()
	for i := range 40 {
		_, err := s.PutObject("b", fmt.Sprintf("d%d/k%02d", i/10, i), b4Body(i, 300+i), "application/octet-stream", nil)
		mustOK(t, err)
	}
	snap := func(n int, prefix string) string {
		entries, err := s.captureSnapshotEntries("b", prefix)
		mustOK(t, err)
		id := fmt.Sprintf("0190a000-0000-7000-8000-%012d", n)
		mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
			CreatedAt: time.Unix(1810000000, 0).UTC(), SourceBucket: "b", SourcePrefix: prefix, Entries: entries}))
		return id
	}
	defer func(c int) { graphSnapRootCap = c }(graphSnapRootCap)
	graphSnapRootCap = 15
	s.writeSnapCatalogs = false // roots of descriptors; catalogs keep none
	small, big := snap(1, "d0"), snap(2, "")
	df49Mark(t, s, true)
	if g := s.graph; !g.snaps[small].kept || g.snaps[big].kept || g.sroots != 10 {
		t.Fatalf("kept: small %v big %v roots %d", g.snaps[small].kept, g.snaps[big].kept, g.sroots)
	}
	for i := range 10 { // the snapshot is the only root of the old versions now
		_, err := s.PutObject("b", fmt.Sprintf("d0/k%02d", i), b4Body(i+100, 333), "application/octet-stream", nil)
		mustOK(t, err)
	}
	df49Mark(t, s, true)
	mustOK(t, s.deleteSnapshot(small))
	rr, rep := df49Mark(t, s, true)
	if rep.GraphMark != "delta" || s.graph.sroots != 0 {
		t.Fatalf("kept snapshot deleted: %q, roots %d", rep.GraphMark, s.graph.sroots)
	}
	df49Check(t, s, "small deleted", rr)
	mustOK(t, s.deleteSnapshot(big))
	rr, rep = df49Mark(t, s, true)
	if rep.GraphMark != "rebuild: snapshot dropped" {
		t.Fatalf("unkept snapshot deleted: %q", rep.GraphMark)
	}
	df49Check(t, s, "big deleted", rr)
}

// Pack usage follows liveness alone: deleted and pruned objects write no pack record (the locator levels are the
// same before and after), so their dead records are re-counted from the graph's flip sets only.
func TestDF49UsageFollowsFlips(t *testing.T) {
	splitJournalWriter(t)           // DF75: the flip-only usage path needs delete-only intervals without new records; a unit is a record
	g1CDCSpecific(t, "cdcbaseline") // DF49: the live graph is admitted only without authority bodies; the hook gives every manifest one
	df49Verify(t)
	s, _ := df48Store(t)
	defer s.Close()
	for i := range 300 {
		_, err := s.PutObject("b", fmt.Sprintf("k%03d", i), b4Body(i, 1500+i), "application/octet-stream", nil)
		mustOK(t, err)
	}
	s.sealSegments()
	sealed := 0
	for _, p := range s.packSnap().packs {
		if !p.open {
			sealed += p.records
		}
	}
	if sealed < 300 {
		t.Fatalf("fixture: %d records in sealed packs", sealed)
	}
	df49Mark(t, s, true)
	df49Mark(t, s, true) // the usage counts of a delta mark
	flipped := 0
	for round := range 4 {
		before := slices.Clone(s.packSnap().levels)
		for i := range 10 {
			mustOK(t, s.DeleteObject("b", fmt.Sprintf("k%03d", round*10+i)))
		}
		zero := 0 // the deleted versions leave the history: their closures die
		res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
		mustOK(t, err)
		mustOK(t, s.ApplyHistoryPrune(&res))
		if !slices.Equal(before, s.packSnap().levels) {
			t.Fatalf("round %d: deletes changed the locator levels", round)
		}
		_, rep := df49Mark(t, s, true)
		if rep.GraphMark != "delta" {
			t.Fatalf("round %d: %q", round, rep.GraphMark)
		}
		if u := s.usage; u == nil || u.g != s.graph {
			t.Fatalf("round %d: no usage cache", round)
		}
		if s.graph.chunks.live != 300-10*(round+1) {
			t.Fatalf("round %d: %d live chunks", round, s.graph.chunks.live)
		}
		flipped++
	}
	if d := graphUsageDeltas.Load(); d < int64(flipped) {
		t.Fatalf("%d incremental usages for %d flip-only marks", d, flipped)
	}
	// New records without a liveness change: live content written again under new keys lands in a new pack.
	levels := len(s.packSnap().levels)
	for i := 100; i < 140; i++ {
		_, err := s.PutObject("c", fmt.Sprintf("dup%03d", i), b4Body(i, 1500+i), "application/octet-stream", nil)
		mustOK(t, err)
	}
	s.sealSegments()
	live := s.graph.chunks.live
	if _, rep := df49Mark(t, s, true); rep.GraphMark != "delta" || s.graph.chunks.live != live {
		t.Fatalf("duplicates: %q, live chunks %d -> %d", rep.GraphMark, live, s.graph.chunks.live)
	}
	t.Logf("locator levels %d -> %d", levels, len(s.packSnap().levels))
}

// An explicit mark audits the graph against its full scan: a graph that lost or gained a chunk is dropped and the
// next scheduled mark rebuilds it.
func TestDF49ExplicitAuditCatchesDrift(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline") // DF49: the live graph is admitted only without authority bodies; the hook gives every manifest one
	s, _ := df48Store(t)
	defer s.Close()
	for i := range 30 {
		_, err := s.PutObject("b", fmt.Sprintf("k%02d", i), b4Body(i, 600+i), "application/octet-stream", nil)
		mustOK(t, err)
	}
	df49Mark(t, s, true)
	for _, tamper := range []struct {
		name string
		do   func(g *liveGraph)
		want string
	}{
		{"lost chunk", func(g *liveGraph) {
			for i := range g.chunks.keys {
				if c := g.chunks.cnt[i]; c > 0 {
					g.chunks.add(i, -int64(c))
					return
				}
			}
		}, "none: audit: chunk missing"},
		{"extra chunk", func(g *liveGraph) {
			p := g.chunks.slot(sha256.Sum256([]byte("df49 extra")))
			g.chunks.lens[p] = 7
			g.chunks.add(p, 1)
		}, "none: audit: extra chunks"},
		{"extra manifest", func(g *liveGraph) {
			p := g.mans.slot(sha256.Sum256([]byte("df49 extra manifest")))
			g.mans.add(p, 1)
		}, "none: audit: extra manifests"},
	} {
		_, err := s.PutObject("b", "k00", b4Body(99, 640), "application/octet-stream", nil)
		mustOK(t, err)
		if _, rep := df49Mark(t, s, false); rep.GraphMark != "audit" {
			t.Fatalf("%s: clean explicit mark %q", tamper.name, rep.GraphMark)
		}
		g := s.graph
		g.mu.Lock()
		tamper.do(g)
		g.mu.Unlock()
		rr, rep := df49Mark(t, s, false)
		if rep.GraphMark != tamper.want || s.graph != nil || !rr.OK() {
			t.Fatalf("%s: explicit mark %q, graph kept %v, ok %v", tamper.name, rep.GraphMark, s.graph != nil, rr.OK())
		}
		rr, rep = df49Mark(t, s, true)
		if !strings.HasPrefix(rep.GraphMark, "rebuild") {
			t.Fatalf("%s: next mark %q", tamper.name, rep.GraphMark)
		}
		df49Check(t, s, tamper.name, rr)
	}
}

// Writes after T0 are the mark's transient roots: the mark's live set includes them; the next mark finds them in
// the namespace log and counts them persistently.
func TestDF49GraphTransientRoots(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline") // DF49: the live graph is admitted only without authority bodies; the hook gives every manifest one
	df49Verify(t)
	s, _ := df48Store(t)
	defer s.Close()
	for i := range 20 {
		_, err := s.PutObject("b", fmt.Sprintf("k%02d", i), b4Body(i, 400+i), "application/octet-stream", nil)
		mustOK(t, err)
	}
	df49Mark(t, s, true)
	var during [][32]byte
	rr, rep := df49MarkDuring(t, s, true, func() {
		for i := range 5 {
			_, err := s.PutObject("b", fmt.Sprintf("n%02d", i), b4Body(500+i, 600+i), "application/octet-stream", nil)
			mustOK(t, err)
			e, _, err := s.HeadObject("b", fmt.Sprintf("n%02d", i))
			mustOK(t, err)
			during = append(during, e.manifestSHA256)
		}
		_, err := s.PutObject("b", "k00", b4Body(900, 450), "application/octet-stream", nil)
		mustOK(t, err)
	})
	if rep.GraphMark != "delta" || rr.JournalRootCount == 0 {
		t.Fatalf("mark %q, %d journal roots", rep.GraphMark, rr.JournalRootCount)
	}
	live := rr.liveSet()
	for _, sha := range during {
		if !live.has(sha) || !live.hasManifest(sha) {
			t.Fatal("a manifest written after T0 is not live in the mark")
		}
	}
	wantChunks, _ := df49Sets(rr)
	full := df48Oracle(t, s)
	for k, n := range full {
		if wantChunks[k] != n {
			t.Fatalf("chunk %x of the current namespace missing from the mark", k[:4])
		}
	}
	rr, rep = df49Mark(t, s, true)
	if rep.GraphMark != "delta" {
		t.Fatalf("next mark %q", rep.GraphMark)
	}
	df49Check(t, s, "after transient", rr)
}

// Writers race scheduled passes (graph marks, GC and repack): every acknowledged object reads back by content,
// and the graph after the last mark matches the full scan exactly.
func TestDF49GraphConcurrentWrites(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline") // DF49: the live graph is admitted only without authority bodies; the hook gives every manifest one
	df49Verify(t)
	s, _ := df48Store(t)
	defer s.Close()
	const keys = 64
	want := make([][]byte, keys)
	for i := range keys {
		want[i] = b4Body(i, 200+i*13)
		_, err := s.PutObject("b", fmt.Sprintf("k%02d", i), want[i], "application/octet-stream", nil)
		mustOK(t, err)
	}
	stop := make(chan struct{})
	done := make(chan error, 4)
	for w := range 4 {
		go func() {
			n := 0
			for {
				select {
				case <-stop:
					done <- nil
					return
				default:
				}
				k := w*(keys/4) + n%(keys/4)
				body := b4Body(10000*(w+1)+n, 150+n%900)
				var err error
				if n%7 == 3 {
					err = s.DeleteObject("b", fmt.Sprintf("k%02d", k))
					body = nil
				} else {
					_, err = s.PutObject("b", fmt.Sprintf("k%02d", k), body, "application/octet-stream", nil)
				}
				if err != nil {
					done <- err
					return
				}
				want[k] = body // each worker owns its keys
				n++
			}
		}()
	}
	deltas := 0
	for p := range 30 {
		opt := defaultMaintOptions()
		opt.reuse = p%5 != 4 // every fifth pass explicit
		rep, err := s.maintainOnline(t.Context(), opt)
		if err != nil {
			close(stop)
			t.Fatalf("pass %d: %v", p, err)
		}
		if rep.GraphMark == "delta" {
			deltas++
		}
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
		t.Fatal("no delta mark under concurrent writes")
	}
	if graphUsageDeltas.Load() == 0 {
		t.Fatal("no incremental pack usage under concurrent writes")
	}
	rr, rep := df49Mark(t, s, true)
	if rep.GraphMark != "delta" {
		t.Fatalf("final mark %q", rep.GraphMark)
	}
	df49Check(t, s, "after concurrent writes", rr)
	opt := defaultMaintOptions()
	opt.reuse = true
	_, err := s.maintainOnline(t.Context(), opt)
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
		if string(got) != string(want[i]) {
			t.Fatalf("k%02d: content differs", i)
		}
	}
	res, err := s.Verify(true)
	mustOK(t, err)
	if !res.OK() {
		t.Fatalf("verify -deep: %+v", res.Issues)
	}
}
