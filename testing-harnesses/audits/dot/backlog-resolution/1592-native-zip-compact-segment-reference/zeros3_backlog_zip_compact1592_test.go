package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
	"unsafe"
)

type zipRow1592 struct {
	out, outLen, plain, plainLen int64
	index                        int32
	kind                         byte
}
type zipDef1592 struct {
	skel  []byte
	units [][]byte
	index []byte
}
type zipCompact1592 struct {
	rows []zipRow1592
	raw  [][]byte
	def  []zipDef1592
}

func packZIP1592(segs []zipSeg) *zipCompact1592 {
	nr, nd := 0, 0
	for _, s := range segs {
		if s.kind == zipSegRaw {
			nr++
		}
		if s.kind == zipSegDeflate {
			nd++
		}
	}
	t := &zipCompact1592{rows: make([]zipRow1592, 0, len(segs)), raw: make([][]byte, 0, nr), def: make([]zipDef1592, 0, nd)}
	for _, s := range segs {
		r := zipRow1592{out: s.out, outLen: s.outLen, plain: s.plain, plainLen: s.plainLen, kind: s.kind, index: -1}
		if s.kind == zipSegRaw {
			r.index = int32(len(t.raw))
			t.raw = append(t.raw, s.raw)
		}
		if s.kind == zipSegDeflate {
			r.index = int32(len(t.def))
			t.def = append(t.def, zipDef1592{s.skel, s.units, s.index})
		}
		t.rows = append(t.rows, r)
	}
	return t
}
func (t *zipCompact1592) segment(i int) zipSeg {
	r := t.rows[i]
	s := zipSeg{out: r.out, outLen: r.outLen, plain: r.plain, plainLen: r.plainLen, kind: r.kind}
	if r.kind == zipSegRaw {
		s.raw = t.raw[r.index]
	}
	if r.kind == zipSegDeflate {
		d := t.def[r.index]
		s.skel, s.units, s.index = d.skel, d.units, d.index
	}
	return s
}
func same1592(a, b zipSeg) bool {
	if a.kind != b.kind || a.out != b.out || a.outLen != b.outLen || a.plain != b.plain || a.plainLen != b.plainLen || !bytes.Equal(a.raw, b.raw) || !bytes.Equal(a.skel, b.skel) || !bytes.Equal(a.index, b.index) || len(a.units) != len(b.units) {
		return false
	}
	for i := range a.units {
		if !bytes.Equal(a.units[i], b.units[i]) {
			return false
		}
	}
	return true
}
func compactRead1592(c *repCall, t *zipCompact1592, body io.ReaderAt, off, n int64, w io.Writer) error {
	end := off + n
	i, _ := slices.BinarySearchFunc(t.rows, off, func(s zipRow1592, x int64) int { return cmp.Compare(s.out+s.outLen, x+1) })
	j, _ := slices.BinarySearchFunc(t.rows, end, func(s zipRow1592, x int64) int { return cmp.Compare(s.out, x) })
	if e := c.decodeWork().step(int64(j - i)); e != nil {
		return e
	}
	var plain io.ReaderAt = body
	if j > i {
		last := t.rows[j-1]
		p := last.plain + last.plainLen
		if last.kind == zipSegStored && end < last.out+last.outLen {
			p = last.plain + end - last.out
		}
		plain = &zipAhead{ra: body, size: p}
	}
	for k := i; k < j; k++ {
		s := t.segment(k)
		if e := zipWrite(c, k, &s, plain, max(off, s.out)-s.out, min(end, s.out+s.outLen)-s.out, w); e != nil {
			return e
		}
	}
	return nil
}
func TestBacklogZipCompact1592(t *testing.T) {
	defer func() { zipSourceWindow1574 = 0 }()
	zipSourceWindow1574 = 256 << 10 // exact proven 1574 construction reference only
	for _, f := range []struct{ label, path, root string }{{"65534", filepath.Join(os.Getenv("ZEROS3_1567_FIXTURES"), "count-65534.zip"), "f0a2058b8ef11a5c0b1655cabac562db03b307c693a127547bff9d09940a8af4"}, {"deflate-heavy", filepath.Join(os.Getenv("ZEROS3_1591_FIXTURES"), "deflate-heavy.zip"), ""}} {
		raw, e := os.ReadFile(f.path)
		if e != nil {
			t.Fatal(e)
		}
		dir := t.TempDir()
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		if _, e = s.PutObject("b", "original", raw, "application/zip", nil); e != nil {
			t.Fatal(e)
		}
		_, m, e := s.HeadObject("b", "original")
		if e != nil {
			t.Fatal(e)
		}
		canon := &repCanon{}
		root, _, e := s.repConstructOpt(m, nil, nil, 0, true, nil, canon, false)
		if e != nil || canon.File == nil {
			t.Fatal("actual native root", e)
		}
		if f.root != "" && fmt.Sprintf("%x", root.Rep) != f.root {
			t.Fatal("exact prior root")
		}
		done := s.beginOp()
		ing, e := s.ingestStream(io.NewSectionReader(canon.File, 0, canon.Size), true, ingestOptions{size: canon.Size, overlapFlush: true})
		if e == nil && (ing.size != canon.Size || ing.objSHA256 != canon.SHA) {
			e = fmt.Errorf("canonical identity")
		}
		if e == nil {
			_, e = s.commitIngested("b", "canonical", ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
		_, cm, e := s.HeadObject("b", "canonical")
		if e != nil {
			t.Fatal(e)
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		makeEnv := func(rc *repReadCache) (*storeRepSource, *authObjAt, *repEnv) {
			src := s.newRepSource(root.Descs, nil)
			body := s.newAuthObjAt(cm)
			env := &repEnv{Src: src, Limits: repProdLimits, Cache: rc, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
				if id != canon.SHA || size != canon.Size {
					return nil, fmt.Errorf("wrong body")
				}
				return body, nil
			}}
			return src, body, env
		}
		src, body, env := makeEnv(nil)
		c, e := env.open(root.Rep)
		if e != nil || c.Rep.Kind != repKindZip {
			t.Fatal("actual ZIP root", e)
		}
		segs, e := zipParse(c)
		if e != nil {
			t.Fatal(e)
		}
		compact := packZIP1592(segs)
		var nested int64
		for i, v := range segs {
			if !same1592(v, compact.segment(i)) {
				t.Fatal("exact complete projection", i)
			}
			nested += int64(cap(v.units)) * int64(unsafe.Sizeof([]byte{}))
		}
		old := int64(cap(segs))*int64(unsafe.Sizeof(zipSeg{})) + nested
		newSize := int64(cap(compact.rows))*int64(unsafe.Sizeof(zipRow1592{})) + int64(cap(compact.raw))*int64(unsafe.Sizeof([]byte{})) + int64(cap(compact.def))*int64(unsafe.Sizeof(zipDef1592{})) + nested
		t.Logf("zip1592 label=%s segments=%d raw=%d deflate=%d stock_structure=%d packed_structure=%d shared_payload_backing_unchanged=true", f.label, len(segs), len(compact.raw), len(compact.def), old, newSize)
		n, sum, e := env.reconstruct(root.Rep, io.Discard)
		if e != nil || n != int64(len(raw)) || sum != sha256.Sum256(raw) {
			t.Fatal("exact full native original", e)
		}
		src.close()
		body.close()
		segs = nil
		rc := newRepReadCache(repReadCacheBytes)
		rnd := rand.New(rand.NewPCG(1592, 195))
		var offsets []int64
		for i := 0; i < 8; i++ {
			offsets = append(offsets, rnd.Int64N(int64(len(raw))-4096))
		}
		for _, mode := range []string{"stock", "compact"} {
			for i, off := range offsets {
				src, body, env := makeEnv(rc)
				c, e := env.open(root.Rep)
				if e != nil {
					t.Fatal(e)
				}
				var got bytes.Buffer
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				st := time.Now()
				if mode == "stock" {
					e = zipReadRange(c, off, 4096, &got)
				} else {
					e = compactRead1592(c, compact, body, off, 4096, &got)
				}
				dt := time.Since(st)
				runtime.ReadMemStats(&b)
				if e != nil || !bytes.Equal(got.Bytes(), raw[off:off+4096]) {
					t.Fatal("exact selected", mode, i, e)
				}
				rc.mu.Lock()
				_, admitted := rc.derived[root.Rep]
				rc.mu.Unlock()
				t.Logf("zip1592 selected label=%s arm=%s i=%d stock_derived_admitted=%v component_chunks=%d component_stored=%d alloc=%d ns=%d", f.label, mode, i, admitted, src.stats.Chunks, src.stats.StoredBytes, b.TotalAlloc-a.TotalAlloc, dt.Nanoseconds())
				src.close()
				body.close()
			}
		}
		runtime.KeepAlive(compact)
		if v, e := s.Verify(true); e != nil || !v.OK() {
			t.Fatal("native deep", e, v.Issues)
		}
		s.Close()
		canon.close()
		os.RemoveAll(dir)
	}
}
