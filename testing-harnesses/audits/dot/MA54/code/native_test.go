package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"
)

func ma54Source(t testing.TB) []byte {
	t.Helper()
	data, e := os.ReadFile(filepath.Join(os.Getenv("MA54_FIXTURES"), "lua.tar"))
	if e != nil {
		t.Fatal(e)
	}
	return data
}

func ma54Full(s *Store) (authSimilarityStageReport, int, error) {
	r, snaps, e := s.authSimilarityFence()
	if e != nil {
		return r, 0, e
	}
	r.Generation = 54
	roots, e := s.authSimilarityRoots(snaps)
	if e != nil {
		return r, 0, e
	}
	out, e := s.writeAuthSimilarityStage(r, roots, nil, nil, false)
	return out, roots.len(), e
}

func TestMA54Prepare(t *testing.T) {
	root := os.Getenv("MA54_SAVE")
	if root == "" {
		t.Skip("dedicated preparation command")
	}
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	all := ma54Source(t)
	shapes := []string{"thin", "dense", "burst"}
	if only := os.Getenv("MA54_ONLY"); only != "" {
		shapes = []string{only}
	}
	for _, shape := range shapes {
		n := 0
		if shape == "dense" {
			n = 384
		}
		dir := filepath.Join(root, shape)
		if e := os.MkdirAll(dir, 0o700); e != nil {
			t.Fatal(e)
		}
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		mustOK(t, s.CreateBucket("similar"))
		mustPutObject(t, s, "similar", "versioned", all[299000:315000], "", nil)
		for i := 0; i < 16; i++ {
			off := i * 32021
			mustPutObject(t, s, "similar", fmt.Sprintf("path/%02d", i), all[off:off+24000], "", nil)
		}
		mustPutObject(t, s, "similar", "versioned", all[530331:560000], "", nil)
		entries, e := s.captureSnapshotEntries("similar", "")
		if e != nil {
			t.Fatal(e)
		}
		for i := 0; i < n; i++ {
			d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "similar", Entries: entries}
			mustOK(t, s.publishSnapshot(d))
		}
		report, rows, e := ma54Full(s)
		if e != nil {
			t.Fatal(e)
		}
		mustOK(t, s.publishAuthSimilarityStage(filepath.Base(report.Directory)))
		// A legitimate JSON PUT, a binary PUT and a prune; the captured snapshot
		// fence retains its old content identities and lets refresh reconcile.
		mustPutObject(t, s, "similar", "json-alias", all[:24000], "", nil)
		mustOK(t, s.ensureFeature(journalBinFeature))
		s.writeBinaryJournal = true
		mustPutObject(t, s, "similar", "new-binary", all[432605:461000], "", nil)
		if shape == "burst" {
			for j := 0; j < 64; j++ {
				off := 650000 + j*2004
				mustPutObject(t, s, "similar", fmt.Sprintf("burst/%02d", j), all[off:off+16384], "", nil)
			}
		} else {
			keep := 0
			prune, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "similar", KeepLast: &keep})
			if e != nil {
				t.Fatal(e)
			}
			mustOK(t, s.ApplyHistoryPrune(&prune))
		}
		s.Close()
		t.Logf("MA54PREP shape=%s snapshots=%d initialRoots=%d priorObjects=%d", shape, n, rows, report.Objects)
	}
}

func ma54Native(t testing.TB, shape string) *Store {
	t.Helper()
	root := os.Getenv("MA54_STORE")
	if root == "" {
		t.Fatal("MA54_STORE required for native trials")
	}
	s, e := OpenStore(filepath.Join(root, shape))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func ma54CatalogReceipt(t *testing.T, which string, r authSimilarityStageReport) {
	t.Helper()
	path := r.Directory
	cat, e := os.ReadFile(filepath.Join(path, "catalog.zsc"))
	if e != nil {
		t.Fatal(e)
	}
	for i, d := range r.Runs {
		raw, e := os.ReadFile(filepath.Join(path, d.Name))
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != d.SHA256 {
			t.Fatal("wrong run hash")
		}
		r.Runs[i].Name = ""
	}
	r.Directory = ""
	raw, e := json.Marshal(r)
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("MA54CAT mode=%s objects=%d live=%d tombs=%d runs=%d catalog=%x report=%x", which, r.Objects, r.LiveObjects, r.Tombstones, len(r.Runs), sha256.Sum256(cat), sha256.Sum256(raw))
}

func TestMA54Catalog(t *testing.T) {
	for _, shape := range []string{"thin", "dense", "burst"} {
		t.Run(shape, func(t *testing.T) {
			s := ma54Native(t, shape)
			prior, e := s.readAuthSimilarityCurrent()
			if e == nil {
				t.Fatal("stale prior appeared current after appended suffix")
			}
			name, e := s.authSimilarityCurrentName()
			if e != nil {
				t.Fatal(e)
			}
			prior, e = s.readAuthSimilarityGeneration(name)
			if e != nil {
				t.Fatal(e)
			}
			full, rows, e := ma54Full(s)
			if e != nil {
				t.Fatal(e)
			}
			ma54CatalogReceipt(t, shape+"/full", full)
			t.Logf("MA54ROWS shape=%s acceptedSourceRefs=%d", shape, rows)
			mustOK(t, os.RemoveAll(full.Directory))
			r, e := s.refreshAuthSimilarityStage()
			if e != nil {
				t.Fatal(e)
			}
			tombs := uint32(1)
			if shape == "burst" {
				tombs = 0
				if r.Objects-prior.Objects < 64 {
					t.Fatal("did not enter large unique catch-up")
				}
			}
			if r.Generation != prior.Generation || r.JournalEnd <= prior.JournalEnd || r.Tombstones != tombs {
				t.Fatalf("must enter native incremental reconciliation, got %+v", r)
			}
			ma54CatalogReceipt(t, shape+"/refresh", r)
			mustOK(t, os.RemoveAll(r.Directory))
		})
	}
}

func ma54Posts(run, n int) []authSimilarityEntry {
	d := make([]authSimilarityEntry, n)
	for i := range d {
		f := uint64(i+run*170001) * 0x9e3779b97f4a7c15
		if i%9 == 0 {
			f = 0xd05e351434679ab0
		}
		d[i] = authSimilarityEntry{feature: f, id: uint32(1 + i + run*500000)}
	}
	return d
}
func ma54Tail(b testing.TB, dir string, n int) (authSimilarityStageReport, []authSimilarityEntry) {
	b.Helper()
	r := authSimilarityStageReport{Generation: 987}
	var want []authSimilarityEntry
	for i := 0; i < 8; i++ {
		src := ma54Posts(i, n)
		want = append(want, src...)
		desc, e := writeAuthSimilarityStageRun(dir, r.Generation, src)
		if e != nil {
			b.Fatal(e)
		}
		r.Runs = append(r.Runs, desc)
	}
	return r, want
}
func TestMA54Compaction(t *testing.T) {
	for _, n := range []int{16, 384, 8192, 32000} {
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			dir := t.TempDir()
			r, want := ma54Tail(t, dir, n)
			slices.SortFunc(want, func(a, b authSimilarityEntry) int {
				if a.feature < b.feature {
					return -1
				}
				if a.feature > b.feature {
					return 1
				}
				if a.id < b.id {
					return -1
				}
				if a.id > b.id {
					return 1
				}
				return 0
			})
			mustOK(t, compactAuthSimilarityTail(dir, &r, authSimilarityPostingBatch))
			if len(r.Runs) != 1 || int(r.Runs[0].Postings) != len(want) {
				t.Fatalf("compaction report %+v", r)
			}
			out, e := appendAuthSimilarityRunEntries(filepath.Join(dir, r.Runs[0].Name), r.Generation, r.Runs[0], nil)
			if e != nil || !slices.Equal(out, want) {
				t.Fatalf("compaction typed order differs n=%d got=%d want=%d err=%v", n, len(out), len(want), e)
			}
			t.Logf("MA54TAIL row=%d count=%d digest=%s", n, len(want), r.Runs[0].SHA256)
		})
	}
}
func TestMA54CompactionDescriptor(t *testing.T) {
	dir := t.TempDir()
	r, _ := ma54Tail(t, dir, 127)
	d := r.Runs[0]
	for _, kind := range []string{"count", "generation", "digest"} {
		g := r.Generation
		bad := d
		switch kind {
		case "count":
			bad.Postings++
		case "generation":
			g++
		case "digest":
			bad.SHA256 = "0"
		}
		out, e := appendAuthSimilarityRunEntries(filepath.Join(dir, bad.Name), g, bad, nil)
		if out != nil || e == nil || e.Error() != "similarity compaction input differs from its descriptor" {
			t.Fatalf("%s accepted or changed error: %v %v", kind, out, e)
		}
	}
	// A duplicate across different individually verified runs must not be published.
	dir2 := t.TempDir()
	rec := authSimilarityStageReport{Generation: 987}
	for range 8 {
		d, e := writeAuthSimilarityStageRun(dir2, rec.Generation, ma54Posts(1, 16))
		if e != nil {
			t.Fatal(e)
		}
		rec.Runs = append(rec.Runs, d)
	}
	if e := compactAuthSimilarityTail(dir2, &rec, authSimilarityPostingBatch); e == nil || len(rec.Runs) != 8 {
		t.Fatalf("duplicate published: %+v %v", rec, e)
	}
	t.Log("MA54REFUSE mismatched descriptors and duplicate full merge refused")
}

func TestMA54JournalSuffix(t *testing.T) {
	s := ma54Native(t, "dense")
	name, e := s.authSimilarityCurrentName()
	if e != nil {
		t.Fatal(e)
	}
	prior, e := s.readAuthSimilarityGeneration(name)
	if e != nil {
		t.Fatal(e)
	}
	now, _, e := s.authSimilarityFence()
	if e != nil {
		t.Fatal(e)
	}
	q, pruned, ok := similarityJournalAdditions(s.journal.f, prior, now)
	if !pruned || !ok || q.len() != 2 {
		t.Fatalf("expected native mixed suffix: %t %t %d", pruned, ok, q.len())
	}
	h := sha256.New()
	for i, k := range []string{"json-alias", "new-binary"} {
		o, e := s.lookupObject("similar", k)
		if e != nil || q.uuid(i) != o.manifestUUID || q.refs[i].sha != o.manifestSHA256 {
			t.Fatalf("root differed for %s %v", k, e)
		}
		h.Write([]byte(q.uuid(i)))
		h.Write(q.refs[i].sha[:])
	}
	t.Logf("MA54JOURNAL bytes=%d roots=%d pruned=%t receipt=%x", now.JournalEnd-prior.JournalEnd, q.len(), pruned, h.Sum(nil))
}

func BenchmarkMA54Catalog(b *testing.B) {
	for _, shape := range []string{"thin", "dense", "burst"} {
		for _, mode := range []string{"full", "refresh"} {
			b.Run(shape+"/"+mode, func(b *testing.B) {
				s := ma54Native(b, shape)
				b.ReportAllocs()
				for b.Loop() {
					var r authSimilarityStageReport
					var e error
					if mode == "full" {
						r, _, e = ma54Full(s)
					} else {
						r, e = s.refreshAuthSimilarityStage()
					}
					if e != nil || r.Directory == "" {
						b.Fatalf("native catalog: %v", e)
					}
					b.StopTimer()
					mustOKTB(b, os.RemoveAll(r.Directory))
					b.StartTimer()
				}
			})
		}
	}
}
func BenchmarkMA54Compaction(b *testing.B) {
	for _, n := range []int{384, 8192, 32000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			src, work := b.TempDir(), b.TempDir()
			orig, _ := ma54Tail(b, src, n)
			b.ReportAllocs()
			for b.Loop() {
				b.StopTimer()
				dir, e := os.MkdirTemp(work, "stage")
				if e != nil {
					b.Fatal(e)
				}
				rec := orig
				rec.Runs = slices.Clone(orig.Runs)
				for _, d := range rec.Runs {
					mustOKTB(b, os.Link(filepath.Join(src, d.Name), filepath.Join(dir, d.Name)))
				}
				b.StartTimer()
				if e := compactAuthSimilarityTail(dir, &rec, authSimilarityPostingBatch); e != nil || len(rec.Runs) != 1 {
					b.Fatalf("compaction %+v %v", rec, e)
				}
				b.StopTimer()
				mustOKTB(b, os.RemoveAll(dir))
				b.StartTimer()
			}
		})
	}
}

func BenchmarkMA54Journal(b *testing.B) {
	j, apply, e := openJournalOpts(filepath.Join(b.TempDir(), "suffix.log"), journalOpenOpts{apply: func(journalRecord) error { return nil }})
	if e != nil || apply != nil {
		b.Fatal(e, apply)
	}
	b.Cleanup(func() { j.close() })
	// Replay freshly framed valid binary suffixes. Keep authentic native mixed
	// fixture comparison in TestMA54JournalSuffix and separate from this scale lane.
	const n = 16384
	frames := make([]journalFrameIn, 0, 4096)
	var head [10]byte
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("01956bc2-4e00-7b09-ae23-%012x", i+1)
		p := journalPutPayloadV2{Bucket: "similar", Key: fmt.Sprintf("key/%07d", i), ManifestUUID: id, VersionID: id, ETag: "d41d8cd98f00b204e9800998ecf8427e", Size: 1}
		binary.LittleEndian.PutUint64(head[:8], uint64(i))
		payload := encodeJournalBinPut(p, sha256.Sum256(head[:]))
		if len(payload) == 0 {
			b.Fatal("invalid ordinary binary fixture")
		}
		frames = append(frames, journalFrameIn{recType: recordTypePutObjectRootV2, payload: payload})
		if len(frames) == cap(frames) {
			if _, err := j.appendFrames(frames); err != nil {
				b.Fatal(err)
			}
			frames = frames[:0]
		}
	}
	f := j.f
	prior := authSimilarityStageReport{}
	now := authSimilarityStageReport{JournalEnd: j.writeOffset, JournalSeq: j.nextSeq - 1}
	b.ReportAllocs()
	for b.Loop() {
		q, p, ok := similarityJournalAdditions(f, prior, now)
		if !ok || p || q.len() != n {
			b.Fatalf("scale replay %v %v %d", ok, p, q.len())
		}
	}
}

func TestMA54RootPairs(t *testing.T) {
	s := ma54Native(t, "thin")
	o, e := s.lookupObject("similar", "versioned")
	if e != nil {
		t.Fatal(e)
	}
	first := fmt.Sprintf("%x", o.manifestSHA256)
	second := sha256.Sum256([]byte("different expected immutable identity"))
	base := snapshotEntryV1{ManifestUUID: o.manifestUUID, ManifestSHA256: first}
	other := base
	other.ManifestSHA256 = fmt.Sprintf("%x", second)
	r, e := s.authSimilarityRoots([]snapshotDescriptorV1{{Entries: []snapshotEntryV1{base, base, other, base}}})
	if e != nil {
		t.Fatal(e)
	}
	var hashes [][32]byte
	for i, ref := range r.refs {
		if r.uuid(i) == o.manifestUUID && (len(hashes) == 0 || hashes[len(hashes)-1] != ref.sha) {
			hashes = append(hashes, ref.sha)
		}
	}
	want := [][32]byte{o.manifestSHA256, second, o.manifestSHA256}
	if !slices.Equal(want, hashes) {
		t.Fatalf("different expected bytes collapsed or reordered: %x", hashes)
	}
	t.Log("MA54PAIRS distinct expected digest remains in stable order")
}
