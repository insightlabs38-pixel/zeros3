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

func TestBacklogZipSingleton1570(t *testing.T) {
	defer func() { zipDirectSingleton1570 = false }()
	tool, e := os.ReadFile(filepath.Join(runtime.GOROOT(), "bin", "go"))
	if e != nil {
		t.Fatal(e)
	}
	for _, width := range []int{24 << 20, 48 << 20} {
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
		for rep := 0; rep < 4; rep++ {
			zipDirectSingleton1570 = (rep == 1 || rep == 2)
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
			t.Logf("zip1570 native width=%d direct=%v rep=%d segments=%d allocated=%d wall_ns=%d", width, zipDirectSingleton1570, rep, len(segs), x.TotalAlloc-a.TotalAlloc, dt.Nanoseconds())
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
