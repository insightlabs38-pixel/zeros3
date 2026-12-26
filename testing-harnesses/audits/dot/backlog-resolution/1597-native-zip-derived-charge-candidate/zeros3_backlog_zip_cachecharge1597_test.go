package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"unsafe"
)

func TestBacklogZipCacheCharge1597(t *testing.T) {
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
		src0, body0, env0 := makeEnv(nil)
		c0, e := env0.open(root.Rep)
		if e != nil || c0.Rep.Kind != repKindZip {
			t.Fatal("native root", e)
		}
		nt, _, _, ok := zipRecipeOf(c0.Rep)
		if !ok {
			t.Fatal("native recipe")
		}
		table, e := readTable(c0, int(nt), zipMaxTable+16)
		if e != nil {
			t.Fatal(e)
		}
		segs, e := zipParse(c0)
		if e != nil || len(segs) == 0 {
			t.Fatal(e)
		}
		old := int64(cap(segs)) * 120
		lower := int64(cap(table)) + int64(cap(segs))*int64(unsafe.Sizeof(zipSeg{}))
		for _, v := range segs {
			old += int64(len(v.raw)+len(v.skel)) + 64
			lower += int64(cap(v.units)) * int64(unsafe.Sizeof([]byte{}))
		}
		charge := zipDerivedCharge(cap(table), segs)
		if charge < lower || charge > lower+int64(len(segs))*8+256 {
			t.Fatal("conservative structural cost", charge, lower)
		}
		src0.close()
		body0.close()
		segs = nil
		table = nil
		for _, mode := range []struct {
			name  string
			limit int64
		}{{"default", repReadCacheBytes}, {"old-edge", 4*old + 64}, {"new-edge", 4 * charge}, {"below-new", 4*charge - 1}} {
			rc := newRepReadCache(mode.limit)
			src, body, env := makeEnv(rc)
			c, e := env.open(root.Rep)
			if e != nil {
				t.Fatal(e)
			}
			var rejected int
			segs, e := zipParseRejectedBacking(c, &rejected)
			if e != nil || len(segs) == 0 {
				t.Fatal(e)
			}
			rc.mu.Lock()
			entry, admitted := rc.derived[root.Rep]
			used := rc.cost
			rc.mu.Unlock()
			want := charge <= mode.limit/4
			if admitted != want || admitted && (entry.cost != charge || rejected != 0) || !admitted && rejected == 0 || used > mode.limit {
				t.Fatal("derived admission/charge/rejected backing", mode, admitted, want, entry.cost, charge, rejected, used)
			}
			var got bytes.Buffer
			off := int64(len(raw)) / 2
			if e = zipReadRange(c, off, 4096, &got); e != nil || !bytes.Equal(got.Bytes(), raw[off:off+4096]) {
				t.Fatal("exact selected native range", e)
			}
			t.Logf("zip1597 fixture=%s mode=%s old=%d structural_lower=%d corrected=%d cache_limit=%d admitted=%v rejected_backing=%d", fixture.name, mode.name, old, lower, charge, mode.limit, admitted, rejected)
			src.close()
			body.close()
		}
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
