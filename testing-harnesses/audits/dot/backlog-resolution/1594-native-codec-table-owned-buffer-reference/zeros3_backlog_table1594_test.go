package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// A reference only: same authenticated member read, role and every cumulative size check.
// Mode1 directly retains the first owned component, mode2 presizes from bounded declared geometry.
func readTableReference1594(c *repCall, n int, maxLen int64, mode int) ([]byte, error) {
	var buf []byte
	if mode == 2 && n > 1 && n <= len(c.Rep.Members) {
		var total int64
		ok := true
		for _, m := range c.Rep.Members[:n] {
			if m.Role != repStored || m.Size < 0 || m.Size > min(maxLen, 8<<20)-total {
				ok = false
				break
			}
			total += m.Size
		}
		if ok && total > 0 {
			buf = make([]byte, 0, total)
		}
	}
	for i := 0; i < n; i++ {
		if c.Rep.Members[i].Role != repStored {
			return nil, fmt.Errorf("%w: table member %d is not a stored component", errRepCorrupt, i)
		}
		b, e := c.member(i)
		if e != nil {
			return nil, e
		}
		if int64(len(buf))+int64(len(b)) > maxLen {
			return nil, fmt.Errorf("%w: table over %d bytes", errRepLimit, maxLen)
		}
		if buf == nil && len(b) > 0 {
			buf = b
			continue
		}
		buf = append(buf, b...)
	}
	return buf, nil
}
func TestBacklogOwnedTables1594(t *testing.T) {
	defer func() { tableMode1594 = 0 }()
	for _, fx := range []struct {
		name, path string
		gz         bool
	}{{"zip-small", filepath.Join(os.Getenv("ZEROS3_1574_FIXTURES"), "count-127.zip"), false}, {"zip-rich", filepath.Join(os.Getenv("ZEROS3_1591_FIXTURES"), "deflate-heavy.zip"), false}, {"gzip-owner", "/tmp/zs-base195/zeros3.go", true}} {
		raw, e := os.ReadFile(fx.path)
		if e != nil {
			t.Fatal(e)
		}
		if fx.gz {
			var w bytes.Buffer
			z := gzip.NewWriter(&w)
			if _, e = z.Write(raw); e != nil {
				t.Fatal(e)
			}
			if e = z.Close(); e != nil {
				t.Fatal(e)
			}
			raw = w.Bytes()
		}
		dir := t.TempDir()
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		if _, e = s.PutObject("b", "original", raw, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
		_, m, e := s.HeadObject("b", "original")
		if e != nil {
			t.Fatal(e)
		}
		canon := &repCanon{}
		root, _, e := s.repConstructOpt(m, nil, nil, 0, true, nil, canon, false)
		if e != nil || canon.File == nil {
			t.Fatal("native root", fx.name, e)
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
		src := s.newRepSource(root.Descs, nil)
		body := s.newAuthObjAt(cm)
		env := &repEnv{Src: src, Limits: repProdLimits, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
			if id != canon.SHA || size != canon.Size {
				return nil, fmt.Errorf("wrong body")
			}
			return body, nil
		}}
		c, e := env.open(root.Rep)
		if e != nil {
			t.Fatal(e)
		}
		var nt int
		var maxLen int64
		if !fx.gz && c.Rep.Kind == repKindZip {
			n, _, _, ok := zipRecipeOf(c.Rep)
			if !ok {
				t.Fatal("native zip recipe")
			}
			nt = int(n)
			maxLen = zipMaxTable + 16
		} else if fx.gz && c.Rep.Kind == repKindGzip {
			g, e := gzipRecipe(c.Rep)
			if e != nil {
				t.Fatal(e)
			}
			nt = g.nTable
			maxLen = maxGzTable
		} else {
			t.Fatal("actual selected kind", c.Rep.Kind)
		}
		golden, e := readTableStock1594(c, nt, maxLen)
		if e != nil {
			t.Fatal(e)
		}
		sum := sha256.Sum256(golden)
		t.Logf("table1594 fixture=%s kind=%d root=%x canonical=%x members=%d bytes=%d table=%x", fx.name, c.Rep.Kind, root.Rep, canon.SHA, nt, len(golden), sum)
		for _, mode := range []int{0, 1, 2, 2, 1, 0} {
			var a, b runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&a)
			start := time.Now()
			var capacity int
			for i := 0; i < 8; i++ {
				c.declared = nil
				var v []byte
				var e error
				if mode == 0 {
					v, e = readTableStock1594(c, nt, maxLen)
				} else {
					v, e = readTableReference1594(c, nt, maxLen, mode)
				}
				if e != nil || !bytes.Equal(v, golden) {
					t.Fatal("exact table", mode, e)
				}
				capacity = cap(v)
			}
			elapsed := time.Since(start)
			runtime.ReadMemStats(&b)
			t.Logf("table1594 fixture=%s mode=%d members=%d cap=%d alloc=%d ns=%d", fx.name, mode, nt, capacity, (b.TotalAlloc-a.TotalAlloc)/8, elapsed.Nanoseconds()/8)
		}
		for _, mode := range []int{0, 1, 2} {
			tableMode1594 = mode
			var a, b runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&a)
			start := time.Now()
			n, got, e := env.reconstruct(root.Rep, io.Discard)
			elapsed := time.Since(start)
			runtime.ReadMemStats(&b)
			if e != nil || n != int64(len(raw)) || got != sha256.Sum256(raw) {
				t.Fatal("complete native original", mode, e)
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("native deep", mode, e, v.Issues)
			}
			t.Logf("table1594 full fixture=%s mode=%d alloc=%d ns=%d", fx.name, mode, b.TotalAlloc-a.TotalAlloc, elapsed.Nanoseconds())
		}
		tableMode1594 = 0
		src.close()
		body.close()
		s.Close()
		canon.close()
		os.RemoveAll(dir)
	}
}
