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

// Original exact reference: same authenticated component reads and existing bounds.
func readTableStock1602(c *repCall, n int, maxLen int64) ([]byte, error) {
	var buf []byte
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
		buf = append(buf, b...)
	}
	return buf, nil
}
func TestBacklogOwnedTables1602(t *testing.T) {

	for _, fx := range []struct {
		name, path string
		gz         bool
	}{{"zip-small", filepath.Join(os.Getenv("ZEROS3_1574_FIXTURES"), "count-127.zip"), false}, {"zip-rich", filepath.Join(os.Getenv("ZEROS3_1591_FIXTURES"), "deflate-heavy.zip"), false}, {"gzip-owner", "/tmp/zs-base199/zeros3.go", true}} {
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
		golden, e := readTableStock1602(c, nt, maxLen)
		if e != nil {
			t.Fatal(e)
		}
		sum := sha256.Sum256(golden)
		t.Logf("table1602 fixture=%s kind=%d root=%x canonical=%x members=%d bytes=%d table=%x", fx.name, c.Rep.Kind, root.Rep, canon.SHA, nt, len(golden), sum)
		for _, mode := range []int{0, 1, 1, 0} {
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
					v, e = readTableStock1602(c, nt, maxLen)
				} else {
					v, e = readTable(c, nt, maxLen)
				}
				if e != nil || !bytes.Equal(v, golden) {
					t.Fatal("exact table", mode, e)
				}
				capacity = cap(v)
			}
			elapsed := time.Since(start)
			runtime.ReadMemStats(&b)
			t.Logf("table1602 fixture=%s mode=%d members=%d cap=%d alloc=%d ns=%d", fx.name, mode, nt, capacity, (b.TotalAlloc-a.TotalAlloc)/8, elapsed.Nanoseconds()/8)
		}
		for _, mode := range []int{1} {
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
			t.Logf("table1602 full fixture=%s mode=%d alloc=%d ns=%d", fx.name, mode, b.TotalAlloc-a.TotalAlloc, elapsed.Nanoseconds())
		}
		src.close()
		body.close()
		s.Close()
		canon.close()
		os.RemoveAll(dir)
	}
}

// Source object bytes are deliberately distinct from the returned owned
// allocation. Compare exact error ordering and nil/empty shape.
type tableSource1602 map[[32]byte][]byte

func (m tableSource1602) Size(id [32]byte) (int64, error) {
	b, ok := m[id]
	if !ok {
		return 0, fmt.Errorf("missing source")
	}
	return int64(len(b)), nil
}
func (m tableSource1602) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	b, ok := m[id]
	if !ok || off < 0 || off > int64(len(b)) {
		return 0, io.EOF
	}
	n := copy(p, b[off:])
	if n != len(p) {
		return n, io.EOF
	}
	return n, nil
}
func TestBacklogOwnedTableBounds1602(t *testing.T) {
	first := []byte("first verified member")
	second := []byte("second verified member")
	empty := []byte{}
	a, b, z := sha256.Sum256(first), sha256.Sum256(second), sha256.Sum256(empty)
	bad := [32]byte{1}
	src := tableSource1602{a: first, b: second, z: empty, bad: first}
	for _, v := range []struct {
		members []repMember
		max     int64
	}{{nil, 100}, {[]repMember{{Role: repStored, SHA: z, Size: 0}}, 100}, {[]repMember{{Role: repStored, SHA: a, Size: int64(len(first))}}, 100}, {[]repMember{{Role: repStored, SHA: a, Size: int64(len(first))}, {Role: repStored, SHA: b, Size: int64(len(second))}}, 100}, {[]repMember{{Role: repStored, SHA: a, Size: int64(len(first))}}, 2}, {[]repMember{{Role: repStored, SHA: bad, Size: int64(len(first))}}, 100}, {[]repMember{{Role: repStored, SHA: a, Size: 1}}, 100}, {[]repMember{{Role: repBody, SHA: a, Size: int64(len(first))}}, 100}, {[]repMember{{Role: repStored, SHA: z, Size: 0}, {Role: repStored, SHA: a, Size: int64(len(first))}}, 100}} {
		x := &repCall{Rep: &repObject{Members: v.members}, env: &repEnv{Src: src, Limits: repProdLimits}}
		want, e := readTableStock1602(x, len(v.members), v.max)
		x.declared = nil
		got, f := readTable(x, len(v.members), v.max)
		if fmt.Sprint(e) != fmt.Sprint(f) || !bytes.Equal(got, want) || (got == nil) != (want == nil) {
			t.Fatal("exact table result", v, e, f)
		}
		if len(got) > 0 {
			got[0] ^= 0xff
			if sha256.Sum256(src[a]) != a || sha256.Sum256(src[b]) != b {
				t.Fatal("source alias")
			}
		}
	}
}
