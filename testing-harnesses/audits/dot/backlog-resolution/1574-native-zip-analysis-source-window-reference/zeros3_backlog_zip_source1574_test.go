package main

import (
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

func TestBacklogZipSource1574(t *testing.T) {
	defer func() { zipSourceWindow1574 = 0 }()
	for _, n := range []int{127, 4096, 65534} {
		dir := os.Getenv("ZEROS3_1574_FIXTURES")
		if n == 65534 {
			dir = os.Getenv("ZEROS3_1567_FIXTURES")
		}
		raw, e := os.ReadFile(filepath.Join(dir, fmt.Sprintf("count-%d.zip", n)))
		if e != nil {
			t.Fatal(e)
		}
		rootDir := t.TempDir()
		s, e := OpenStore(rootDir)
		if e != nil {
			t.Fatal(e)
		}
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		if _, e = s.PutObject("b", "original", raw, "application/zip", nil); e != nil {
			t.Fatal(e)
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		var rootID, canonID [32]byte
		modes := []int64{0, 256 << 10, 1 << 20, 1 << 20, 256 << 10, 0}
		if n == 65534 {
			modes = []int64{0, 256 << 10, 1 << 20}
		}
		for _, step := range modes {
			clone := filepath.Join(t.TempDir(), "copy")
			if e = os.CopyFS(clone, os.DirFS(rootDir)); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(clone)
			if e != nil {
				t.Fatal(e)
			}
			_, m, e := s.HeadObject("b", "original")
			if e != nil {
				t.Fatal(e)
			}
			zipSourceWindow1574 = step
			zipSourceCalls1574, zipSourceBytes1574 = 0, 0
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			canon := &repCanon{}
			root, _, e := s.repConstructOpt(m, nil, nil, 0, true, nil, canon, false)
			wall := time.Since(start)
			runtime.ReadMemStats(&b)
			if e != nil || canon.File == nil || zipSourceCalls1574 == 0 {
				t.Fatal("actual native ZIP construction", n, step, e)
			}
			if rootID == ([32]byte{}) {
				rootID = root.Rep
				canonID = canon.SHA
			}
			if root.Rep != rootID || canon.SHA != canonID {
				t.Fatal("exact root/canonical identity", n, step)
			}
			t.Logf("zip1574 phase=construct entries=%d window=%d calls=%d backing_bytes=%d ns=%d alloc=%d root=%x canon=%x", n, step, zipSourceCalls1574, zipSourceBytes1574, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, root.Rep, canon.SHA)
			zipSourceCalls1574, zipSourceBytes1574 = 0, 0
			runtime.GC()
			runtime.ReadMemStats(&a)
			start = time.Now()
			rebuilt, e := s.canonInflate(m, canon.SHA, canon.Size, canon.zip)
			wall = time.Since(start)
			runtime.ReadMemStats(&b)
			if e != nil {
				t.Fatal("exact cache reconstruction", e)
			}
			rebuilt.close()
			t.Logf("zip1574 phase=canonical-rebuild entries=%d window=%d calls=%d backing_bytes=%d ns=%d alloc=%d", n, step, zipSourceCalls1574, zipSourceBytes1574, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
			src := s.newRepSource(root.Descs, nil)
			env := &repEnv{Src: src, Limits: repProdLimits, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
				if id != canon.SHA || size != canon.Size {
					return nil, fmt.Errorf("wrong canonical body")
				}
				return canon.File, nil
			}}
			got, sum, e := env.reconstruct(root.Rep, io.Discard)
			if e != nil || got != int64(len(raw)) || sum != sha256.Sum256(raw) {
				t.Fatal("exact original native archive", n, step, e)
			}
			src.close()
			canon.close()
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("deep", e, v.Issues)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			os.RemoveAll(clone)
		}
		os.RemoveAll(rootDir)
	}
}
