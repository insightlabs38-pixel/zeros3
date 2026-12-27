package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

// Exact incumbent generic path from pinned DF227; no candidate dispatch.
func (src *storeRepSource) prefetchStock2301(ids [][32]byte) {
	src.mu.Lock()
	defer src.mu.Unlock()
	sums := make([][32]byte, 0, len(ids))
	for _, id := range ids {
		if id != repEmptySHA && src.desc(id) == nil {
			sums = append(sums, id)
		}
	}
	src.prefetchSums(sums, nil)
}
func TestBacklogGenericPrefetch2301(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go")
	must(e)
	for _, size := range []int{64 << 10, 256 << 10} {
		s, e := OpenStore(t.TempDir())
		must(e)
		pack := s.newPackSink(int64(96 * size))
		pack.flushMin = 1
		pack.hold = true
		var ids [][32]byte
		logical := map[[32]byte][]byte{}
		for i := 0; i < 96; i++ {
			off := (i * 138923) % (len(raw) - size)
			b := raw[off : off+size]
			sum := sha256.Sum256(b)
			ids = append(ids, sum)
			logical[sum] = b
			must(pack.Put(sum, b))
		}
		must(pack.Flush())
		pack.Abort()
		// The actual stored pack may have multiple physical runs; the observation is
		// read calls and bytes charged by native verified source, not disk IOPS.
		for _, pattern := range []string{"sequential", "overlap", "duplicate", "random"} {
			t.Run(fmt.Sprintf("%d-%s", size, pattern), func(t *testing.T) {
				var windows [][][32]byte
				for w := 0; w < 24; w++ {
					var seq [][32]byte
					for i := 0; i < 32; i++ {
						j := 0
						switch pattern {
						case "sequential":
							j = (w*32 + i) % 96
						case "overlap":
							j = (w*10 + i) % 96
						case "duplicate":
							j = (w*12 + i%12) % 96
						case "interleaved":
							j = (w*7 + i*2 + (i%2)*17) % 96
						case "random":
							j = (w*31 + i*43 + i*i*3) % 96
						}
						seq = append(seq, ids[j])
					}
					windows = append(windows, seq)
				}
				for rep := 0; rep < 7; rep++ {
					for j := 0; j < 2; j++ {
						mode := (rep + j) % 2
						src := s.newRepSource(nil, nil)
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						start := time.Now()
						buf := make([]byte, size)
						hits, peak := 0, 0
						for _, seq := range windows {
							if mode == 0 {
								src.prefetchStock2301(seq)
							} else {
								src.Prefetch(seq)
							}
							src.mu.Lock()
							n := 0
							for _, v := range src.pre {
								n += len(v)
							}
							if n != src.preB {
								t.Fatal("native retained accounting", n, src.preB)
							}
							peak = max(peak, n)
							for _, id := range seq {
								if src.pre[id] != nil || src.last == id {
									hits++
								}
							}
							src.mu.Unlock()
							for _, id := range seq {
								n, e := src.ReadAt(id, buf, 0)
								must(e)
								if n != size || !bytes.Equal(buf, logical[id]) {
									t.Fatal("exact verified body")
								}
							}
						}
						elapsed := time.Since(start)
						runtime.ReadMemStats(&after)
						st := src.stats
						src.close()
						if st.Chunks == 0 || len(st.Packs) == 0 {
							t.Fatal("actual packed path", st)
						}
						t.Logf("mode=%d rep=%d consumed=%d hits=%d verified_chunks=%d stored=%d logical=%d retained=%d alloc=%d wall=%s", mode, rep, len(windows)*32, hits, st.Chunks, st.StoredBytes, st.LogicalBytes, peak, after.TotalAlloc-before.TotalAlloc, elapsed)
					}
				}
			})
		}
		s.Close()
	}
}
