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
func TestBacklogZipOpaqueRange1590(t *testing.T) {
	for _, method := range []int{12} {
		for _, rev := range []int{17} {
			name := "llvm-17-19-bzip2.zip"
			_ = rev
			raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_1590_FIXTURES"), name))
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
				if os.Getenv("ZEROS3_1590_ARM") != "stock" {
					t.Fatal("actual native root", e)
				}
				t.Logf("zip1590 stock structured construction declined: %v; actual ordinary exact fallback", e)
				for i := 0; i < 4; i++ {
					at := off + (int64(i)*7919+length/4)%(length-4096)
					rd := s.openObjectReader(m, byteRange{start: at, end: at + 4095})
					p, e := io.ReadAll(&objectReaderIO{rd: rd})
					rd.close()
					if e != nil || !bytes.Equal(p, raw[at:at+4096]) {
						t.Fatal("ordinary exact selected fallback", e)
					}
				}
				_, p, e := s.GetObject("b", "original")
				if e != nil || !bytes.Equal(p, raw) {
					t.Fatal("ordinary complete original fallback", e)
				}
				if v, e := s.Verify(true); e != nil || !v.OK() {
					t.Fatal("deep fallback", e, v.Issues)
				}
				canon.close()
				s.Close()
				os.RemoveAll(dir)
				continue
			}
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
					stats := src.stats
					t.Logf("zip1590 arm=%s name=%s cycle=%s rep=%d logical=4096 component_chunks=%d component_stored=%d component_logical=%d body_calls=%d body_bytes=%d allocated=%d wall_ns=%d", os.Getenv("ZEROS3_1590_ARM"), name, cycle, i, stats.Chunks, stats.StoredBytes, stats.LogicalBytes, co.calls, co.bytes, b.TotalAlloc-a.TotalAlloc, dt.Nanoseconds())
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
}
