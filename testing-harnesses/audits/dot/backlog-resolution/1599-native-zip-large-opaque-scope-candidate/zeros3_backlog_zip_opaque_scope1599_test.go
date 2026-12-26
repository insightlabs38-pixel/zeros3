package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type bodyCount1581 struct {
	r            io.ReaderAt
	calls, bytes int64
}

func (b *bodyCount1581) ReadAt(p []byte, off int64) (int, error) {
	n, e := b.r.ReadAt(p, off)
	b.calls++
	b.bytes += int64(n)
	return n, e
}
func TestBacklogZipOpaqueScope1599(t *testing.T) {
	cases := []struct {
		name, dir, root string
		method          int
		large           bool
	}{{"method-12-191.zip", os.Getenv("ZEROS3_1563_FIXTURES"), "9e8bcfb507559399dcbf032c9528ba2124ed049d3f4d681a64a99dfd99c72f84", 12, false}, {"method-14-195.zip", os.Getenv("ZEROS3_1563_FIXTURES"), "f3d8aa8902932ee337055ef5e80e0e543e20127f1880db3289449a04581771cf", 14, false}}
	if os.Getenv("ZEROS3_1599_RACE") == "" {
		cases = append(cases, struct {
			name, dir, root string
			method          int
			large           bool
		}{"llvm-17-19-bzip2.zip", os.Getenv("ZEROS3_1590_FIXTURES"), "", 12, true})
	}
	for _, fx := range cases {
		name, method := fx.name, fx.method
		raw, e := os.ReadFile(filepath.Join(fx.dir, name))
		if e != nil {
			t.Fatal(e)
		}
		entries, _, e := zipEntries(bytes.NewReader(raw), int64(len(raw)))
		if e != nil {
			t.Fatal(e)
		}
		var off, length int64
		for _, x := range entries {
			if x.method == int64(method) {
				off = x.lh + 30 + int64(binary.LittleEndian.Uint16(raw[x.lh+26:])) + int64(binary.LittleEndian.Uint16(raw[x.lh+28:]))
				length = x.csize
				break
			}
		}
		if length < 1<<20 {
			t.Fatal("actual opaque compressed payload", length)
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
			t.Fatal("native root", e)
		}
		if fx.root != "" && fmt.Sprintf("%x", root.Rep) != fx.root {
			t.Fatal("unchanged small original root", fx.name, fmt.Sprintf("%x", root.Rep))
		}
		t.Logf("zip1599 fixture=%s large=%v root=%x canon=%x", fx.name, fx.large, root.Rep, canon.SHA)
		done := s.beginOp()
		ing, e := s.ingestStream(io.NewSectionReader(canon.File, 0, canon.Size), true, ingestOptions{size: canon.Size, overlapFlush: true})
		if e == nil && (ing.size != canon.Size || ing.objSHA256 != canon.SHA) {
			e = fmt.Errorf("canonical exact digest")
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
		for _, cycle := range []string{"cold", "warm"} {
			var cache *repReadCache
			if cycle == "warm" {
				cache = newRepReadCache(repReadCacheBytes)
			}
			for i := 0; i < 4; i++ {
				src := s.newRepSource(root.Descs, nil)
				body := s.newAuthObjAt(cm)
				co := &bodyCount1581{r: body}
				env := &repEnv{Src: src, Limits: repProdLimits, Cache: cache, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
					if id != canon.SHA || size != canon.Size {
						return nil, fmt.Errorf("wrong canonical body")
					}
					return co, nil
				}}
				startOff := off + (int64(i)*7919+length/4)%(length-4096)
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				st := time.Now()
				c, e := env.open(root.Rep)
				if e != nil || c.Rep.Kind != repKindZip {
					t.Fatal("native ZIP", e)
				}
				var got bytes.Buffer
				e = zipReadRange(c, startOff, 4096, &got)
				dt := time.Since(st)
				runtime.ReadMemStats(&b)
				if e != nil || !bytes.Equal(got.Bytes(), raw[startOff:startOff+4096]) {
					t.Fatal("exact original opaque selected bytes", e)
				}
				if fx.large && (co.bytes != 4096 || src.stats.LogicalBytes > 1<<20) || !fx.large && co.bytes != 0 {
					t.Fatal("exact scope geometry", fx.name, co.bytes, src.stats.LogicalBytes)
				}
				stats := src.stats
				t.Logf("zip1599 arm=%s name=%s cycle=%s rep=%d logical=4096 component_chunks=%d component_stored=%d component_logical=%d body_calls=%d body_bytes=%d allocated=%d wall_ns=%d", "scoped", name, cycle, i, stats.Chunks, stats.StoredBytes, stats.LogicalBytes, co.calls, co.bytes, b.TotalAlloc-a.TotalAlloc, dt.Nanoseconds())
				src.close()
				body.close()
			}
		}
		src := s.newRepSource(root.Descs, nil)
		body := s.newAuthObjAt(cm)
		env := &repEnv{Src: src, Limits: repProdLimits, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
			if id != canon.SHA || size != canon.Size {
				return nil, fmt.Errorf("wrong exact body")
			}
			return body, nil
		}}
		n, h, e := env.reconstruct(root.Rep, io.Discard)
		if e != nil || n != int64(len(raw)) || fmt.Sprintf("%x", h) != m.ObjectSHA256 {
			t.Fatal("exact complete original", e)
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

func TestBacklogZipOpaqueThreshold1599(t *testing.T) {
	const p = repReadCacheBytes / 4
	def := zipEntry{method: 8, csize: 1, usize: 2}
	enc := zipEntry{method: 12, csize: p + 1, flags: 1}
	for _, v := range []struct {
		rows []zipEntry
		yes  bool
	}{{[]zipEntry{def, {method: 12, csize: p}}, false}, {[]zipEntry{def, {method: 12, csize: p + 1}}, true}, {[]zipEntry{def, {method: 12, csize: p / 2}, {method: 14, csize: p/2 + 1}}, true}, {[]zipEntry{{method: 12, csize: p + 1}}, false}, {[]zipEntry{def, enc}, false}, {[]zipEntry{{method: 0, csize: 2, usize: 1}, {method: 12, csize: p + 1}}, false}} {
		if zipLargeOpaque(v.rows) != v.yes {
			t.Fatal("opaque routing threshold", v)
		}
	}
}
