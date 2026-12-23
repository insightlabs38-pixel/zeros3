package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestBacklogVolume189Readers(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	const count = 4096
	const bs = 4096
	const stride = 4 * bs
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	v, e := s.VolumeCreate(count*stride, VolumeGeometry{})
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
	if e != nil {
		t.Fatal(e)
	}
	for i := range count {
		if i%11 == 0 {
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
	check := func(i int, mode string, buf []byte) error {
		off := int64(i * stride)
		if mode == "hole" {
			off += bs
		}
		n, e := rd.ReadAt(buf, off)
		if e != nil || n != bs {
			return fmt.Errorf("read %d: %w", n, e)
		}
		if mode == "hole" || i%11 != 0 {
			if !bytes.Equal(buf, zero[:]) {
				return fmt.Errorf("zero mismatch")
			}
		} else {
			from := i * bs % (len(raw) - bs)
			if !bytes.Equal(buf, raw[from:from+bs]) {
				return fmt.Errorf("data mismatch")
			}
		}
		return nil
	}
	b := make([]byte, bs)
	for i := range count {
		if e = check(i, "mixed", b); e != nil {
			t.Fatal(e)
		}
	}
	for _, mode := range []string{"hole", "mixed"} {
		for _, threads := range []int{1, 2, 4, 8} {
			for rep := 0; rep < 2; rep++ {
				t.Run(fmt.Sprintf("%s/%d/%d", mode, threads, rep), func(t *testing.T) {
					const total = 32768
					var wg sync.WaitGroup
					errs := make([]error, threads)
					ready := make(chan struct{})
					start := time.Now()
					for j := range threads {
						wg.Add(1)
						go func() {
							defer wg.Done()
							r := rand.New(rand.NewPCG(uint64(j+rep*13), 2))
							b := make([]byte, bs)
							<-ready
							for range total / threads {
								if e := check(r.IntN(count), mode, b); e != nil {
									errs[j] = e
									return
								}
							}
						}()
					}
					close(ready)
					wg.Wait()
					for _, e := range errs {
						if e != nil {
							t.Fatal(e)
						}
					}
					t.Logf("mode=%s threads=%d rep=%d reads=%d wall=%s", mode, threads, rep, total, time.Since(start))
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
