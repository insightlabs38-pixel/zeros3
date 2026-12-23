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

func TestBacklogVolume193DirectReads(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	for _, family := range []string{"ingest84/corpus/real-cldr-crd-concat", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"} {
		raw, e := os.ReadFile(filepath.Join(root, family))
		if e != nil {
			t.Fatal(e)
		}
		t.Run(filepath.Base(family), func(t *testing.T) {
			const size = 16 << 20
			const bs = 4096
			want := bytes.Clone(raw[:size])
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			done := s.beginOp()
			_, e = s.appendObject(appendRequest{bucket: "b", key: "source", off: 0, size: size, id: "initial"}, bytes.NewReader(raw[:size]))
			done()
			if e != nil {
				t.Fatal(e)
			}
			_, m, e := s.headServed("b", "source")
			if e != nil {
				t.Fatal(e)
			}
			full, e := s.VolumeCreate(size, VolumeGeometry{})
			if e != nil {
				t.Fatal(e)
			}
			over, e := s.VolumeCreate(size, VolumeGeometry{})
			if e != nil {
				t.Fatal(e)
			}
			fw, e := s.VolumeOpenWriter(full.Volume, full.Gen)
			if e != nil {
				t.Fatal(e)
			}
			ow, e := s.VolumeOpenWriter(over.Volume, over.Gen)
			if e != nil {
				t.Fatal(e)
			}
			if n, e := fw.WriteAt(raw[:size], 0); e != nil || n != size {
				t.Fatal(n, e)
			}
			changed := make(map[int]bool)
			r := rand.New(rand.NewPCG(191, 2))
			for i := range 256 {
				block := r.IntN(size / bs)
				off := block * bs
				from := size + (i*bs)%(len(raw)-size-bs)
				q := raw[from : from+bs]
				for _, w := range []*VolumeWriter{fw, ow} {
					if n, e := w.WriteAt(q, int64(off)); e != nil || n != bs {
						t.Fatal(n, e)
					}
				}
				changed[block] = true
				copy(want[off:off+bs], q)
			}
			full, e = fw.Commit()
			if e != nil {
				t.Fatal(e)
			}
			fw.Close()
			over, e = ow.Commit()
			if e != nil {
				t.Fatal(e)
			}
			ow.Close()
			dir := s.root
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			_, m, e = s.headServed("b", "source")
			if e != nil {
				t.Fatal(e)
			}
			fr, e := s.VolumeOpenReader(full.Volume, full.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer fr.Close()
			or, e := s.VolumeOpenReader(over.Volume, over.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer or.Close()
			baseInto := func(buf []byte, off int) error {
				written := 0
				e := s.eachServed(m, int64(off), int64(off+len(buf)), func(b []byte) { written += copy(buf[written:], b) })
				if e != nil || written != len(buf) {
					return fmt.Errorf("verified base range %d/%d: %v", written, len(buf), e)
				}
				return nil
			}
			wholeFirst := func(off, n int) bool {
				if n <= bs {
					return false
				}
				count := 0
				for i := 0; i < n; i += bs {
					if changed[(off+i)/bs] {
						count++
					}
				}
				return count > 0 && count*4 <= n/bs
			}
			readProxy := func(buf []byte, off int, mode string) error {
				whole := mode == "whole" && wholeFirst(off, len(buf))
				if whole {
					if e := baseInto(buf, off); e != nil {
						return e
					}
				}

				for len(buf) > 0 {
					block := off / bs
					isChanged := changed[block]
					n := bs
					for n < len(buf) && changed[block+n/bs] == isChanged {
						n += bs
					}
					if isChanged {
						got, e := or.ReadAt(buf[:n], int64(off))
						if e != nil || got != n {
							return fmt.Errorf("overlay: %v", e)
						}
					} else if !whole {
						if mode == "copy" {
							got, e := s.readServedRange(m, int64(off), int64(off+n))
							if e != nil || len(got) != n {
								return fmt.Errorf("base: %v", e)
							}
							copy(buf[:n], got)
						} else if e := baseInto(buf[:n], off); e != nil {
							return e
						}
					}
					off += n
					buf = buf[n:]
				}
				return nil
			}
			price := func(off, remaining int, mode string) (nominal int64) {
				if mode == "whole" && wholeFirst(off, remaining) {
					for j := 0; j < m.chunkCount(); j++ {
						if m.start(j) < int64(off+remaining) && m.start(j+1) > int64(off) {
							nominal += m.length(j)
						}
					}
					return nominal
				}
				for remaining > 0 {
					block := off / bs
					isChanged := changed[block]
					n := bs
					for n < remaining && changed[block+n/bs] == isChanged {
						n += bs
					}
					if !isChanged {
						for j := 0; j < m.chunkCount(); j++ {
							if m.start(j) < int64(off+n) && m.start(j+1) > int64(off) {
								nominal += m.length(j)
							}
						}
					}
					off += n
					remaining -= n
				}
				return nominal
			}
			// Warm both actual verified paths and compare the exact whole composed volume.
			big := make([]byte, size)
			if n, e := fr.ReadAt(big, 0); e != nil || n != size || !bytes.Equal(big, want) {
				t.Fatal("fixed whole", e)
			}
			if e = readProxy(big, 0, "whole"); e != nil || !bytes.Equal(big, want) {
				t.Fatal("reference whole", e)
			}
			for _, mode := range []string{"random4k", "sequential512k"} {
				for rep := 0; rep < 2; rep++ {
					modes := []string{"fixed", "copy", "direct", "whole"}
					if rep == 1 {
						modes = []string{"whole", "direct", "copy", "fixed"}
					}
					for _, arm := range modes {
						proxy := arm != "fixed"
						n, count := bs, 4096
						if mode == "sequential512k" {
							n = 512 << 10
							count = size / n * 4
						}
						buf := make([]byte, n)
						rng := rand.New(rand.NewPCG(12, uint64(rep)))
						offs := make([]int, count)
						var nominal int64
						for i := range offs {
							off := rng.IntN(size/bs) * bs
							if mode == "sequential512k" {
								off = (i % (size / n)) * n
							}
							offs[i] = off
							if proxy {
								nominal += price(off, n, arm)
							}
						}
						var a, b runtime.MemStats
						runtime.GC()
						runtime.ReadMemStats(&a)
						at := time.Now()
						for _, off := range offs {
							if proxy {
								if e := readProxy(buf, off, arm); e != nil {
									t.Fatal(e)
								}
							} else {
								got, e := fr.ReadAt(buf, int64(off))
								if e != nil || got != n {
									t.Fatal(e)
								}
							}
							if !bytes.Equal(buf, want[off:off+n]) {
								t.Fatal("read equality", off)
							}
						}
						elapsed := time.Since(at)
						runtime.ReadMemStats(&b)
						t.Logf("family=%s mode=%s rep=%d arm=%s requests=%d bytes=%d wall=%s allocation_bytes=%d nominal_source_chunk_bytes=%d changed=%d", filepath.Base(family), mode, rep, arm, count, count*n, elapsed, b.TotalAlloc-a.TotalAlloc, nominal, len(changed))
					}
				}
			}
			fr.Close()
			or.Close()
			proof, e := s.Verify(true)
			if e != nil || !proof.OK() {
				t.Fatal(e, proof.Issues)
			}
		})
	}
}
