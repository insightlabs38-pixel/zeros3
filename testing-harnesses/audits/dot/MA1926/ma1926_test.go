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
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma1926OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma1926CPU(t *testing.T) int64 {
	var r syscall.Rusage
	ma1926OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1926ZeroSpanStageExact(t *testing.T) {

	base, e := os.ReadFile(os.Getenv("MA1926_CORPUS"))
	ma1926OK(t, e)
	for _, shape := range []struct {
		name     string
		n, width int
	}{
		{"authentic", 8, 2300 << 10}, {"true-zero-extents", 8, 2300 << 10}, {"prefix-only", 8, 2300 << 10},
	} {
		t.Run(shape.name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			ma1926OK(t, e)
			defer s.Close()
			ma1926OK(t, s.CreateBucket("b"))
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
				ma1926OK(t, e)
			}
			// Keep the normal PUT-generated object/chunk layout, including shared
			// zero extents; do not add per-record salts or require a codec here.
			fence, snap, e := s.authSimilarityFence()
			ma1926OK(t, e)
			fence.Generation = 79004
			roots, e := s.authSimilarityRoots(snap)
			ma1926OK(t, e)
			var want []byte
			for rep := range 1 {
				for step := range 1 {
					mode := [...]int{0, 3, 4}[(rep+step)%3]

					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu := ma1926CPU(t)
					start := time.Now()
					got, e := s.writeAuthSimilarityStage(fence, roots, nil, nil, false)
					ma1926OK(t, e)
					wall := time.Since(start).Nanoseconds()
					cpu = ma1926CPU(t) - cpu
					runtime.ReadMemStats(&b)
					if int(got.Objects) != shape.n || len(got.Runs) == 0 || got.Generation != fence.Generation {
						t.Fatal("stage did not represent full cohort", got)
					}
					for i, r := range got.Runs {
						path := filepath.Join(got.Directory, r.Name)
						f, e := os.Open(path)
						ma1926OK(t, e)
						st, e := f.Stat()
						ma1926OK(t, e)
						proof, e := openAuthSimilarityRun(f, st.Size())
						ma1926OK(t, e)
						ma1926OK(t, f.Close())
						if fmt.Sprintf("%x", proof.digest) != r.SHA256 {
							t.Fatal("run wire digest changed")
						}
						got.Runs[i].Name = ""
					}
					stage := got.Directory
					c, e := os.ReadFile(filepath.Join(stage, "catalog.zsc"))
					ma1926OK(t, e)
					if fmt.Sprintf("%x", sha256.Sum256(c)) != got.CatalogSHA {
						t.Fatal("catalog wire digest changed")
					}
					got.Directory = ""
					v, e := json.Marshal(got)
					ma1926OK(t, e)
					if want == nil {
						want = v
					} else if !bytes.Equal(v, want) {
						t.Fatal("stage catalog or run changed")
					}
					if filepath.Dir(stage) != filepath.Join(s.root, "similarity-index") {
						t.Fatal("unexpected stage directory")
					}
					ma1926OK(t, os.RemoveAll(stage))
					t.Logf("MA1926 row shape=%s mode=%d rep=%d objects=%d runs=%d alloc=%d cpu_ns=%d wall_ns=%d", shape.name, mode, rep, got.Objects, len(got.Runs), b.TotalAlloc-a.TotalAlloc, cpu, wall)
				}
			}
		})
	}
}

type ma1926Short struct {
	source *bytes.Reader
	cap    int
}

func (r ma1926Short) ReadAt(p []byte, off int64) (int, error) {
	return r.source.ReadAt(p[:min(len(p), r.cap)], off)
}
func TestMA1926ZeroSpanShortReadBoundaries(t *testing.T) {
	for _, n := range []int{0, 15, 16, 17, 4095, 4096, 4097, (1 << 20) + 17, (2 << 20) + 11} {
		for _, shape := range []string{"zero", "punctured", "varied-tail"} {
			data := make([]byte, n)
			if n > 257 && shape != "zero" {
				// This byte is not at any of the shortcut's sample positions.
				data[257] = 7
			}
			if n > 16 && shape == "varied-tail" {
				for i := max(0, n-41); i < n; i++ {
					data[i] = byte(i)
				}
			}
			expected := authFeatures(data, 16)
			reader := &authSimilaritySketchReader{src: bytes.NewReader(data), hash: sha256.New()}
			got, e := authSketchAt(reader, int64(n), 16)
			ma1926OK(t, e)
			wantHash := sha256.Sum256(data)
			if !slices.Equal(expected, got) || reader.off != int64(n) || [32]byte(reader.hash.Sum(nil)) != wantHash {
				t.Fatalf("stream or sketch changed at n=%d/%s", n, shape)
			}
			for _, cap := range []int{15, 16, 17, 4095, 4096, 4097, 65519} {
				part := data
				if cap < 4095 {
					part = part[:min(len(part), 20<<10)]
				}
				got, e := authSketchAt(ma1926Short{source: bytes.NewReader(part), cap: cap}, int64(len(part)), 16)
				ma1926OK(t, e)
				if !slices.Equal(got, authFeatures(part, 16)) {
					t.Fatal("partial cover changed", n, shape, cap)
				}
			}
		}
	}
}
