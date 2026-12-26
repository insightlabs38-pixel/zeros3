package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type countedZip1564 struct {
	r            io.ReaderAt
	calls, bytes int64
}

func (c *countedZip1564) ReadAt(b []byte, o int64) (int, error) {
	n, e := c.r.ReadAt(b, o)
	c.calls++
	c.bytes += int64(n)
	return n, e
}
func stockStored1564(plain io.ReaderAt, s *zipSeg, lo, hi int64, w io.Writer) error {
	buf := make([]byte, hi-lo)
	if k, _ := plain.ReadAt(buf, s.plain+lo); int64(k) != hi-lo {
		return fmt.Errorf("%w: zip plaintext short at %d", errRepShort, s.plain+lo)
	}
	_, e := w.Write(buf)
	return e
}
func fixtureZip1564(t *testing.T, stored int) []byte {
	// Actual complete tool bytes concatenated into one large stored payload, with authentic Go source deflated alongside.
	toolnames := []string{filepath.Join(runtime.GOROOT(), "bin", "go"), filepath.Join(runtime.GOROOT(), "bin", "gofmt"), filepath.Join(runtime.GOROOT(), "pkg", "tool", "linux_amd64", "compile")}
	var src bytes.Buffer
	for _, p := range toolnames {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		src.Write(b)
	}
	if src.Len() == 0 {
		t.Fatal("source")
	}
	payload := make([]byte, stored)
	for n := 0; n < len(payload); {
		n += copy(payload[n:], src.Bytes())
	}
	var z bytes.Buffer
	w := zip.NewWriter(&z)
	f, e := w.CreateHeader(&zip.FileHeader{Name: "native-tool-bytes.bin", Method: zip.Store})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.Write(payload); e != nil {
		t.Fatal(e)
	}
	raw, e := os.ReadFile("/tmp/zs-base195/zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	f, e = w.CreateHeader(&zip.FileHeader{Name: "zeros3.go", Method: zip.Deflate})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.Write(raw); e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	return z.Bytes()
}
func TestBacklogZipStored1564(t *testing.T) {
	successful := 0
	widths := []int{24 << 20, 48 << 20}
	if os.Getenv("ZEROS3_1564_RACE") == "1" {
		widths = []int{17 << 20}
	}
	for _, width := range widths {
		raw := fixtureZip1564(t, width)
		dir := t.TempDir()
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		if _, e = s.PutObject("b", "archive.zip", raw, "application/zip", nil); e != nil {
			t.Fatal(e)
		}
		_, man, e := s.HeadObject("b", "archive.zip")
		if e != nil {
			t.Fatal(e)
		}
		canon := &repCanon{}
		root, _, e := s.repConstructOpt(man, nil, nil, 0, true, nil, canon, false)
		if e != nil || canon.File == nil {
			t.Logf("width=%d native construction declined %v", width, e)
			s.Close()
			continue
		}
		done := s.beginOp()
		ing, e := s.ingestStream(io.NewSectionReader(canon.File, 0, canon.Size), true, ingestOptions{size: canon.Size, overlapFlush: true})
		if e == nil && (ing.size != canon.Size || ing.objSHA256 != canon.SHA) {
			e = fmt.Errorf("canonical exact identity")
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
		open := func() (*storeRepSource, *authObjAt, *repCall, error) {
			src := s.newRepSource(root.Descs, nil)
			plain := s.newAuthObjAt(cm)
			env := &repEnv{Src: src, Limits: repProdLimits, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
				if id != canon.SHA || size != canon.Size {
					return nil, fmt.Errorf("wrong exact body")
				}
				return plain, nil
			}}
			c, e := env.open(root.Rep)
			return src, plain, c, e
		}
		src, plain, c, e := open()
		if e != nil {
			t.Fatal(e)
		}
		if c.Rep.Kind != repKindZip {
			t.Log("native ZIP not selected", c.Rep.Kind)
			src.close()
			plain.close()
			s.Close()
			canon.close()
			continue
		}
		segs, e := zipParse(c)
		if e != nil {
			t.Fatal(e)
		}
		idx := -1
		for i, z := range segs {
			if z.kind == zipSegStored && z.outLen >= int64(width) {
				idx = i
				break
			}
		}
		if idx < 0 {
			t.Fatal("actual large stored native segment unavailable")
		}
		z := segs[idx]
		h := sha256.New()
		size, sum, e := c.env.reconstruct(root.Rep, h)
		if e != nil || size != int64(len(raw)) || sum != sha256.Sum256(raw) {
			t.Fatal("native exact whole archive", e)
		}
		src.close()
		plain.close()
		successful++
		for _, n := range []int64{4096, 1 << 20, int64(width)} {
			lo := int64(0)
			if n < int64(width) {
				lo = int64(width) / 3
			}
			hi := lo + n
			want := sha256.Sum256(raw[z.out+lo : z.out+hi])
			reps := 4
			if os.Getenv("ZEROS3_1564_RACE") == "1" {
				reps = 2
			}
			for rep := 0; rep < reps; rep++ {
				arm := "stock"
				if rep%2 == 1 {
					arm = "candidate"
				}
				src, body, c, e := open()
				if e != nil {
					t.Fatal(e)
				}
				co := &countedZip1564{r: body}
				za := &zipAhead{ra: co, size: canon.Size}
				h := sha256.New()
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				st := time.Now()
				if arm == "stock" {
					e = stockStored1564(za, &z, lo, hi, h)
				} else {
					e = zipWrite(c, idx, &z, za, lo, hi, h)
				}
				dt := time.Since(st)
				runtime.ReadMemStats(&b)
				if e != nil || !bytes.Equal(h.Sum(nil), want[:]) {
					t.Fatal("exact stored range", e)
				}
				t.Logf("stored1564 width=%d range=%d rep=%d arm=%s ns=%d alloc=%d body_calls=%d body_bytes=%d", width, n, rep, arm, dt.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, co.calls, co.bytes)
				src.close()
				body.close()
			}
		}
		v, e := s.Verify(true)
		if e != nil || !v.OK() {
			t.Fatal("deep", e, v.Issues)
		}
		s.Close()
		canon.close()
		os.RemoveAll(dir)
	}
	if successful != len(widths) {
		t.Fatal("missing actual stored native archive controls", successful)
	}
}

type shortStored1564 struct{}

func (shortStored1564) Write(p []byte) (int, error) { return len(p) - 1, nil }
func TestBacklogZipStoredDirect1564(t *testing.T) {
	p := bytes.Repeat([]byte("exact large stored source"), 1<<20)
	z := zipSeg{kind: zipSegStored, plain: 0, outLen: int64(len(p)), plainLen: int64(len(p))}
	h := sha256.New()
	if e := zipWriteLargeStored(bytes.NewReader(p), &z, 0, int64(len(p)), h); e != nil || !bytes.Equal(h.Sum(nil), func() []byte { s := sha256.Sum256(p); return s[:] }()) {
		t.Fatal("exact direct backing", e)
	}
	if e := zipWriteLargeStored(bytes.NewReader(p), &z, 0, int64(len(p)), shortStored1564{}); e != io.ErrShortWrite {
		t.Fatal("short writer contract", e)
	}
}
