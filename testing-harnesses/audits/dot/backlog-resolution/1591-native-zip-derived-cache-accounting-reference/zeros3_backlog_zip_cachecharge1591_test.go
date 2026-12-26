package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"unsafe"
)

func TestBacklogZipCacheCharge1591(t *testing.T) {
	defer func() { zipChargeObserve1591 = nil }()
	for _, fixture := range []struct{ name, path string }{{"deflate-heavy", filepath.Join(os.Getenv("ZEROS3_1591_FIXTURES"), "deflate-heavy.zip")}, {"opaque-mixed", filepath.Join(os.Getenv("ZEROS3_1563_FIXTURES"), "method-12-191.zip")}, {"stored4096", filepath.Join(os.Getenv("ZEROS3_1574_FIXTURES"), "count-4096.zip")}} {
		raw, e := os.ReadFile(fixture.path)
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
			t.Fatal("actual native ZIP", fixture.name, e)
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
		var observed, lower, backingBytes, segBytes, unitHeaders, rawBytes, skelBytes, unitBytes, indexBytes int64
		zipChargeObserve1591 = func(backing int, segs []zipSeg, charge int64) {
			observed = charge
			backingBytes = int64(backing)
			segBytes = int64(cap(segs)) * int64(unsafe.Sizeof(zipSeg{}))
			unitHeaders = 0
			rawBytes, skelBytes, unitBytes, indexBytes = 0, 0, 0, 0
			for _, v := range segs {
				unitHeaders += int64(cap(v.units)) * int64(unsafe.Sizeof([]byte{}))
				rawBytes += int64(len(v.raw))
				skelBytes += int64(len(v.skel))
				indexBytes += int64(len(v.index))
				for _, u := range v.units {
					unitBytes += int64(len(u))
				}
			}
			lower = backingBytes + segBytes + unitHeaders
		}
		for _, mode := range []string{"default", "near-charge"} {
			limit := int64(repReadCacheBytes)
			if mode == "near-charge" {
				limit = max(4*observed+64, int64(1<<20))
			}
			rc := newRepReadCache(limit)
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			src := s.newRepSource(root.Descs, nil)
			body := s.newAuthObjAt(cm)
			env := &repEnv{Src: src, Limits: repProdLimits, Cache: rc, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
				if id != canon.SHA || size != canon.Size {
					return nil, fmt.Errorf("wrong body")
				}
				return body, nil
			}}
			c, e := env.open(root.Rep)
			if e != nil || c.Rep.Kind != repKindZip {
				t.Fatal("actual native root", e)
			}
			segs, e := zipParse(c)
			if e != nil || len(segs) == 0 || observed <= 0 {
				t.Fatal("actual native cache charge", e)
			}
			n := len(segs)
			segs = nil
			c = nil
			src.close()
			body.close()
			runtime.GC()
			runtime.ReadMemStats(&b)
			rc.mu.Lock()
			_, admitted := rc.derived[root.Rep]
			charge := rc.cost
			rc.mu.Unlock()
			t.Logf("zip1591 fixture=%s mode=%s segments=%d cache_limit=%d cache_charge=%d derived_charge=%d lower_retained=%d table_backing=%d seg_backing=%d unit_headers=%d raw=%d skeleton=%d unit_data=%d index=%d admitted=%v heap_delta=%d", fixture.name, mode, n, limit, charge, observed, lower, backingBytes, segBytes, unitHeaders, rawBytes, skelBytes, unitBytes, indexBytes, admitted, int64(b.HeapAlloc)-int64(a.HeapAlloc))
			runtime.KeepAlive(rc)
		}
		zipChargeObserve1591 = nil
		src := s.newRepSource(root.Descs, nil)
		body := s.newAuthObjAt(cm)
		env := &repEnv{Src: src, Limits: repProdLimits, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
			if id != canon.SHA || size != canon.Size {
				return nil, fmt.Errorf("wrong body")
			}
			return body, nil
		}}
		n, sum, e := env.reconstruct(root.Rep, io.Discard)
		if e != nil || n != int64(len(raw)) || sum != sha256.Sum256(raw) {
			t.Fatal("complete native original", e)
		}
		c, e := env.open(root.Rep)
		if e != nil {
			t.Fatal(e)
		}
		var got bytes.Buffer
		off := int64(len(raw)) / 2
		if e = zipReadRange(c, off, 4096, &got); e != nil || !bytes.Equal(got.Bytes(), raw[off:off+4096]) {
			t.Fatal("exact native range", e)
		}
		src.close()
		body.close()
		if v, e := s.Verify(true); e != nil || !v.OK() {
			t.Fatal("native deep", e, v.Issues)
		}
		s.Close()
		canon.close()
		os.RemoveAll(dir)
	}
}
