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

func TestBacklogZipSingleton1584(t *testing.T) {

	tool, e := os.ReadFile(filepath.Join(runtime.GOROOT(), "bin", "go"))
	if e != nil {
		t.Fatal(e)
	}
	widths := []int{4 << 20, 24 << 20, 72 << 20}
	reps := 3
	if os.Getenv("ZEROS3_1584_RACE") == "1" {
		widths = []int{4 << 20, 17 << 20}
		reps = 1
	}
	for _, width := range widths {
		data := make([]byte, width)
		for at := 0; at < len(data); {
			at += copy(data[at:], tool)
		}
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		add := func(name string, p []byte) {
			f, e := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
			if e != nil {
				t.Fatal(e)
			}
			if _, e = f.Write(p); e != nil {
				t.Fatal(e)
			}
		}
		for i := 0; i < 6; i++ {
			add(fmt.Sprintf("prefix-%d", i), tool[i*4096:(i+1)*4096])
		}
		add("large-tool-derived", data)
		for i := 0; i < 6; i++ {
			add(fmt.Sprintf("suffix-%d", i), tool[(6+i)*4096:(7+i)*4096])
		}
		if e = z.Close(); e != nil {
			t.Fatal(e)
		}
		raw := b.Bytes()
		dir := t.TempDir()
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		if _, e = s.PutObject("b", "zip", raw, "application/zip", nil); e != nil {
			t.Fatal(e)
		}
		_, m, e := s.HeadObject("b", "zip")
		if e != nil {
			t.Fatal(e)
		}
		canon := &repCanon{}
		root, _, e := s.repConstructOpt(m, nil, nil, 0, true, nil, canon, false)
		if e != nil || canon.File == nil {
			t.Fatal("actual canonical", e)
		}
		for rep := 0; rep < reps; rep++ {
			mode := 2
			src := s.newRepSource(root.Descs, nil)
			env := &repEnv{Src: src, Limits: repProdLimits, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
				if id != canon.SHA || size != canon.Size {
					return nil, fmt.Errorf("wrong canonical")
				}
				return canon.File, nil
			}}
			c, e := env.open(root.Rep)
			if e != nil || c.Rep.Kind != repKindZip {
				t.Fatal("native ZIP root", e)
			}
			segs, e := zipParse(c)
			if e != nil || len(segs) < 8 {
				t.Fatal("parallel actual native geometry", len(segs), e)
			}
			h := sha256.New()
			runtime.GC()
			var a, x runtime.MemStats
			runtime.ReadMemStats(&a)
			st := time.Now()
			n, sum, e := env.reconstruct(root.Rep, h)
			dt := time.Since(st)
			runtime.ReadMemStats(&x)
			if e != nil || n != int64(len(raw)) || sum != sha256.Sum256(raw) {
				t.Fatal("exact full original", e)
			}
			t.Logf("zip1570 native width=%d mode=%d rep=%d segments=%d allocated=%d wall_ns=%d", width, mode, rep, len(segs), x.TotalAlloc-a.TotalAlloc, dt.Nanoseconds())
			// Exact selected partial beginning at archive byte zero spans the small
			// prefixes and two-thirds of the actual wide stored member.
			var large zipSeg
			for _, v := range segs {
				if v.kind == zipSegStored && v.outLen == int64(width) {
					large = v
					break
				}
			}
			if large.outLen == 0 {
				t.Fatal("missing actual member")
			}
			end := large.out + int64(width)*2/3
			h = sha256.New()
			runtime.GC()
			runtime.ReadMemStats(&a)
			st = time.Now()
			e = zipReadRange(c, 0, end, h)
			dt = time.Since(st)
			runtime.ReadMemStats(&x)
			expect := sha256.Sum256(raw[:end])
			if e != nil || !bytes.Equal(h.Sum(nil), expect[:]) {
				t.Fatal("exact partial", e)
			}
			t.Logf("zip1575 partial width=%d mode=%d rep=%d bytes=%d alloc=%d wall_ns=%d", width, mode, rep, end, x.TotalAlloc-a.TotalAlloc, dt.Nanoseconds())

			src.close()
		}
		v, e := s.Verify(true)
		if e != nil || !v.OK() {
			t.Fatal("deep", e, v.Issues)
		}
		s.Close()
		canon.close()
		os.RemoveAll(dir)
	}
}
