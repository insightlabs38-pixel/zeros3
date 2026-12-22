package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// df61SegRecords walks a segment's records by header alone and returns their
// header sizes: every record of a format 2 segment must carry 16 bytes.
func df61SegRecords(t *testing.T, path string) (v2 bool, entries []packEntry) {
	t.Helper()
	sc, err := scanSegmentFile(path)
	mustOK(t, err)
	if sc.badHdr || sc.valid != sc.size {
		t.Fatalf("%s: bad=%v valid=%d size=%d", filepath.Base(path), sc.badHdr, sc.valid, sc.size)
	}
	next := uint64(packHeaderSize)
	for _, e := range sc.entries {
		if e.v2 != sc.v2 || e.off != next+uint64(e.recHdr()) {
			t.Fatalf("%s: record at %d does not follow at %d", filepath.Base(path), e.off, next)
		}
		next = e.off + uint64(e.stored)
	}
	return sc.v2, sc.entries
}

func df61DropFeature(t *testing.T, dir, feature string) {
	t.Helper()
	p := filepath.Join(dir, "FORMAT.json")
	b, err := os.ReadFile(p)
	mustOK(t, err)
	var m map[string]any
	mustOK(t, json.Unmarshal(b, &m))
	fs, _ := m["features"].([]any)
	m["features"] = slices.DeleteFunc(fs, func(x any) bool { return x == feature })
	b, err = json.MarshalIndent(m, "", "  ")
	mustOK(t, err)
	mustOK(t, os.WriteFile(p, b, 0o644))
}

// TestDF61SegmentFormat2: a new store writes format 2 segments (16-byte record
// headers, digest proved by re-hashing against the 8-byte anchor) that seal into
// format 2 packs; recovery re-adopts one and cuts a torn tail or a record whose
// anchor disagrees, keeping every acknowledged object exact.
func TestDF61SegmentFormat2(t *testing.T) {
	useProductionLayout(t)
	s, dir := p1cOpen(t)
	if !slices.Contains(s.formatSnapshot().Features, segHeaderV2Feature) {
		t.Fatal("a new store must record seghdr2 at creation")
	}
	acked := p1cPutN(t, s, "a", 20, 3000)
	mustOK(t, s.Close())
	segs := segFiles(t, dir)
	if len(segs) != 1 {
		t.Fatalf("segments = %v", segs)
	}
	v2, entries := df61SegRecords(t, segs[0])
	if !v2 || len(entries) < 40 {
		t.Fatalf("segment v2=%v records=%d", v2, len(entries))
	}
	whole, err := os.ReadFile(segs[0])
	mustOK(t, err)

	// A record whose anchor disagrees with its payload ends the valid prefix,
	// exactly like a torn record: the cut keeps every record before it.
	last := entries[len(entries)-1]
	bad := slices.Clone(whole)
	bad[last.off-packRecordHeaderSizeV2] ^= 1
	mustOK(t, os.WriteFile(segs[0], bad, 0o644))
	sc, err := scanSegmentFile(segs[0])
	mustOK(t, err)
	if len(sc.entries) != len(entries)-1 || sc.valid != int64(last.off)-packRecordHeaderSizeV2 {
		t.Fatalf("anchor damage: kept %d of %d records, valid=%d", len(sc.entries), len(entries), sc.valid)
	}
	// A torn unacknowledged write after the durable prefix: recovery cuts it
	// back (quarantined) and every acknowledged object stays exact.
	torn := packEntry{sha: [32]byte{1}, stored: 900, logical: 900, codec: packCodecRaw, v2: true}
	var th [packRecordHeaderSize]byte
	putPackRecordHeader(th[:], torn)
	mustOK(t, os.WriteFile(segs[0], append(slices.Clone(whole), append(th[:packRecordHeaderSizeV2], make([]byte, 300)...)...), 0o644))
	s = p1cReopen(t, dir)
	p1cCheck(t, s, acked)
	if st, err := os.Stat(segs[0]); err != nil || st.Size() != int64(len(whole)) {
		t.Fatalf("recovery did not cut the torn tail back to %d bytes: %v", len(whole), err)
	}
	more := p1cPutN(t, s, "b", 10, 2000)
	s.sealSegments()
	for _, p := range packFiles(t, dir) {
		got, err := df52ScanRecords(p)
		mustOK(t, err)
		_, idx, err := verifyPackFile(p)
		mustOK(t, err)
		if !slices.Equal(got, idx) {
			t.Fatalf("%s: index-free scan differs from the index", filepath.Base(p))
		}
	}
	p1cCheck(t, s, acked)
	p1cCheck(t, s, more)
	p1cVerify(t, s)
	mustOK(t, s.Close())
}

// TestDF61MixedSegmentsAndUpgrade: a DF52-DF60 store (packhdr2 without seghdr2)
// keeps writing format 1 segments; `repack -pack-format 2` records seghdr2, after
// which new segments are format 2. Open, sealed and repacked records of both
// formats read exactly, the DF58 build refuses the upgraded store by name
// without changing it, and a pre-feature build leaves its format 2 segment alone.
func TestDF61MixedSegmentsAndUpgrade(t *testing.T) {
	useProductionLayout(t)
	t.Setenv("ZEROS3_MANIFEST_BINARY", "zmf2") // DF71: a DF52-DF60 store writes ZMF2 manifests
	t.Setenv("ZEROS3_JOURNAL_COMPACT", "put")  // DF73: and ZJP1 journal frames (no journalcompact2 fence)
	t.Setenv("ZEROS3_PUBLICATION", "split")    // DF75: and the split writer (no txnpub fence)
	t.Setenv("ZEROS3_PACK_FORMAT", "2")        // DF130: and body-named packs (no packroot1 fence)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.Close())
	df61DropFeature(t, dir, segHeaderV2Feature)
	s = p1cReopen(t, dir)
	mustOK(t, s.CreateBucket("b"))
	old := p1cPutN(t, s, "o", 12, 2500)
	mustOK(t, s.Close())
	segs := segFiles(t, dir)
	if v2, _ := df61SegRecords(t, segs[len(segs)-1]); v2 {
		t.Fatal("a store without seghdr2 wrote a format 2 segment")
	}
	if !t.Run("old-build-reads-legacy", func(t *testing.T) {
		if testing.Short() {
			t.Skip("builds the DF58 binary")
		}
		bin := buildBinaryAt(t, "da792220ec1425b42bd2203f9610422e2a2f6865") // DF58 close
		if out, errOut, code := runZeros3CLI(t, bin, "verify", "-store", dir, "-deep"); code != 0 {
			t.Fatalf("DF58 binary cannot verify a store without seghdr2: %s %s", out, errOut)
		}
	}) {
		return
	}
	df52Maintain(t, dir, repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 0, PackFormat: 2})
	f, _ := readFormatVersion(t, dir)
	if !slices.Contains(f.Features, segHeaderV2Feature) {
		t.Fatalf("migration did not record seghdr2: %v", f.Features)
	}
	s = p1cReopen(t, dir)
	fresh := p1cPutN(t, s, "n", 12, 2500)
	mustOK(t, s.Close())
	segs = segFiles(t, dir)
	if v2, _ := df61SegRecords(t, segs[len(segs)-1]); !v2 {
		t.Fatal("an upgraded store wrote a format 1 segment")
	}
	s = p1cReopen(t, dir)
	p1cCheck(t, s, old)
	p1cCheck(t, s, fresh)
	p1cVerify(t, s)
	mustOK(t, s.Close())
	if testing.Short() {
		return
	}
	bin := buildBinaryAt(t, "da792220ec1425b42bd2203f9610422e2a2f6865")
	before := treeDigest(t, dir)
	for _, args := range [][]string{{"stats", "-store", dir}, {"verify", "-store", dir, "-deep"}, {"gc", "-store", dir, "-apply"}} {
		out, errOut, code := runZeros3CLI(t, bin, args...)
		if code == 0 || !strings.Contains(out+errOut, segHeaderV2Feature) {
			t.Fatalf("DF58 binary %v: code=%d out=%q err=%q", args, code, out, errOut)
		}
	}
	if treeDigest(t, dir) != before {
		t.Fatal("the DF58 binary changed a store it refused")
	}
	// A build that predates FORMAT features cannot refuse by name. It must not
	// list the ".sg2" segment, which it would delete as a bad header.
	if _, _, code := runZeros3CLI(t, buildOldBinary(t), "stats", "-store", dir); code == 0 {
		t.Fatal("the pre-feature build served a store whose objects it cannot read")
	}
	s = p1cReopen(t, dir)
	p1cCheck(t, s, old)
	p1cCheck(t, s, fresh)
	mustOK(t, s.Close())
}

// FuzzDF61SegmentScan: the segment scanner never panics and accepts exactly a
// prefix of well-formed records: arbitrary bytes after a valid format 1 or
// format 2 prefix never shorten it, and every accepted record's header is the
// writer's header for its re-hashed payload.
func FuzzDF61SegmentScan(f *testing.F) {
	f.Add(true, []byte("abc"), []byte{})
	f.Add(false, []byte("abc"), []byte{1, 2, 3})
	f.Add(true, []byte{}, append(make([]byte, 16), 'x'))
	f.Fuzz(func(t *testing.T, v2 bool, payload, tail []byte) {
		var b []byte
		b = append(b, canonicalPackHeader[:]...)
		if v2 {
			b = append(b[:0], canonicalPackHeaderV2[:]...)
		}
		if len(payload) > 0 {
			e := packEntry{sha: sha256.Sum256(payload), stored: uint32(len(payload)), logical: uint32(len(payload)), v2: v2}
			var h [packRecordHeaderSize]byte
			putPackRecordHeader(h[:], e)
			b = append(append(b, h[:e.recHdr()]...), payload...)
		}
		valid := int64(len(b))
		b = append(b, tail...)
		p := segPath(t.TempDir(), 1, v2)
		mustOK(t, os.MkdirAll(filepath.Dir(p), 0o755))
		mustOK(t, os.WriteFile(p, b, 0o644))
		sc, err := scanSegmentFile(p)
		mustOK(t, err)
		if sc.badHdr || sc.v2 != v2 || sc.valid < valid || sc.valid > int64(len(b)) {
			t.Fatalf("bad=%v v2=%v valid=%d want >= %d of %d", sc.badHdr, sc.v2, sc.valid, valid, len(b))
		}
		for _, e := range sc.entries {
			got := b[e.off : e.off+uint64(e.stored)]
			var want [packRecordHeaderSize]byte
			putPackRecordHeader(want[:], e)
			if sha256.Sum256(got) != e.sha || !bytes.Equal(b[e.off-uint64(e.recHdr()):e.off], want[:e.recHdr()]) {
				t.Fatalf("accepted a record whose header or digest disagrees at %d", e.off)
			}
		}
	})
}
