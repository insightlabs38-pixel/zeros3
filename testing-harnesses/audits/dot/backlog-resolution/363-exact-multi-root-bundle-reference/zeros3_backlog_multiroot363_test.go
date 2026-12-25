package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

type m363Native struct {
	kind, id, path string
	gen            uint64
	body           []byte
	file           string
}
type m363Rec struct {
	sha, wire [32]byte
	raw       []byte
}
type m363Root struct {
	prefix, suffix []byte
	ids            [][32]byte
	original       [32]byte
}

func m363Blob(out, b []byte) []byte {
	out = binary.AppendUvarint(out, uint64(len(b)))
	return append(out, b...)
}

// Test-only exact bundle wrapper: one list of exact encoded native records,
// separately authenticated ordered membership and original native metadata.
// It is not a new native bundle format or an alternative authoritative root.
func m363Encode(t *testing.T, names []string) ([]byte, int64, int64, int) {
	t.Helper()
	v, e := openBundles(names, true)
	if e != nil {
		t.Fatal(e)
	}
	defer closeBundles(v)
	var all, unique int64
	records := map[[32]byte]m363Rec{}
	var roots []m363Root
	var copies int
	for _, f := range v.bundles.files {
		raw, e := os.ReadFile(f.name)
		if e != nil {
			t.Fatal(e)
		}
		all += int64(len(raw))
		if len(f.recs) == 0 {
			t.Fatal("actual record fixture")
		}
		start := f.recs[0].off - bundleChunkHdr
		end := start
		r := m363Root{prefix: bytes.Clone(raw[:start]), original: sha256.Sum256(raw)}
		for i, rec := range f.recs {
			p := rec.off - bundleChunkHdr
			if p != end {
				t.Fatal("native exact record framing")
			}
			end = rec.off + int64(rec.stored)
			if end > int64(len(raw)) {
				t.Fatal("native record length")
			}
			b := raw[p:end]
			decoded, e := decodePackPayload(rec.codec, b[bundleChunkHdr:], rec.logical, f.sums[i], nil)
			if e != nil || sha256.Sum256(decoded) != f.sums[i] || len(decoded) != int(rec.logical) {
				t.Fatal("actual native per-record full proof", e)
			}
			h := sha256.Sum256(b)
			r.ids = append(r.ids, h)
			copies++
			if prev, ok := records[h]; ok {
				if !bytes.Equal(prev.raw, b) {
					t.Fatal("record identity")
				}
			} else {
				records[h] = m363Rec{f.sums[i], h, bytes.Clone(b)}
				unique += int64(len(b))
			}
		}
		r.suffix = bytes.Clone(raw[end:])
		roots = append(roots, r)
	}
	order := make([]m363Rec, 0, len(records))
	for _, r := range records {
		order = append(order, r)
	}
	sort.Slice(order, func(i, j int) bool {
		a, b := order[i], order[j]
		if c := bytes.Compare(a.sha[:], b.sha[:]); c != 0 {
			return c < 0
		}
		return bytes.Compare(a.wire[:], b.wire[:]) < 0
	})
	idx := map[[32]byte]int{}
	out := append([]byte(nil), []byte("ZMULTI363")...)
	out = binary.AppendUvarint(out, uint64(len(order)))
	for i, r := range order {
		idx[r.wire] = i
		out = m363Blob(out, r.raw)
	}
	out = binary.AppendUvarint(out, uint64(len(roots)))
	for _, r := range roots {
		out = m363Blob(out, r.prefix)
		out = m363Blob(out, r.suffix)
		out = append(out, r.original[:]...)
		bits := make([]byte, (len(order)+7)/8)
		var seq []byte
		prev := -1
		for _, id := range r.ids {
			n := idx[id]
			if n <= prev {
				t.Fatal("native sorted order")
			}
			bits[n/8] |= 1 << uint(n%8)
			seq = binary.AppendUvarint(seq, uint64(n-prev))
			prev = n
		}
		if len(bits) <= len(seq) {
			out = append(out, 0)
			out = m363Blob(out, bits)
		} else {
			out = append(out, 1)
			out = m363Blob(out, seq)
		}
	}
	h := sha256.Sum256(out)
	out = append(out, h[:]...)
	t.Logf("native_full_bundle_bytes=%d all_native_records=%d unique_wire_records=%d unique_wire_record_bytes=%d exact_wrapper_bytes=%d", all, copies, len(records), unique, len(out))
	return out, all, unique, copies
}
func m363Decode(t *testing.T, archive []byte, dir string) []string {
	t.Helper()
	if len(archive) < 41 || string(archive[:9]) != "ZMULTI363" {
		t.Fatal("wrapper magic")
	}
	body := archive[:len(archive)-32]
	if sha256.Sum256(body) != [32]byte(archive[len(archive)-32:]) {
		t.Fatal("whole wrapper SHA")
	}
	p := body[9:]
	takeN := func() uint64 {
		n, k := binary.Uvarint(p)
		if k <= 0 {
			t.Fatal("wrapper varint")
		}
		p = p[k:]
		return n
	}
	blob := func() []byte {
		n := takeN()
		if n > uint64(len(p)) {
			t.Fatal("wrapper length")
		}
		b := p[:n]
		p = p[n:]
		return b
	}
	n := takeN()
	if n == 0 || n > uint64(len(p)) {
		t.Fatal("record count")
	}
	records := make([][]byte, n)
	for i := range records {
		records[i] = blob()
		if len(records[i]) < bundleChunkHdr {
			t.Fatal("record framing")
		}
	}
	count := takeN()
	if count == 0 || count > uint64(len(p)) {
		t.Fatal("roots count")
	}
	var out []string
	for i := uint64(0); i < count; i++ {
		pre, post := blob(), blob()
		if len(p) < 33 {
			t.Fatal("root metadata")
		}
		want := [32]byte(p[:32])
		mode := p[32]
		p = p[33:]
		ref := blob()
		var ids []int
		if mode == 0 {
			if len(ref) != (len(records)+7)/8 {
				t.Fatal("bitmask geometry")
			}
			for j := 0; j < len(ref)*8; j++ {
				if ref[j/8]&(1<<uint(j%8)) != 0 {
					if j >= len(records) {
						t.Fatal("trailing bit")
					}
					ids = append(ids, j)
				}
			}
		} else if mode == 1 {
			prev := -1
			for len(ref) > 0 {
				d, k := binary.Uvarint(ref)
				if k <= 0 || d == 0 || d > uint64(len(records)) {
					t.Fatal("ordinal delta")
				}
				prev += int(d)
				if prev >= len(records) {
					t.Fatal("ordinal bound")
				}
				ids = append(ids, prev)
				ref = ref[k:]
			}
		} else {
			t.Fatal("root selection mode")
		}
		path := filepath.Join(dir, fmt.Sprintf("root-%02d.bundle", i))
		f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			t.Fatal(e)
		}
		sh := sha256.New()
		w := io.MultiWriter(f, sh)
		if _, e = w.Write(pre); e != nil {
			t.Fatal(e)
		}
		for _, j := range ids {
			if _, e = w.Write(records[j]); e != nil {
				t.Fatal(e)
			}
		}
		if _, e = w.Write(post); e != nil {
			t.Fatal(e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(sh.Sum(nil), want[:]) {
			t.Fatal("exact reconstructed original native bundle")
		}
		out = append(out, path)
	}
	if len(p) != 0 {
		t.Fatal("wrapper trailing")
	}
	return out
}
func m363Verify(t *testing.T, s *Store, w m363Native) {
	t.Helper()
	var r io.ReaderAt
	var close func() error
	switch w.kind {
	case "volume":
		x, e := s.VolumeOpenReader(w.id, w.gen)
		if e != nil {
			t.Fatal(e)
		}
		r = x
		close = x.Close
	case "tree":
		x, e := s.FileTreeOpenReader(w.id, w.gen)
		if e != nil {
			t.Fatal(e)
		}
		f, e := x.Open(w.path)
		if e != nil {
			t.Fatal(e)
		}
		r = f
		close = x.Close
	case "snapshot":
		x, e := s.SnapshotOpenFile(w.id, w.path)
		if e != nil {
			t.Fatal(e)
		}
		r = x
		close = func() error { return nil }
	default:
		t.Fatal("unknown root")
	}
	defer close()
	h := sha256.New()
	n, e := io.Copy(h, io.NewSectionReader(r, 0, int64(len(w.body))))
	want := sha256.Sum256(w.body)
	if e != nil || n != int64(len(w.body)) || !bytes.Equal(h.Sum(nil), want[:]) {
		t.Fatal("exact native in-place body", w.kind, e, n)
	}
}
func TestBacklogMultiRoot363(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	ebody, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	base := bytes.Clone(ebody[1<<20 : 9<<20])
	cbody, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	other := bytes.Clone(cbody[:8<<20])
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	if _, e = seal199Put(s, "b", "disk.img", base, "application/octet-stream", nil); e != nil {
		t.Fatal(e)
	}
	var roots []m363Native
	snap := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b"}
	snap.Entries, e = s.captureSnapshotEntries("b", "")
	if e != nil {
		t.Fatal(e)
	}
	if e = s.publishSnapshot(snap); e != nil {
		t.Fatal(e)
	}
	roots = append(roots, m363Native{kind: "snapshot", id: snap.SnapshotID, path: "disk.img", body: base})
	g := VolumeGeometry{Block: 4096, Fanout: 64}
	vol, e := s.VolumeImportObject("b", "disk.img", g)
	if e != nil {
		t.Fatal(e)
	}
	roots = append(roots, m363Native{kind: "volume", id: vol.Volume, gen: vol.Gen, body: base})
	for i := 0; i < 2; i++ {
		r, e := s.VolumeFork(vol.Volume, vol.Gen)
		if e != nil {
			t.Fatal(e)
		}
		w, e := s.VolumeOpenWriter(r.Volume, r.Gen)
		if e != nil {
			t.Fatal(e)
		}
		b := bytes.Clone(base)
		off := (i + 1) * 128 << 10
		copy(b[off:off+4096], other[off:off+4096])
		if _, e = w.WriteAt(b[off:off+4096], int64(off)); e != nil {
			t.Fatal(e)
		}
		r, e = w.Commit()
		w.Close()
		if e != nil {
			t.Fatal(e)
		}
		roots = append(roots, m363Native{kind: "volume", id: r.Volume, gen: r.Gen, body: b})
	}
	tree, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.FileTreeOpen(tree.Tree, tree.Gen)
	if e != nil {
		t.Fatal(e)
	}
	file, e := w.OpenFile("disk.img", os.O_CREATE|os.O_RDWR, 0644)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = file.WriteAt(base, 0); e != nil {
		t.Fatal(e)
	}
	file.Close()
	tree, e = w.Commit()
	w.Close()
	if e != nil {
		t.Fatal(e)
	}
	roots = append(roots, m363Native{kind: "tree", id: tree.Tree, gen: tree.Gen, path: "disk.img", body: base})
	fork, e := s.FileTreeFork(tree.Tree, tree.Gen)
	if e != nil {
		t.Fatal(e)
	}
	w, e = s.FileTreeOpen(fork.Tree, fork.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Rename("disk.img", "renamed.img"); e != nil {
		t.Fatal(e)
	}
	fork, e = w.Commit()
	w.Close()
	if e != nil {
		t.Fatal(e)
	}
	roots = append(roots, m363Native{kind: "tree", id: fork.Tree, gen: fork.Gen, path: "renamed.img", body: base})
	unrelated, e := s.VolumeImport(bytes.NewReader(other), int64(len(other)), g)
	if e != nil {
		t.Fatal(e)
	}
	roots = append(roots, m363Native{kind: "volume", id: unrelated.Volume, gen: unrelated.Gen, body: other})
	dir := t.TempDir()
	var paths []string
	for i := range roots {
		r := &roots[i]
		p := filepath.Join(dir, fmt.Sprintf("%d.native", i))
		f, e := os.Create(p)
		if e != nil {
			t.Fatal(e)
		}
		switch r.kind {
		case "snapshot":
			_, e = s.exportBundle(r.id, f, true)
		case "volume":
			_, e = s.VolumeBundleExport(r.id, r.gen, 0, f)
		case "tree":
			_, e = s.FileTreeBundleExport(r.id, r.gen, 0, f)
		}
		ce := f.Close()
		if e != nil || ce != nil {
			t.Fatal("actual native full bundle", e, ce)
		}
		r.file = p
		paths = append(paths, p)
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native source deep", e, v.Issues)
	}
	for _, indices := range [][]int{{0, 1, 2, 3, 4, 5}, {0, 6}, {0, 1, 2, 3, 4, 5, 6}} {
		var names []string
		for _, i := range indices {
			names = append(names, paths[i])
		}
		archive, all, unique, copies := m363Encode(t, names)
		p := filepath.Join(t.TempDir(), "roots.shared")
		if e = os.WriteFile(p, archive, 0600); e != nil {
			t.Fatal(e)
		}
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		reconstructed := m363Decode(t, b, t.TempDir())
		for i, p := range reconstructed {
			a, e := os.ReadFile(names[i])
			if e != nil {
				t.Fatal(e)
			}
			n, e := os.ReadFile(p)
			if e != nil || !bytes.Equal(a, n) {
				t.Fatal("exact native bundle replay", e)
			}
		}
		for i, j := 0, len(reconstructed)-1; i < j; i, j = i+1, j-1 {
			reconstructed[i], reconstructed[j] = reconstructed[j], reconstructed[i]
		}
		view, e := openBundles(reconstructed, true)
		if e != nil {
			t.Fatal("native in-place open exact originals", e)
		}
		for _, i := range indices {
			m363Verify(t, view, roots[i])
		}
		if e = closeBundles(view); e != nil {
			t.Fatal(e)
		}
		t.Logf("roots=%v complete_native=%d shared_wrapper=%d unique_record_bytes=%d repeated_record_count=%d exact_in_place=true", indices, all, len(archive), unique, copies)
	}
}
