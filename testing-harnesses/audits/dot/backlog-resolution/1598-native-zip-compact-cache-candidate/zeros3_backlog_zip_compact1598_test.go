package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"unsafe"
)

func sameZIP1598(a, b zipSeg) bool {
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
func makeMixedZIP1598(t *testing.T, raw []byte) ([]byte, int64) {
	r, e := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if e != nil {
		t.Fatal(e)
	}
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, f := range r.File {
		if e = w.Copy(f); e != nil {
			t.Fatal(e)
		}
	}
	p, e := os.ReadFile("/tmp/zs-base199/zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	f, e := w.Create("owner-source.go")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.Write(p[:1<<20]); e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	out := buf.Bytes()
	rr, e := zip.NewReader(bytes.NewReader(out), int64(len(out)))
	if e != nil {
		t.Fatal(e)
	}
	z := rr.File[len(rr.File)-1]
	off, e := z.DataOffset()
	if e != nil || z.CompressedSize64 < 8192 {
		t.Fatal("mixed deflate geometry", e)
	}
	return out, off + int64(z.CompressedSize64)/2
}
func TestBacklogZipCompact1598(t *testing.T) {
	fixtures := []struct {
		label, path, root string
		limit             int64
		compact           bool
	}{{"mixed4096", filepath.Join(os.Getenv("ZEROS3_1574_FIXTURES"), "count-4096.zip"), "", 5 << 20, true}}
	if os.Getenv("ZEROS3_1598_RACE") == "" {
		fixtures = append(fixtures, struct {
			label, path, root string
			limit             int64
			compact           bool
		}{"65534", filepath.Join(os.Getenv("ZEROS3_1567_FIXTURES"), "count-65534.zip"), "f0a2058b8ef11a5c0b1655cabac562db03b307c693a127547bff9d09940a8af4", repReadCacheBytes, true}, struct {
			label, path, root string
			limit             int64
			compact           bool
		}{"deflate-heavy", filepath.Join(os.Getenv("ZEROS3_1591_FIXTURES"), "deflate-heavy.zip"), "", repReadCacheBytes, false})
	}
	for _, f := range fixtures {
		raw, e := os.ReadFile(f.path)
		if e != nil {
			t.Fatal(e)
		}
		var extraOffset int64 = -1
		if f.label == "mixed4096" {
			raw, extraOffset = makeMixedZIP1598(t, raw)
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
		if e != nil {
			t.Fatal(e)
		}
		stock, e := zipParse(c)
		if e != nil {
			t.Fatal(e)
		}
		n, sum, e := env.reconstruct(root.Rep, io.Discard)
		if e != nil || n != int64(len(raw)) || sum != sha256.Sum256(raw) {
			t.Fatal("exact native original", e)
		}
		src.close()
		body.close()
		rc := newRepReadCache(f.limit)
		rnd := rand.New(rand.NewPCG(1598, 199))
		offsets := []int64{0, int64(len(raw)) - 4096}
		if extraOffset >= 0 {
			offsets = append(offsets, extraOffset)
		}
		for i := 0; i < 8; i++ {
			offsets = append(offsets, rnd.Int64N(int64(len(raw))-4096))
		}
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
			start := time.Now()
			e = zipReadRange(c, off, 4096, &got)
			dt := time.Since(start)
			runtime.ReadMemStats(&b)
			if e != nil || !bytes.Equal(got.Bytes(), raw[off:off+4096]) {
				t.Fatal("exact native selected range", f.label, i, e)
			}
			rc.mu.Lock()
			entry, admitted := rc.derived[root.Rep]
			rc.mu.Unlock()
			z, isCompact := entry.v.(*zipCompactTable)
			if !admitted || isCompact != f.compact {
				t.Fatal("native expected compact admission", f.label, entry.cost, admitted, isCompact)
			}
			if i == 0 && isCompact {
				for k, seg := range z.segments(0, len(z.rows)) {
					if !sameZIP1598(stock[k], seg) {
						t.Fatal("all projected fields", k)
					}
				}
				charge := int64(z.backing) + int64(cap(z.rows))*int64(unsafe.Sizeof(zipCompactRow{})) + int64(cap(z.raw))*int64(unsafe.Sizeof([]byte{})) + int64(cap(z.def))*int64(unsafe.Sizeof(zipCompactDef{}))
				for _, d := range z.def {
					charge += int64(cap(d.units)) * int64(unsafe.Sizeof([]byte{}))
				}
				if entry.cost < charge {
					t.Fatal("retained lower bound", entry.cost, charge)
				}
			}
			t.Logf("zip1598 label=%s read=%d compact=%v derived_charge=%d component_chunks=%d component_stored=%d alloc=%d ns=%d", f.label, i, isCompact, entry.cost, src.stats.Chunks, src.stats.StoredBytes, b.TotalAlloc-a.TotalAlloc, dt.Nanoseconds())
			src.close()
			body.close()
		}
		// Warm full decoder reuses the compact table but preserves all original segment ordinals and bytes.
		src, body, env = makeEnv(rc)
		n, sum, e = env.reconstruct(root.Rep, io.Discard)
		if e != nil || n != int64(len(raw)) || sum != sha256.Sum256(raw) {
			t.Fatal("warm full native original", e)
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
