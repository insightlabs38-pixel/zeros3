package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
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
func TestBacklogMultiRoot365(t *testing.T) {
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
		at := time.Now()
		view, proofRead, e := m365Open(t, p)
		openWall := time.Since(at)
		if e != nil {
			t.Fatal("direct pooled native view", e)
		}
		for _, i := range indices {
			m363Verify(t, view, roots[i])
		}
		t.Logf("roots=%v direct_native=true shared_physical=%d source_full=%d proof_stream_bytes=%d native_index_records=%d direct_open_verify_wall=%s", indices, len(b), all, proofRead, len(view.bundles.files[0].recs), openWall)
		if e = closeBundles(view); e != nil {
			t.Fatal(e)
		}
		t.Logf("roots=%v complete_native=%d shared_wrapper=%d unique_record_bytes=%d repeated_record_count=%d direct_in_place=true", indices, all, len(archive), unique, copies)
	}
}

// Verified local experimental wrapper cursor; only metadata and record
// headers are materialized. Record payload reads use native bundleView.
type m365Cursor struct {
	f        *os.File
	off, end int64
}

func (c *m365Cursor) read(n int64) ([]byte, error) {
	if n < 0 || n > c.end-c.off || n > int64(maxBundleManifest)+int64(maxBundleDescriptor) {
		return nil, fmt.Errorf("wrapper metadata geometry")
	}
	b := make([]byte, n)
	if _, e := c.f.ReadAt(b, c.off); e != nil {
		return nil, e
	}
	c.off += n
	return b, nil
}
func (c *m365Cursor) uv() (uint64, error) {
	var buf [10]byte
	for i := range buf {
		b, e := c.read(1)
		if e != nil {
			return 0, e
		}
		buf[i] = b[0]
		if b[0] < 128 {
			v, n := binary.Uvarint(buf[:i+1])
			if n <= 0 {
				return 0, fmt.Errorf("wrapper number")
			}
			return v, nil
		}
	}
	return 0, fmt.Errorf("wrapper number length")
}
func (c *m365Cursor) blob() ([]byte, int64, error) {
	n, e := c.uv()
	if e != nil || n > uint64(c.end-c.off) {
		return nil, 0, fmt.Errorf("wrapper blob size %v", e)
	}
	at := c.off
	b, e := c.read(int64(n))
	return b, at, e
}

type m365Span struct {
	off, n int64
	sum    [32]byte
	r      bundleRec
}

func m365CopyHash(f *os.File, h hash.Hash, off, n int64, buf []byte) error {
	k, e := io.CopyBuffer(h, io.NewSectionReader(f, off, n), buf)
	if e != nil || k != n {
		return fmt.Errorf("exact wrapper stream %d/%d %v", k, n, e)
	}
	return nil
}
func m365Open(t *testing.T, name string) (out *Store, proofRead int64, err error) {
	t.Helper()
	f, e := os.Open(name)
	if e != nil {
		return nil, 0, e
	}
	v := newBundleView()
	b := &bundleFile{f: f, name: name}
	v.files = append(v.files, b)
	defer func() {
		if err != nil {
			v.close()
		}
	}()
	fi, e := f.Stat()
	if e != nil || fi.Size() < 41 {
		return nil, 0, fmt.Errorf("wrapper size %v", e)
	}
	end := fi.Size() - 32
	var want [32]byte
	if _, e = f.ReadAt(want[:], end); e != nil {
		return nil, 0, e
	}
	buf := make([]byte, 1<<20)
	h := sha256.New()
	if e = m365CopyHash(f, h, 0, end, buf); e != nil || !bytes.Equal(h.Sum(nil), want[:]) {
		return nil, 0, fmt.Errorf("wrapper SHA %v", e)
	}
	proofRead = end
	c := m365Cursor{f: f, end: end}
	magic, e := c.read(9)
	if e != nil || string(magic) != "ZMULTI363" {
		return nil, 0, fmt.Errorf("wrapper magic")
	}
	count, e := c.uv()
	if e != nil || count == 0 || count > uint64(end-c.off)/bundleChunkHdr {
		return nil, 0, fmt.Errorf("wrapper record count")
	}
	spans := make([]m365Span, 0, count)
	var prev [32]byte
	for i := uint64(0); i < count; i++ {
		n, e := c.uv()
		if e != nil || n < bundleChunkHdr || n > uint64(c.end-c.off) {
			return nil, 0, fmt.Errorf("record span")
		}
		at := c.off
		head, e := c.read(bundleChunkHdr)
		if e != nil {
			return nil, 0, e
		}
		sum := [32]byte(head[:32])
		r := bundleRec{off: c.off, logical: binary.BigEndian.Uint32(head[32:]), stored: binary.BigEndian.Uint32(head[36:]), codec: head[40]}
		if int64(n) != int64(bundleChunkHdr)+int64(r.stored) || r.logical > cdcMaxChunkSize {
			return nil, 0, fmt.Errorf("record geometry")
		}
		if e = checkPackLengths(r.codec, r.stored, r.logical); e != nil {
			return nil, 0, e
		}
		if i > 0 && bytes.Compare(prev[:], sum[:]) > 0 {
			return nil, 0, fmt.Errorf("record order")
		}
		if i == 0 || prev != sum {
			b.sums = append(b.sums, sum)
			b.recs = append(b.recs, r)
		}
		prev = sum
		spans = append(spans, m365Span{at, int64(n), sum, r})
		c.off += int64(r.stored)
	}
	roots, e := c.uv()
	if e != nil || roots == 0 || roots > uint64(c.end-c.off) {
		return nil, 0, fmt.Errorf("root count")
	}
	for range roots {
		pre, preAt, e := c.blob()
		if e != nil {
			return nil, 0, e
		}
		post, _, e := c.blob()
		if e != nil || len(pre) < 8 || len(post) < 32 {
			return nil, 0, fmt.Errorf("root geometry")
		}
		desc, e := c.read(33)
		if e != nil {
			return nil, 0, e
		}
		original := [32]byte(desc[:32])
		mode := desc[32]
		ref, _, e := c.blob()
		if e != nil {
			return nil, 0, e
		}
		var ids []int
		if mode == 0 {
			if len(ref) != (len(spans)+7)/8 {
				return nil, 0, fmt.Errorf("root bitmap geometry")
			}
			for j := 0; j < len(ref)*8; j++ {
				if ref[j/8]&(1<<uint(j%8)) != 0 {
					if j >= len(spans) {
						return nil, 0, fmt.Errorf("trailing bitmap")
					}
					ids = append(ids, j)
				}
			}
		} else if mode == 1 {
			prior := -1
			for len(ref) > 0 {
				delta, k := binary.Uvarint(ref)
				if k <= 0 || delta == 0 || delta > uint64(len(spans)) {
					return nil, 0, fmt.Errorf("root ordinal")
				}
				prior += int(delta)
				if prior >= len(spans) {
					return nil, 0, fmt.Errorf("root ordinal bounds")
				}
				ids = append(ids, prior)
				ref = ref[k:]
			}
		} else {
			return nil, 0, fmt.Errorf("root selection mode")
		}
		// Full native original SHA AND native footer SHA streamed directly across
		// shared spans. No original file or extra raw data copy is produced.
		sh := sha256.New()
		sh.Write(pre)
		var last [32]byte
		for j, i := range ids {
			sp := spans[i]
			if j > 0 && bytes.Compare(last[:], sp.sum[:]) >= 0 {
				return nil, 0, fmt.Errorf("native per-root record order")
			}
			last = sp.sum
			if e = m365CopyHash(f, sh, sp.off, sp.n, buf); e != nil {
				return nil, 0, e
			}
			proofRead += sp.n
		}
		sh.Write(post[:len(post)-32])
		if !bytes.Equal(sh.Sum(nil), post[len(post)-32:]) {
			return nil, 0, fmt.Errorf("original native footer SHA")
		}
		sh.Write(post[len(post)-32:])
		if !bytes.Equal(sh.Sum(nil), original[:]) {
			return nil, 0, fmt.Errorf("original native complete SHA")
		}
		switch string(pre[:8]) {
		case volBundleMagic, ftBundleMagic:
			hd, raw, e := openRootBundle(bytes.NewReader(pre), string(pre[:8]))
			if e != nil || hd.chunks != uint64(len(ids)) || hd.hr.n != int64(len(pre)) {
				return nil, 0, fmt.Errorf("native typed root prefix %v", e)
			}
			r := &bundleRoot{}
			if string(pre[:8]) == volBundleMagic {
				r.vol, e = parseVolumeRoot(raw)
				if e != nil {
					return nil, 0, e
				}
				r.kind, r.id, r.gen, r.commit = volumeKind, r.vol.Volume, r.vol.Gen, r.vol.commit
			} else {
				r.tree, e = parseFileTreeRoot(raw)
				if e != nil {
					return nil, 0, e
				}
				r.kind, r.id, r.gen, r.commit = fileTreeKind, r.tree.Tree, r.tree.Gen, r.tree.commit
			}
			if hd.baseGen != 0 {
				base := v.root(r.kind, r.id, hd.baseGen)
				if hd.baseGen >= r.gen || base == nil || base.commit != hd.baseCommit {
					return nil, 0, fmt.Errorf("native root base relationship")
				}
			}
			if old := v.root(r.kind, r.id, r.gen); old != nil {
				if old.commit != r.commit {
					return nil, 0, fmt.Errorf("root identity")
				}
			} else {
				all := append(v.roots[r.kind][r.id], r)
				sort.Slice(all, func(i, j int) bool { return all[i].gen < all[j].gen })
				v.roots[r.kind][r.id] = all
			}
			v.last = r
		case bundleMagic:
			if len(pre) < bundleHeaderSize {
				return nil, 0, fmt.Errorf("snapshot header")
			}
			hd, e := parseBundleHeader(pre[:bundleHeaderSize])
			if e != nil || hd.chunks != uint64(len(ids)) || int(hd.descLen) > len(pre)-bundleHeaderSize {
				return nil, 0, fmt.Errorf("snapshot geometry %v", e)
			}
			at := bundleHeaderSize + int(hd.descLen)
			frame := pre[bundleHeaderSize:at]
			d, e := decodeSnapshotDescriptor(frame)
			if e != nil {
				return nil, 0, e
			}
			want, e := bundleManifestRefs(d)
			if e != nil || len(want) != int(hd.manifests) {
				return nil, 0, fmt.Errorf("snapshot manifests %v", e)
			}
			r := bytes.NewReader(pre[at:])
			pos := preAt + int64(at)
			for i := range want {
				_, e = readBundleManifests(r, want[i:i+1], func(uuid string, data []byte) error {
					pos += bundleManifestHdr
					if old, ok := v.mans[uuid]; ok && old.sha != want[i].sha {
						return fmt.Errorf("manifest identity")
					}
					v.mans[uuid] = bundleSpan{f: b, off: pos, n: len(data), sha: want[i].sha}
					pos += int64(len(data))
					_, nodes, e := openListImage(data)
					if e != nil {
						return e
					}
					for _, n := range nodes {
						v.nodes[n.sum] = bytes.Clone(n.data)
					}
					return nil
				})
				if e != nil {
					return nil, 0, e
				}
			}
			if r.Len() != 0 {
				return nil, 0, fmt.Errorf("snapshot prefix trailing")
			}
			sn := &bundleSnap{d: d, frame: bytes.Clone(frame)}
			if old := v.snaps[d.SnapshotID]; old != nil && !bytes.Equal(old.frame, frame) {
				return nil, 0, fmt.Errorf("snapshot identity")
			}
			v.snaps[d.SnapshotID] = sn
			v.last = sn
		default:
			return nil, 0, fmt.Errorf("native root kind")
		}
	}
	if c.off != c.end {
		return nil, 0, fmt.Errorf("wrapper end")
	}
	v.scratch, e = os.MkdirTemp("", "zeros3-multi-reference-")
	if e != nil {
		return nil, 0, e
	}
	s, e := OpenStore(v.scratch)
	if e != nil {
		return nil, 0, e
	}
	s.bundles = v
	s.sharedOpen = true
	return s, proofRead, nil
}
