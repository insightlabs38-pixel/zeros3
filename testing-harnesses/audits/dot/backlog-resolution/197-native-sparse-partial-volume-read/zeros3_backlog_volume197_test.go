package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogVolume197Partial(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	const blocks = 2048
	const bs = 4096
	const stride = 4 * bs
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	v, e := s.VolumeCreate(blocks*stride, VolumeGeometry{})
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
	if e != nil {
		t.Fatal(e)
	}
	for i := range blocks {
		if i%13 == 0 {
			from := i * bs % (len(raw) - bs)
			if n, e := w.WriteAt(raw[from:from+bs], int64(i*stride)); e != nil || n != bs {
				t.Fatal(n, e)
			}
		} else if e = w.WriteZeroes(int64(i*stride), bs); e != nil {
			t.Fatal(e)
		}
	}
	v, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	rd, e := s.VolumeOpenReader(v.Volume, v.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	var zero [bs]byte
	for _, n := range []int{64, 512, 1024, 4096} {
		for _, mode := range []string{"hole", "zero", "mixed"} {
			for rep := range 2 {
				t.Run(fmt.Sprintf("%d/%s/%d", n, mode, rep), func(t *testing.T) {
					const count = 16384
					buf := make([]byte, n)
					r := rand.New(rand.NewPCG(uint64(rep), 197))
					var a, b runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&a)
					at := time.Now()
					for range count {
						i := r.IntN(blocks)
						in := 0
						if n < bs {
							in = r.IntN(bs - n + 1)
						}
						base := i * stride
						if mode == "hole" {
							base += bs
						}
						if mode == "zero" && i%13 == 0 {
							i = (i + 1) % blocks
							base = i * stride
						}
						for j := range buf {
							buf[j] = 0xa5
						}
						got, e := rd.ReadAt(buf, int64(base+in))
						if e != nil || got != n {
							t.Fatal(got, e)
						}
						if mode == "hole" || i%13 != 0 {
							if !bytes.Equal(buf, zero[:n]) {
								t.Fatal("zero")
							}
						} else {
							from := i * bs % (len(raw) - bs)
							if !bytes.Equal(buf, raw[from+in:from+in+n]) {
								t.Fatal("data")
							}
						}
					}
					elapsed := time.Since(at)
					runtime.ReadMemStats(&b)
					t.Logf("n=%d mode=%s rep=%d reads=%d wall=%s alloc_bytes=%d allocations=%d", n, mode, rep, count, elapsed, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				})
			}
		}
	}
	rd.Close()
	proof, e := s.Verify(true)
	if e != nil || !proof.OK() {
		t.Fatal(e, proof.Issues)
	}
}
