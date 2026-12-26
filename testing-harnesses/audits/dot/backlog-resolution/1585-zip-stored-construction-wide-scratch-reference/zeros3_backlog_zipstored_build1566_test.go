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

func fixtureZip1566(t *testing.T, stored int) []byte {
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
	var f io.Writer
	var e error
	parts := 1
	if stored == 80<<20 {
		parts = 2
	}
	for i := 0; i < parts; i++ {
		f, e = w.CreateHeader(&zip.FileHeader{Name: fmt.Sprintf("native-tool-bytes-%d.bin", i), Method: zip.Store})
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.Write(payload[i*len(payload)/parts : (i+1)*len(payload)/parts]); e != nil {
			t.Fatal(e)
		}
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

func TestBacklogZipStoredBuild1566(t *testing.T) {
	for _, width := range []int{72 << 20, 80 << 20} {
		for _, step := range []int64{4 << 20, 16 << 20, 16 << 20, 4 << 20} {
			zipStoredChunk1566 = step
			zipStoredCalls1566 = 0
			zipStoredBytes1566 = 0
			raw := fixtureZip1566(t, width)
			rootDir := t.TempDir()
			s, e := OpenStore(rootDir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			if _, e = s.PutObject("b", "archive.zip", raw, "application/zip", nil); e != nil {
				t.Fatal(e)
			}
			_, m, e := s.HeadObject("b", "archive.zip")
			if e != nil {
				t.Fatal(e)
			}
			var a, b runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&a)
			st := time.Now()
			canon := &repCanon{}
			root, _, e := s.repConstructOpt(m, nil, nil, 0, true, nil, canon, false)
			dt := time.Since(st)
			runtime.ReadMemStats(&b)
			if e != nil || canon.File == nil {
				t.Fatal("native construction", width, e)
			}
			h := sha256.New()
			n, e := io.Copy(h, io.NewSectionReader(canon.File, 0, canon.Size))
			if e != nil || n != canon.Size || !bytes.Equal(h.Sum(nil), canon.SHA[:]) {
				t.Fatal("actual exact canonical body", e)
			}
			t.Logf("zip1566 step=%d width=%d native_root=%x canon_sha=%x canon_size=%d ns=%d alloc=%d stored_calls=%d stored_bytes=%d", step, width, root.Rep, canon.SHA, canon.Size, dt.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, zipStoredCalls1566, zipStoredBytes1566)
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
			s, e = OpenStore(rootDir)
			if e != nil {
				t.Fatal(e)
			}
			src := s.newRepSource(root.Descs, nil)
			plain := s.newAuthObjAt(cm)
			env := &repEnv{Src: src, Limits: repProdLimits, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
				if id != canon.SHA || size != canon.Size {
					return nil, fmt.Errorf("different canonical body")
				}
				return plain, nil
			}}
			c, e := env.open(root.Rep)
			if e != nil || c.Rep.Kind != repKindZip {
				t.Fatal("native actual ZIP", e)
			}
			segs, e := zipParse(c)
			if e != nil {
				t.Fatal(e)
			}
			var storedBytes int64
			expectedCount := 1
			if width == 80<<20 {
				expectedCount = 2
			}
			storedCount := 0
			for _, z := range segs {
				if z.kind == zipSegStored {
					storedBytes += z.outLen
					storedCount++
					if z.outLen != int64(width/expectedCount) {
						t.Fatal("actual individual stored geometry", z.outLen)
					}
				}
			}
			if storedCount != expectedCount || storedBytes != int64(width) {
				t.Fatal("two exact native stored segments", storedCount, storedBytes)
			}
			n, sum, e := env.reconstruct(root.Rep, io.Discard)
			if e != nil || n != int64(len(raw)) || sum != sha256.Sum256(raw) {
				t.Fatal("complete original ZIP proof", e)
			}
			src.close()
			plain.close()
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("deep", e, v.Issues)
			}
			s.Close()
			canon.close()
			os.RemoveAll(rootDir)
		}
	}
}
