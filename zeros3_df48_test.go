package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// DF48: the mark memo (verified closures reused by scheduled passes) and the dirty gate's inputs.

// df48Mark runs one online mark the way maintainPass does and returns its live digests with lengths.
func df48Mark(t *testing.T, s *Store, reuse bool) (map[[32]byte]int64, reachabilityResult) {
	t.Helper()
	s.maintMu.Lock()
	defer s.maintMu.Unlock()
	ep, err := s.maintBegin()
	mustOK(t, err)
	defer s.maintEnd(ep)
	jEnd, _ := s.journalEnd()
	mans, parts, err := s.journalRoots(ep.jOff, jEnd, ep.jSeq)
	mustOK(t, err)
	opt := defaultMaintOptions()
	opt.reuse = reuse
	memo := s.markMemoFor(opt)
	rr, err := s.reachabilityScanOpts(reachOpts{mark: &maintMark{ep: ep, mans: mans, parts: parts, jEnd: jEnd}, memo: memo})
	mustOK(t, err)
	s.markMemoDone(memo, &rr)
	out := map[[32]byte]int64{}
	for i, k := range rr.tbl.keys {
		out[k] = rr.tbl.lens[i]
	}
	return out, rr
}

// df48Oracle is the full scan of the current namespace (verify's scan): every manifest read.
func df48Oracle(t *testing.T, s *Store) map[[32]byte]int64 {
	t.Helper()
	rr, err := s.reachabilityScan(false, nil)
	mustOK(t, err)
	if !rr.OK() {
		t.Fatalf("oracle scan has issues: %+v", rr.Issues)
	}
	out := map[[32]byte]int64{}
	for i, k := range rr.tbl.keys {
		out[k] = rr.tbl.lens[i]
	}
	return out
}

func df48Store(t *testing.T) (*Store, string) {
	t.Helper()
	dir := t.TempDir()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.CreateBucket("c"))
	return s, dir
}

// Over a sequence of mutations, every reuse mark's live set equals both a fresh mark's and the full scan's;
// the memo holds exactly the sound manifests of the last mark and is reused.
func TestDF48MemoMarkMatchesFullScan(t *testing.T) {
	s, _ := df48Store(t)
	defer s.Close()
	put := func(b, k string, seed, n int) {
		_, err := s.PutObject(b, k, b4Body(seed, n), "application/octet-stream", nil)
		mustOK(t, err)
	}
	for i := range 40 {
		put("b", fmt.Sprintf("s%03d", i), i, 300+37*i)      // small: packed in segments
		put("c", fmt.Sprintf("l%03d", i), 1000+i, 70<<10+i) // larger: loose chunks
	}
	snap := func(bucket string) {
		entries, err := s.captureSnapshotEntries(bucket, "")
		mustOK(t, err)
		mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(),
			CreatedAt: time.Now().UTC(), SourceBucket: bucket, Entries: entries}))
	}
	var reused int
	steps := []struct {
		name string
		do   func()
	}{
		{"none", func() {}},
		{"overwrite", func() {
			for i := range 10 {
				put("b", fmt.Sprintf("s%03d", i), 500+i, 400)
			}
		}},
		{"snapshot", func() { snap("c") }},
		{"delete", func() {
			for i := 5; i < 15; i++ {
				mustOK(t, s.DeleteObject("c", fmt.Sprintf("l%03d", i)))
			}
		}},
		{"prune", func() {
			zero := 0
			res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
			mustOK(t, err)
			mustOK(t, s.ApplyHistoryPrune(&res))
		}},
		{"multipart", func() {
			id, err := s.CreateMultipartUpload("c", "mp", "application/octet-stream", nil)
			mustOK(t, err)
			_, err = s.UploadPart("c", "mp", id, 1, b4Body(77, 6<<20))
			mustOK(t, err)
		}},
		{"copy-same-content", func() { put("b", "dup", 3, 300+37*3) }},
		{"none2", func() {}},
		{"maintain", func() {
			_, err := s.maintainOnline(t.Context(), defaultMaintOptions())
			mustOK(t, err)
		}},
	}
	for round := range 2 {
		for _, st := range steps {
			st.do()
			for range markMemoRotation + 1 { // every slice: a reuse mark must agree whichever keys it re-reads
				got, rr := df48Mark(t, s, true)
				if !rr.OK() {
					t.Fatalf("%s: reuse mark has issues: %+v", st.name, rr.Issues)
				}
				reused += rr.ManifestsReused
				if want := df48Oracle(t, s); !maps.Equal(got, want) {
					t.Fatalf("round %d %s: reuse mark live set (%d) differs from the full scan (%d)", round, st.name, len(got), len(want))
				}
			}
			fresh, rr := df48Mark(t, s, false)
			if rr.ManifestsReused != 0 {
				t.Fatalf("%s: an explicit mark reused %d closures", st.name, rr.ManifestsReused)
			}
			if want := df48Oracle(t, s); !maps.Equal(fresh, want) {
				t.Fatalf("%s: fresh mark differs from the full scan", st.name)
			}
			// The memo names exactly the sound manifests this mark saw live.
			m := s.markMemo.Load()
			if m == nil {
				t.Fatalf("%s: no memo after a sound mark", st.name)
			}
			for sha := range m.m {
				if _, ok := rr.manTblHas(sha); !ok {
					t.Fatalf("%s: memo keeps a manifest the mark did not find live", st.name)
				}
			}
		}
	}
	if reused == 0 {
		t.Fatal("no closure was reused")
	}
}

// manTblHas reports whether the mark found manifest digest sha live.
func (r reachabilityResult) manTblHas(sha [32]byte) (int, bool) {
	for uuid, sum := range r.ManifestSHA {
		if sum == sha && r.ReferencedManifests[uuid] {
			return 0, true
		}
	}
	return 0, false
}

// A manifest damaged after the memo was built: an explicit pass refuses deletion at once; scheduled passes
// keep exactly the damaged manifest's chunks live (they never delete what it names), find the damage within
// one rotation, and then drop the memo so the following mark reads everything.
func TestDF48MemoDamageDetectedWithinRotation(t *testing.T) {
	old := smallObjectSegments
	smallObjectSegments = false // manifest files on disk, so the test can damage one
	defer func() { smallObjectSegments = old }()
	s, dir := df48Store(t)
	defer s.Close()
	for i := range 64 {
		_, err := s.PutObject("b", fmt.Sprintf("k%03d", i), b4Body(i, 20<<10+i), "application/octet-stream", nil)
		mustOK(t, err)
	}
	if _, rr := df48Mark(t, s, true); !rr.OK() {
		t.Fatal("first mark not sound")
	}
	// Victim: a manifest in a slice the next reuse mark does not read.
	next := byte((s.markPass + 1) % uint64(markMemoRotation))
	var victim string
	var vsha [32]byte
	var vchunks [][32]byte
	for i := range 64 {
		obj, man, err := s.HeadObject("b", fmt.Sprintf("k%03d", i))
		mustOK(t, err)
		if int(obj.manifestSHA256[0])%markMemoRotation != int(next) {
			victim, vsha = obj.manifestUUID, obj.manifestSHA256
			for _, c := range man.Chunks {
				d, _ := decodeHexSHA256(c.SHA256)
				vchunks = append(vchunks, d)
			}
			break
		}
	}
	if victim == "" {
		t.Fatal("fixture: no manifest outside the next slice")
	}
	path := filepath.Join(dir, "manifests", victim+".json")
	data, err := os.ReadFile(path)
	mustOK(t, err)
	data[len(data)/2] ^= 0x40
	mustOK(t, os.WriteFile(path, data, 0o644))

	// An explicit pass reads every manifest: reference damage, nothing deleted.
	if _, err := s.maintainOnline(t.Context(), defaultMaintOptions()); !errors.Is(err, errGCUnsafe) {
		t.Fatalf("explicit pass over a damaged manifest: %v", err)
	}
	if s.markMemo.Load() != nil {
		t.Fatal("the memo survived a mark with damage")
	}
	// Rebuild a memo (repair the bytes), then damage again and run scheduled passes.
	data[len(data)/2] ^= 0x40
	mustOK(t, os.WriteFile(path, data, 0o644))
	if _, rr := df48Mark(t, s, false); !rr.OK() {
		t.Fatal("repaired mark not sound")
	}
	data[len(data)/2] ^= 0x40
	mustOK(t, os.WriteFile(path, data, 0o644))
	found := -1
	for p := range markMemoRotation + 1 {
		live, rr := df48Mark(t, s, true)
		if !rr.OK() {
			found = p
			break
		}
		if rr.ManifestsReused == 0 {
			t.Fatalf("pass %d: no reuse before the damage was read", p)
		}
		for _, c := range vchunks {
			if _, ok := live[c]; !ok {
				t.Fatalf("pass %d: a reuse mark lost a chunk of the damaged manifest", p)
			}
		}
	}
	if found < 0 {
		t.Fatalf("damage to %x not found within %d scheduled marks", vsha[:4], markMemoRotation+1)
	}
	if s.markMemo.Load() != nil {
		t.Fatal("the memo survived the mark that found damage")
	}
	if _, rr := df48Mark(t, s, true); rr.ManifestsReused != 0 || rr.OK() {
		t.Fatalf("after damage: reused %d, ok %v", rr.ManifestsReused, rr.OK())
	}
}

// A pruned version's closure leaves the memo with the prune, not one mark later.
func TestDF48MemoForgetsPrunedVersions(t *testing.T) {
	s, _ := df48Store(t)
	defer s.Close()
	for v := range 3 {
		for i := range 8 {
			_, err := s.PutObject("b", fmt.Sprintf("k%d", i), b4Body(100*v+i, 900), "application/octet-stream", nil)
			mustOK(t, err)
		}
	}
	df48Mark(t, s, true)
	rows, err := s.historyRows("b", "", "")
	mustOK(t, err)
	var old [][32]byte
	for _, list := range rows {
		for _, e := range list {
			old = append(old, e.manifestSHA256)
		}
	}
	m := s.markMemo.Load()
	if len(old) == 0 || m == nil || !slices.ContainsFunc(old, func(sha [32]byte) bool { return m.m[sha] != nil }) {
		t.Fatal("fixture: no historical manifest in the memo")
	}
	zero := 0
	res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&res))
	m = s.markMemo.Load()
	for _, sha := range old {
		if m != nil && m.m[sha] != nil {
			t.Fatalf("pruned manifest %x still in the memo", sha[:4])
		}
	}
}

// The memo stays within its budget; beyond it manifests are read every pass (and the set stays exact).
func TestDF48MemoBudget(t *testing.T) {
	s, _ := df48Store(t)
	defer s.Close()
	for i := range 50 {
		_, err := s.PutObject("b", fmt.Sprintf("k%03d", i), b4Body(i, 700), "application/octet-stream", nil)
		mustOK(t, err)
	}
	old := markMemoBytes
	markMemoBytes = 10 * 200
	defer func() { markMemoBytes = old }()
	df48Mark(t, s, true)
	m := s.markMemo.Load()
	if m == nil || len(m.m) == 0 || m.bytes > markMemoBytes || len(m.m) >= 50 {
		t.Fatalf("budgeted memo: %v", m)
	}
	got, _ := df48Mark(t, s, true)
	if !maps.Equal(got, df48Oracle(t, s)) {
		t.Fatal("budgeted reuse mark differs from the full scan")
	}
	markMemoBytes = 0
	if _, rr := df48Mark(t, s, true); rr.ManifestsReused != 0 || s.markMemo.Load() != nil {
		t.Fatal("a disabled memo was used")
	}
}

// The dirty gate wakes for a tier policy edit and for a staging file that becomes old enough to sweep.
func TestDF48GateOutOfJournalInputs(t *testing.T) {
	s, dir := df48Store(t)
	defer s.Close()
	_, err := s.PutObject("b", "k", b4Body(1, 5000), "application/octet-stream", nil)
	mustOK(t, err)
	opt := defaultMaintOptions()
	opt.Placement = true
	settle := func() {
		t.Helper()
		for range 4 {
			rep, err := s.maintainOnline(t.Context(), opt)
			mustOK(t, err)
			if rep.foundNothing() {
				break
			}
		}
		if !s.maintIdle() {
			t.Fatalf("store did not settle: %+v", s.maintIdleAt.Load())
		}
	}
	settle()
	if _, err := tierPolicySet(dir, tierPolicyRule{Scope: "current", Bucket: "b", Tier: "cold"}); err != nil {
		t.Fatal(err)
	}
	if s.maintIdle() {
		t.Fatal("the gate ignores a tier policy edit")
	}
	mustOK(t, os.Remove(filepath.Join(dir, tierPolicyFileName)))
	settle()
	// A young staging file: left by the pass, due ten minutes after its mtime.
	tmpDir := s.tmpDirs()[0]
	young := filepath.Join(tmpDir, "cas-df48.tmp")
	mustOK(t, os.WriteFile(young, []byte("x"), 0o644))
	s.maintTouch()
	settle()
	k := s.maintIdleAt.Load()
	if k.due.IsZero() || k.due.Before(time.Now().Add(9*time.Minute)) {
		t.Fatalf("staging file due at %v", k.due)
	}
	past := time.Now().Add(-11 * time.Minute)
	mustOK(t, os.Chtimes(young, past, past))
	k2 := *k
	k2.due = time.Now().Add(-time.Second) // what the clock reads once the file is old enough
	s.maintIdleAt.Store(&k2)
	if s.maintIdle() {
		t.Fatal("the gate skips a due staging sweep")
	}
	rep, err := s.maintainOnline(t.Context(), opt)
	mustOK(t, err)
	if rep.TmpFilesDeleted != 1 {
		t.Fatalf("due staging file not swept: %+v", rep)
	}
}

// decodeBinaryManifestRows accepts exactly what decodeBinaryManifest accepts, and its rows are the chunk list.
func FuzzDF48BinaryManifestRows(f *testing.F) {
	for _, n := range []int{0, 1, 3} {
		m := manifestV1{ManifestFormatVersion: manifestFormatVersion, CDCFormatVersion: cdcFormatVersion, HashAlgorithm: "sha256",
			ManifestUUID: "u", CreatedAt: time.Unix(1700000000, 0).UTC(), ObjectSHA256: fmt.Sprintf("%064x", n)}
		for i := range n {
			sum := sha256.Sum256([]byte{byte(i)})
			m.Chunks = append(m.Chunks, chunkRef{SHA256: fmt.Sprintf("%x", sum), Length: int64(100 + i)})
			m.TotalLength += int64(100 + i)
		}
		if n == 0 {
			m.Chunks = nil
		}
		data, err := encodeBinaryManifest(m)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		want, werr := decodeBinaryManifest(data)
		got, rows, gerr := decodeBinaryManifestRows(data, false)
		if (werr == nil) != (gerr == nil) {
			t.Fatalf("accept differs: %v vs %v", werr, gerr)
		}
		if werr != nil {
			return
		}
		if got.Chunks != nil || got.TotalLength != want.TotalLength || got.ObjectSHA256 != want.ObjectSHA256 || len(rows) != manifestBinChunk*len(want.Chunks) {
			t.Fatal("lean decode disagrees")
		}
		for i, c := range want.Chunks {
			row := rows[i*manifestBinChunk:]
			if fmt.Sprintf("%x", row[:32]) != c.SHA256 || int64(row[32])|int64(row[33])<<8|int64(row[34])<<16|int64(row[35])<<24 != c.Length {
				t.Fatalf("row %d disagrees", i)
			}
		}
		full, _, _ := decodeBinaryManifestRows(data, true)
		if !slices.Equal(full.Chunks, want.Chunks) || (full.Chunks == nil) != (want.Chunks == nil) {
			t.Fatal("refs decode disagrees")
		}
		_ = bytes.Equal
	})
}
