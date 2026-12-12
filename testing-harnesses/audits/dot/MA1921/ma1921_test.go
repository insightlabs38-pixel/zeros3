//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma1921OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma1921CPU(t *testing.T) int64 {
	var r syscall.Rusage
	ma1921OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1921PhysicalSparseSketchHoldout(t *testing.T) {
	defer func() { ma1921Mode = 0 }()
	base, e := os.ReadFile(os.Getenv("MA1921_CORPUS"))
	ma1921OK(t, e)
	for _, shape := range []struct {
		name     string
		n, width int
	}{
		{"authentic", 8, 2300 << 10}, {"true-zero-extents", 8, 2300 << 10}, {"prefix-only", 8, 2300 << 10},
	} {
		t.Run(shape.name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			ma1921OK(t, e)
			defer s.Close()
			ma1921OK(t, s.CreateBucket("b"))
			s.setRepMode(repModeOff)
			for i := range shape.n {
				off := (i * 439391) % (len(base) - shape.width)
				b := bytes.Clone(base[off : off+shape.width])
				switch shape.name {
				case "true-zero-extents":
					clear(b[:len(b)-(64<<10)])
				case "prefix-only":
					for at := 0; at < len(b); at += 1 << 20 {
						clear(b[at:min(len(b), at+2048)])
					}
				}
				binary.LittleEndian.PutUint64(b[len(b)-8:], uint64(i))
				_, e := s.PutObject("b", fmt.Sprintf("f-%06d", i), b, "application/octet-stream", nil)
				ma1921OK(t, e)
			}
			// Keep the normal PUT-generated object/chunk layout, including shared
			// zero extents; do not add per-record salts or require a codec here.
			fence, snap, e := s.authSimilarityFence()
			ma1921OK(t, e)
			fence.Generation = 79004
			roots, e := s.authSimilarityRoots(snap)
			ma1921OK(t, e)
			var want []byte
			for rep := range 4 {
				for step := range 2 {
					mode := ((rep + step) % 2) * 3
					ma1921Mode = mode
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu := ma1921CPU(t)
					start := time.Now()
					got, e := s.writeAuthSimilarityStage(fence, roots, nil, nil, false)
					ma1921OK(t, e)
					wall := time.Since(start).Nanoseconds()
					cpu = ma1921CPU(t) - cpu
					runtime.ReadMemStats(&b)
					if int(got.Objects) != shape.n || len(got.Runs) == 0 || got.Generation != fence.Generation {
						t.Fatal("stage did not represent full cohort", got)
					}
					for i, r := range got.Runs {
						path := filepath.Join(got.Directory, r.Name)
						f, e := os.Open(path)
						ma1921OK(t, e)
						st, e := f.Stat()
						ma1921OK(t, e)
						proof, e := openAuthSimilarityRun(f, st.Size())
						ma1921OK(t, e)
						ma1921OK(t, f.Close())
						if fmt.Sprintf("%x", proof.digest) != r.SHA256 {
							t.Fatal("run wire digest changed")
						}
						got.Runs[i].Name = ""
					}
					stage := got.Directory
					c, e := os.ReadFile(filepath.Join(stage, "catalog.zsc"))
					ma1921OK(t, e)
					if fmt.Sprintf("%x", sha256.Sum256(c)) != got.CatalogSHA {
						t.Fatal("catalog wire digest changed")
					}
					got.Directory = ""
					v, e := json.Marshal(got)
					ma1921OK(t, e)
					if want == nil {
						want = v
					} else if !bytes.Equal(v, want) {
						t.Fatal("stage catalog or run changed")
					}
					if filepath.Dir(stage) != filepath.Join(s.root, "similarity-index") {
						t.Fatal("unexpected stage directory")
					}
					ma1921OK(t, os.RemoveAll(stage))
					t.Logf("MA1921 row shape=%s mode=%d rep=%d objects=%d runs=%d alloc=%d cpu_ns=%d wall_ns=%d", shape.name, mode, rep, got.Objects, len(got.Runs), b.TotalAlloc-a.TotalAlloc, cpu, wall)
				}
			}
		})
	}
}
