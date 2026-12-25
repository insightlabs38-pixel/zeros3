package main

import (
	"bufio"
	"bytes"
	"container/heap"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

type sb377Pos struct {
	f, i int
	sum  [32]byte
}
type sb377Heap []sb377Pos

func (h sb377Heap) Len() int { return len(h) }
func (h sb377Heap) Less(i, j int) bool {
	c := bytes.Compare(h[i].sum[:], h[j].sum[:])
	if c != 0 {
		return c < 0
	}
	return h[i].f < h[j].f
}
func (h sb377Heap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *sb377Heap) Push(x any)   { *h = append(*h, x.(sb377Pos)) }
func (h *sb377Heap) Pop() any     { a := *h; x := a[len(a)-1]; *h = a[:len(a)-1]; return x }

type sb377Wire struct {
	pos sb377Pos
	sha [32]byte
	n   int
}
type sb377Member struct {
	f     *os.File
	w     *bufio.Writer
	last  int
	bytes int64
}

func sb377Put(w io.Writer, b []byte) error {
	n, e := w.Write(b)
	if e == nil && n != len(b) {
		e = io.ErrShortWrite
	}
	return e
}
func sb377Num(w io.Writer, n uint64) error {
	var b [10]byte
	k := binary.PutUvarint(b[:], n)
	return sb377Put(w, b[:k])
}
func sb377Section(w io.Writer, f *os.File, off, n int64, buf []byte) error {
	if e := sb377Num(w, uint64(n)); e != nil {
		return e
	}
	got, e := io.CopyBuffer(w, io.NewSectionReader(f, off, n), buf)
	if e == nil && got != n {
		e = io.ErrUnexpectedEOF
	}
	return e
}
func sb377Bits(w io.Writer, src *os.File, unique int) error {
	if _, e := src.Seek(0, io.SeekStart); e != nil {
		return e
	}
	r := bufio.NewReader(src)
	idx, at := -1, 0
	var cur byte
	var zero [4096]byte
	flush := func(to int) error {
		if to <= at {
			return nil
		}
		if e := sb377Put(w, []byte{cur}); e != nil {
			return e
		}
		at++
		cur = 0
		for at < to {
			n := min(len(zero), to-at)
			if e := sb377Put(w, zero[:n]); e != nil {
				return e
			}
			at += n
		}
		return nil
	}
	for {
		d, e := binary.ReadUvarint(r)
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		if d == 0 || d > uint64(unique) || idx+int(d) >= unique {
			return fmt.Errorf("membership index")
		}
		idx += int(d)
		if e = flush(idx / 8); e != nil {
			return e
		}
		cur |= 1 << uint(idx%8)
	}
	return flush((unique + 7) / 8)
}
func sb377Encode(t *testing.T, names []string, out *os.File) (unique, copies int, spoolBytes int64) {
	t.Helper()
	v, e := openBundles(names, true)
	if e != nil {
		t.Fatal(e)
	}
	defer closeBundles(v)
	fs := v.bundles.files
	spool, e := os.CreateTemp(t.TempDir(), "wire-spool")
	if e != nil {
		t.Fatal(e)
	}
	defer spool.Close()
	sw := bufio.NewWriterSize(spool, 128<<10)
	members := make([]sb377Member, len(fs))
	var h sb377Heap
	md := t.TempDir()
	for i, f := range fs {
		if len(f.recs) == 0 {
			t.Fatal("fixture has no records")
		}
		m, e := os.CreateTemp(md, "membership")
		if e != nil {
			t.Fatal(e)
		}
		defer m.Close()
		members[i] = sb377Member{f: m, w: bufio.NewWriterSize(m, 16<<10), last: -1}
		heap.Push(&h, sb377Pos{i, 0, f.sums[0]})
	}
	// No union payload/map retained: at most one logical digest's fan-in refs,
	// two reusable wire buffers and one decoded native record at a time.
	// Native openBundles still owns its ordinary per-input metadata indexes.
	read := func(p sb377Pos, buf []byte) []byte {
		f := fs[p.f]
		r := f.recs[p.i]
		n := bundleChunkHdr + int(r.stored)
		if cap(buf) < n {
			buf = make([]byte, n)
		} else {
			buf = buf[:n]
		}
		if k, e := f.f.ReadAt(buf, r.off-bundleChunkHdr); e != nil || k != n {
			t.Fatal("wire record", k, e)
		}
		return buf
	}
	var a, b []byte
	for h.Len() > 0 {
		top := heap.Pop(&h).(sb377Pos)
		group := []sb377Pos{top}
		for h.Len() > 0 && h[0].sum == top.sum {
			group = append(group, heap.Pop(&h).(sb377Pos))
		}
		refs := make([]sb377Wire, 0, len(group))
		for _, p := range group {
			a = read(p, a)
			rec := fs[p.f].recs[p.i]
			decoded, e := decodePackPayload(rec.codec, a[bundleChunkHdr:], rec.logical, p.sum, nil)
			if e != nil || sha256.Sum256(decoded) != p.sum || len(decoded) != int(rec.logical) {
				t.Fatal("same native full record proof", e)
			}
			refs = append(refs, sb377Wire{p, sha256.Sum256(a), len(a)})
			if p.i+1 < len(fs[p.f].recs) {
				heap.Push(&h, sb377Pos{p.f, p.i + 1, fs[p.f].sums[p.i+1]})
			}
		}
		slices.SortFunc(refs, func(x, y sb377Wire) int { return bytes.Compare(x.sha[:], y.sha[:]) })
		for i := 0; i < len(refs); {
			j := i + 1
			for j < len(refs) && refs[j].sha == refs[i].sha {
				j++
			}
			a = read(refs[i].pos, a)
			if sha256.Sum256(a) != refs[i].sha {
				t.Fatal("input changed")
			}
			for k := i + 1; k < j; k++ {
				b = read(refs[k].pos, b)
				if !bytes.Equal(a, b) {
					t.Fatal("duplicate wire identity")
				}
			}
			if e = sb377Num(sw, uint64(len(a))); e != nil {
				t.Fatal(e)
			}
			if e = sb377Put(sw, a); e != nil {
				t.Fatal(e)
			}
			for k := i; k < j; k++ {
				m := &members[refs[k].pos.f]
				delta := unique - m.last
				if delta <= 0 {
					t.Fatal("native order")
				}
				var q [10]byte
				n := binary.PutUvarint(q[:], uint64(delta))
				if e = sb377Put(m.w, q[:n]); e != nil {
					t.Fatal(e)
				}
				m.bytes += int64(n)
				m.last = unique
				copies++
			}
			unique++
			i = j
		}
	}
	if e = sw.Flush(); e != nil {
		t.Fatal(e)
	}
	st, e := spool.Stat()
	if e != nil {
		t.Fatal(e)
	}
	spoolBytes = st.Size()
	if _, e = spool.Seek(0, io.SeekStart); e != nil {
		t.Fatal(e)
	}
	for i := range members {
		if e = members[i].w.Flush(); e != nil {
			t.Fatal(e)
		}
	}
	digest := sha256.New()
	w := io.MultiWriter(out, digest)
	buf := make([]byte, 128<<10)
	if e = sb377Put(w, []byte("ZMULTI363")); e != nil {
		t.Fatal(e)
	}
	if e = sb377Num(w, uint64(unique)); e != nil {
		t.Fatal(e)
	}
	if n, e := io.CopyBuffer(w, spool, buf); e != nil || n != spoolBytes {
		t.Fatal("spool", n, e)
	}
	if e = sb377Num(w, uint64(len(fs))); e != nil {
		t.Fatal(e)
	}
	for i, f := range fs {
		first := f.recs[0].off - bundleChunkHdr
		last := f.recs[len(f.recs)-1]
		end := last.off + int64(last.stored)
		st, e := f.f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		if e = sb377Section(w, f.f, 0, first, buf); e != nil {
			t.Fatal(e)
		}
		if e = sb377Section(w, f.f, end, st.Size()-end, buf); e != nil {
			t.Fatal(e)
		}
		orig := sha256.New()
		if n, e := io.CopyBuffer(orig, io.NewSectionReader(f.f, 0, st.Size()), buf); e != nil || n != st.Size() {
			t.Fatal("original native SHA", n, e)
		}
		if e = sb377Put(w, orig.Sum(nil)); e != nil {
			t.Fatal(e)
		}
		m := members[i]
		bitBytes := int64((unique + 7) / 8)
		if bitBytes <= m.bytes {
			if e = sb377Put(w, []byte{0}); e != nil {
				t.Fatal(e)
			}
			if e = sb377Num(w, uint64(bitBytes)); e != nil {
				t.Fatal(e)
			}
			if e = sb377Bits(w, m.f, unique); e != nil {
				t.Fatal(e)
			}
		} else {
			if e = sb377Put(w, []byte{1}); e != nil {
				t.Fatal(e)
			}
			if e = sb377Section(w, m.f, 0, m.bytes, buf); e != nil {
				t.Fatal(e)
			}
		}
	}
	if e = sb377Put(out, digest.Sum(nil)); e != nil {
		t.Fatal(e)
	}
	if e = out.Sync(); e != nil {
		t.Fatal(e)
	}
	return
}
func TestBacklogStreamBundle377(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	elf, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	other, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	base := bytes.Clone(elf[1<<20 : 9<<20])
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
	v, e := s.VolumeImportObject("b", "disk.img", VolumeGeometry{Block: 4096, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	var paths []string
	var roots []*VolumeRoot
	var wants [][32]byte
	for i := range 33 {
		r, e := s.VolumeFork(v.Volume, v.Gen)
		if e != nil {
			t.Fatal(e)
		}
		w, e := s.VolumeOpenWriter(r.Volume, r.Gen)
		if e != nil {
			t.Fatal(e)
		}
		off := int64((i*37 + 1) * 4096)
		p := other[i*4096 : (i+1)*4096]
		if _, e = w.WriteAt(p, off); e != nil {
			t.Fatal(e)
		}
		r, e = w.Commit()
		w.Close()
		if e != nil {
			t.Fatal(e)
		}
		want := bytes.Clone(base)
		copy(want[off:], p)
		wants = append(wants, sha256.Sum256(want))
		roots = append(roots, r)
		path := filepath.Join(dir, fmt.Sprintf("%02d.native", i))
		f, e := os.Create(path)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.VolumeBundleExport(r.Volume, r.Gen, 0, f); e != nil {
			t.Fatal(e)
		}
		f.Close()
		paths = append(paths, path)
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal(e, vr.Issues)
	}
	for _, n := range []int{7, 33} {
		var m0, m1 runtime.MemStats
		runtime.ReadMemStats(&m0)
		now := time.Now()
		gold, all, _, copies := m363Encode(t, paths[:n])
		goldWall := time.Since(now)
		runtime.ReadMemStats(&m1)
		goldAlloc := m1.TotalAlloc - m0.TotalAlloc
		wantSHA := sha256.Sum256(gold)
		goldSize := len(gold)
		gold = nil
		dest := filepath.Join(dir, fmt.Sprintf("%d.multi", n))
		f, e := os.Create(dest)
		if e != nil {
			t.Fatal(e)
		}
		runtime.ReadMemStats(&m0)
		now = time.Now()
		unique, count, spool := sb377Encode(t, paths[:n], f)
		wall := time.Since(now)
		runtime.ReadMemStats(&m1)
		alloc := m1.TotalAlloc - m0.TotalAlloc
		f.Close()
		st, e := os.Stat(dest)
		if e != nil || st.Size() != int64(goldSize) || count != copies {
			t.Fatal("exact wrapper count/size", e)
		}
		f, e = os.Open(dest)
		if e != nil {
			t.Fatal(e)
		}
		hash := sha256.New()
		if _, e = io.Copy(hash, f); e != nil || !bytes.Equal(hash.Sum(nil), wantSHA[:]) {
			t.Fatal("exact original wrapper bytes", e)
		}
		f.Close()
		view, _, e := m365Open(t, dest)
		if e != nil {
			t.Fatal("direct native shared wrapper", e)
		}
		for i, r := range roots[:n] {
			sum, _, e := view.VolumeDigest(r.Volume, r.Gen)
			if e != nil || sum != wants[i] {
				t.Fatal("exact native root", i, e)
			}
		}
		closeBundles(view)
		t.Logf("roots=%d original_native_bytes=%d wrapper_bytes=%d unique=%d copies=%d spool_bytes=%d reference_wall=%s streaming_wall=%s reference_alloc=%d streaming_alloc=%d exact=true", n, all, goldSize, unique, count, spool, goldWall, wall, goldAlloc, alloc)
	}
}
