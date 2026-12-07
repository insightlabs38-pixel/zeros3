package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestMA462RestartTables(t *testing.T) {
	for _, f := range []string{"lua", "nginx", "zlib", "curl"} {
		for _, l := range []int{3, 9} {
			name := fmt.Sprintf("%s-%d.zst", f, l)
			t.Run(name, func(t *testing.T) {
				p, e := os.ReadFile(filepath.Join(os.Getenv("MA455_INPUT"), name))
				mustOK(t, e)
				a := newAuthLab(t)
				a.put(name, p)
				root, _ := reachRoot(t, a, name)
				sk, ok := seekOf(t, a.s, root).(*zsSeek)
				if !ok {
					t.Fatal("missing seek topology")
				}
				samples := []int64{}
				defs, distinct := 0, 0
				for _, seg := range sk.segs {
					if seg.block <= 0 {
						continue
					}
					blocks := sk.s.Frames[seg.frame].Blocks
					def := [3]int{-1, -1, -1}
					for i, k := range blocks[:seg.block] {
						if k.Type == repZSBlockFallback {
							continue
						}
						if k.Type != repZSBlockCompressed || k.NSeq == 0 {
							continue
						}
						for x := range def {
							if k.Modes>>uint(6-2*x)&3 != 3 {
								def[x] = i
							}
						}
					}
					unique := [3]int{-1, -1, -1}
					n, u := 0, 0
					for _, x := range def {
						if x < 0 {
							continue
						}
						n++
						found := false
						for _, y := range unique {
							if x == y {
								found = true
								break
							}
						}
						if !found {
							unique[u] = x
							u++
						}
					}
					if n <= u {
						continue
					}
					defs += n
					distinct += u
					samples = append(samples, seg.off+1)
				}
				if len(samples) == 0 {
					t.Fatal("no shared inherited source blocks")
				}
				orig := len(samples)
				if len(samples) > 9 {
					stride := (len(samples) + 8) / 9
					n := make([]int64, 0, 9)
					for i := 0; i < len(samples); i += stride {
						n = append(n, samples[i])
					}
					samples = n
				}
				fetch := func() error {
					for _, off := range samples {
						n := min(int64(4096), int64(len(p))-off)
						b, e := seekRead(t, a.s, root, off, n)
						if e != nil || !bytes.Equal(b, p[off:off+n]) {
							return fmt.Errorf("exact compressed range %d+%d: %v", off, n, e)
						}
					}
					return nil
				}
				mustOK(t, fetch())
				b := testing.Benchmark(func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						if e := fetch(); e != nil {
							b.Fatal(e)
						}
					}
				})
				t.Logf("MA462 %s def_sites=%d orig=%d unique=%d timed_ranges=%d ns=%d alloc_B=%d alloc_n=%d", name, orig, defs, distinct, len(samples), b.NsPerOp(), b.AllocedBytesPerOp(), b.AllocsPerOp())
			})
		}
	}
}
