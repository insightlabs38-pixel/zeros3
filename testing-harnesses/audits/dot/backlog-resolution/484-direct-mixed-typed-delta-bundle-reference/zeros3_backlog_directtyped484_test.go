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
	"runtime"
	"testing"
	"time"
)

type direct484Root struct {
	closeFns            []func() error
	prefix              []byte
	h                   hash.Hash
	membership          []int
	stored, raw, packed int64
}

func direct484Export(t *testing.T, s *Store, roots []direct484Spec, out *os.File) (int, int, int64) {
	t.Helper()
	rr := make([]direct484Root, len(roots))
	by := make(map[[32]byte][]int)
	var descs []bundleChunkDesc
	defer func() {
		for i := range rr {
			for j := len(rr[i].closeFns) - 1; j >= 0; j-- {
				if e := rr[i].closeFns[j](); e != nil {
					t.Error(e)
				}
			}
		}
	}()
	for i, r := range roots {
		var plan []bundleChunkDesc
		var rootRaw []byte
		var baseCommit [32]byte
		var magic string
		if r.kind == "volume" {
			magic = volBundleMagic
			rd, e := s.VolumeOpenReader(r.id, r.gen)
			if e != nil {
				t.Fatal(e)
			}
			rr[i].closeFns = append(rr[i].closeFns, rd.Close)
			rootRaw = rd.root.raw
			var br *VolumeRoot
			if r.base != 0 {
				b, e := s.VolumeOpenReader(r.id, r.base)
				if e != nil {
					t.Fatal(e)
				}
				rr[i].closeFns = append(rr[i].closeFns, b.Close)
				br = b.root
				baseCommit = br.commit
			}
			done := s.beginRead()
			plan, e = s.volNeeds(rd.root, br)
			done()
			if e != nil {
				t.Fatal(e)
			}
		} else if r.kind == "tree" {
			magic = ftBundleMagic
			rd, e := s.FileTreeOpenReader(r.id, r.gen)
			if e != nil {
				t.Fatal(e)
			}
			rr[i].closeFns = append(rr[i].closeFns, rd.Close)
			rootRaw = rd.root.raw
			var br *FileTreeRoot
			if r.base != 0 {
				b, e := s.FileTreeOpenReader(r.id, r.base)
				if e != nil {
					t.Fatal(e)
				}
				rr[i].closeFns = append(rr[i].closeFns, b.Close)
				br = b.root
				baseCommit = br.commit
			}
			done := s.beginRead()
			plan, e = s.ftNeeds(rd.root, br)
			done()
			if e != nil {
				t.Fatal(e)
			}
		} else {
			t.Fatal("typed fixture")
		}
		if len(plan) == 0 {
			t.Fatal("nonempty reference roots only")
		}
		var bytesTotal uint64
		for _, c := range plan {
			bytesTotal += uint64(c.length)
			by[c.sha] = append(by[c.sha], i)
			descs = append(descs, c)
		}
		hdr := make([]byte, volBundleHeader)
		copy(hdr, magic)
		binary.BigEndian.PutUint16(hdr[8:], volBundleVersion)
		binary.BigEndian.PutUint32(hdr[12:], uint32(len(rootRaw)))
		binary.BigEndian.PutUint64(hdr[16:], uint64(len(plan)))
		binary.BigEndian.PutUint64(hdr[24:], bytesTotal)
		if r.base != 0 {
			binary.BigEndian.PutUint16(hdr[10:], volBundleDelta)
			binary.BigEndian.PutUint64(hdr[32:], r.base)
			copy(hdr[40:], baseCommit[:])
		}
		rr[i].prefix = append(hdr, rootRaw...)
		rr[i].h = sha256.New()
		rr[i].h.Write(rr[i].prefix)
	}
	plan, e := planBundleChunks(descs)
	if e != nil {
		t.Fatal(e)
	}
	spool, e := os.CreateTemp(t.TempDir(), "direct-unique")
	if e != nil {
		t.Fatal(e)
	}
	defer spool.Close()
	var copies int
	var recHeader [bundleChunkHdr]byte
	e = s.codeBundleChunks(plan, func(int) bool { return true }, true, func(i int, c *bundleCodedChunk) error {
		d := plan[i]
		var record bytes.Buffer
		if e := writeBundleChunkRecord(&record, recHeader[:], d, c.payload, c.codec); e != nil {
			return e
		}
		decoded, e := decodePackPayload(c.codec, c.payload, d.length, d.sha, nil)
		if e != nil || len(decoded) != int(d.length) || sha256.Sum256(decoded) != d.sha {
			return fmt.Errorf("native exact record: %v", e)
		}
		if e = sb377Num(spool, uint64(record.Len())); e != nil {
			return e
		}
		if e = sb377Put(spool, record.Bytes()); e != nil {
			return e
		}
		for _, r := range by[d.sha] {
			q := &rr[r]
			q.h.Write(record.Bytes())
			q.membership = append(q.membership, i)
			q.stored += int64(len(c.payload))
			if c.codec == bundleCodecDeflate {
				q.packed++
			} else {
				q.raw++
			}
			copies++
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	st, e := spool.Stat()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = spool.Seek(0, io.SeekStart); e != nil {
		t.Fatal(e)
	}
	digest := sha256.New()
	w := io.MultiWriter(out, digest)
	if e = sb377Put(w, []byte("ZMULTI363")); e != nil {
		t.Fatal(e)
	}
	if e = sb377Num(w, uint64(len(plan))); e != nil {
		t.Fatal(e)
	}
	if n, e := io.Copy(w, spool); e != nil || n != st.Size() {
		t.Fatal("spool copy", n, e)
	}
	if e = sb377Num(w, uint64(len(rr))); e != nil {
		t.Fatal(e)
	}
	putSection := func(b []byte) {
		t.Helper()
		if e := sb377Num(w, uint64(len(b))); e != nil {
			t.Fatal(e)
		}
		if e := sb377Put(w, b); e != nil {
			t.Fatal(e)
		}
	}
	for i := range rr {
		q := &rr[i]
		footer := volBundleFooter(q.stored, q.raw, q.packed)
		q.h.Write(footer)
		nativeFinal := q.h.Sum(nil)
		q.h.Write(nativeFinal)
		orig := q.h.Sum(nil)
		suffix := append(footer, nativeFinal...)
		putSection(q.prefix)
		putSection(suffix)
		if e = sb377Put(w, orig); e != nil {
			t.Fatal(e)
		}
		bitmap := make([]byte, (len(plan)+7)/8)
		var deltas []byte
		last := -1
		for _, idx := range q.membership {
			if idx <= last {
				t.Fatal("ordinary sorted membership")
			}
			bitmap[idx/8] |= 1 << uint(idx%8)
			deltas = binary.AppendUvarint(deltas, uint64(idx-last))
			last = idx
		}
		if len(bitmap) <= len(deltas) {
			if e = sb377Put(w, []byte{0}); e != nil {
				t.Fatal(e)
			}
			putSection(bitmap)
		} else {
			if e = sb377Put(w, []byte{1}); e != nil {
				t.Fatal(e)
			}
			putSection(deltas)
		}
	}
	if e = sb377Put(out, digest.Sum(nil)); e != nil {
		t.Fatal(e)
	}
	if e = out.Sync(); e != nil {
		t.Fatal(e)
	}
	return len(plan), copies, st.Size()
}

type direct484Spec struct {
	kind, id, path string
	gen, base      uint64
	want           []byte
}

func TestBacklogDirectTyped484(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	a, e := os.ReadFile(filepath.Join(root, "elf116-corpus/rg-15.1.0.elf"))
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(root, "dex111-corpus/calendar-25.dex"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	const size = 2 << 20
	var roots []direct484Spec
	v, e := s.VolumeImport(bytes.NewReader(a[:size]), size, VolumeGeometry{Block: 4096, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	roots = append(roots, direct484Spec{kind: "volume", id: v.Volume, gen: v.Gen, want: bytes.Clone(a[:size])})
	w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.WriteAt(b[:65536], 65536); e != nil {
		t.Fatal(e)
	}
	if e = w.Discard(1<<20, 128<<10); e != nil {
		t.Fatal(e)
	}
	v2, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	want := bytes.Clone(a[:size])
	copy(want[65536:], b[:65536])
	clear(want[1<<20 : (1<<20)+(128<<10)])
	roots = append(roots, direct484Spec{kind: "volume", id: v2.Volume, gen: v2.Gen, base: v.Gen, want: want})
	tr, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	tw, e := s.FileTreeOpen(tr.Tree, tr.Gen)
	if e != nil {
		t.Fatal(e)
	}
	f, e := tw.OpenFile("data", os.O_CREATE|os.O_RDWR, 0644)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.WriteAt(a[:size], 0); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	tr, e = tw.Commit()
	if e != nil {
		t.Fatal(e)
	}
	if e = tw.Close(); e != nil {
		t.Fatal(e)
	}
	roots = append(roots, direct484Spec{kind: "tree", id: tr.Tree, gen: tr.Gen, path: "data", want: bytes.Clone(a[:size])})
	tw, e = s.FileTreeOpen(tr.Tree, tr.Gen)
	if e != nil {
		t.Fatal(e)
	}
	f, e = tw.OpenFile("data", os.O_RDWR, 0644)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.WriteAt(b[65536:131072], 2<<20); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	tr2, e := tw.Commit()
	if e != nil {
		t.Fatal(e)
	}
	if e = tw.Close(); e != nil {
		t.Fatal(e)
	}
	treeWant := append(bytes.Clone(a[:size]), b[65536:131072]...)
	roots = append(roots, direct484Spec{kind: "tree", id: tr.Tree, gen: tr2.Gen, base: tr.Gen, path: "data", want: treeWant})
	// Sparse, independent volume and independent tree, not only related roots.
	sp, e := s.VolumeCreate(size, VolumeGeometry{Block: 4096, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	sw, e := s.VolumeOpenWriter(sp.Volume, sp.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = sw.WriteAt(b[131072:262144], 1<<20); e != nil {
		t.Fatal(e)
	}
	sp, e = sw.Commit()
	if e != nil {
		t.Fatal(e)
	}
	if e = sw.Close(); e != nil {
		t.Fatal(e)
	}
	swant := make([]byte, size)
	copy(swant[1<<20:], b[131072:262144])
	roots = append(roots, direct484Spec{kind: "volume", id: sp.Volume, gen: sp.Gen, want: swant})
	tr3, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	tw, e = s.FileTreeOpen(tr3.Tree, tr3.Gen)
	if e != nil {
		t.Fatal(e)
	}
	f, e = tw.OpenFile("other", os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.WriteAt(b[:size], 0); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	tr3, e = tw.Commit()
	if e != nil {
		t.Fatal(e)
	}
	if e = tw.Close(); e != nil {
		t.Fatal(e)
	}
	roots = append(roots, direct484Spec{kind: "tree", id: tr3.Tree, gen: tr3.Gen, path: "other", want: bytes.Clone(b[:size])})
	for _, r := range roots {
		m363Verify(t, s, m363Native{kind: r.kind, id: r.id, gen: r.gen, path: r.path, body: r.want})
	}
	o441Deep(t, s)
	dir := t.TempDir()
	for _, n := range []int{4, 6} {
		var paths []string
		var byteCount int64
		at := time.Now()
		for i, r := range roots[:n] {
			p := filepath.Join(dir, fmt.Sprintf("%d-%d.native", n, i))
			f, e := os.Create(p)
			if e != nil {
				t.Fatal(e)
			}
			var nb int64
			if r.kind == "volume" {
				res, e := s.VolumeBundleExport(r.id, r.gen, r.base, f)
				if e != nil {
					t.Fatal(e)
				}
				nb = res.BundleBytes
			} else {
				res, e := s.FileTreeBundleExport(r.id, r.gen, r.base, f)
				if e != nil {
					t.Fatal(e)
				}
				nb = res.BundleBytes
			}
			if e = f.Close(); e != nil {
				t.Fatal(e)
			}
			byteCount += nb
			paths = append(paths, p)
		}
		exportWall := time.Since(at)
		gold, e := os.CreateTemp(dir, "gold")
		if e != nil {
			t.Fatal(e)
		}
		runtime.GC()
		var x, y runtime.MemStats
		runtime.ReadMemStats(&x)
		at = time.Now()
		u, c, sp := sb377Encode(t, paths, gold)
		goldWall := time.Since(at)
		runtime.ReadMemStats(&y)
		ga := y.TotalAlloc - x.TotalAlloc
		gold.Close()
		out, e := os.CreateTemp(dir, "direct")
		if e != nil {
			t.Fatal(e)
		}
		runtime.GC()
		runtime.ReadMemStats(&x)
		at = time.Now()
		du, dc, dsp := direct484Export(t, s, roots[:n], out)
		dw := time.Since(at)
		runtime.ReadMemStats(&y)
		da := y.TotalAlloc - x.TotalAlloc
		out.Close()
		a, e := os.ReadFile(gold.Name())
		if e != nil {
			t.Fatal(e)
		}
		bb, e := os.ReadFile(out.Name())
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(a, bb) || u != du || c != dc || sp != dsp {
			t.Fatal("exact prior wrapper", n, len(a), len(bb), u, du, c, dc)
		}
		view, proof, e := m365Open(t, out.Name())
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range roots[:n] {
			m363Verify(t, view, m363Native{kind: r.kind, id: r.id, gen: r.gen, path: r.path, body: r.want})
		}
		if e = closeBundles(view); e != nil {
			t.Fatal(e)
		}
		t.Logf("roots=%d native_input=%d wrapper=%d unique=%d members=%d spool=%d proof_read=%d export=%s gold=%s direct=%s gold_alloc=%d direct_alloc=%d exact=%x", n, byteCount, len(a), u, c, sp, proof, exportWall, goldWall, dw, ga, da, sha256.Sum256(bb))
	}
}
