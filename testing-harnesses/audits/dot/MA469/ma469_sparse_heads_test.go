package main

import (
	"bytes"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"testing"
)

func TestMA469HeadOccupancy(t *testing.T) {
	for _, f := range []string{"lua", "nginx", "zlib", "curl"} {
		for _, l := range []int{3, 9} {
			name := fmt.Sprintf("%s-%d.zst", f, l)
			t.Run(name, func(t *testing.T) {
				p, e := os.ReadFile(filepath.Join(os.Getenv("MA455_INPUT"), name))
				mustOK(t, e)
				a := newAuthLab(t)
				a.put(name, p)
				root, _ := reachRoot(t, a, name)
				z, ok := seekOf(t, a.s, root).(*zsSeek)
				if !ok {
					t.Fatal("requires native zstd seek")
				}
				var spans []int64
				good, strict, exact := 0, 0, 0
				baseBytes, boundBytes := int64(0), int64(0)
				for i, sg := range z.segs {
					if sg.block < 0 {
						continue
					}
					fr, fh := &z.s.Frames[sg.frame], z.hdrs[sg.frame]
					if !fr.Blocks[sg.block].Model || fh.window == 0 || fh.window > repZSmodelMaxWindow {
						continue
					}
					off := sg.off + 1
					n := min(int64(len(p))-off, 4096)
					if n <= 0 {
						continue
					}
					last := sort.Search(len(z.segs), func(j int) bool { return z.segs[j].off >= off+n })
					lo := z.windowStart(fr, fh, sg, i, last, z.segs[z.first[sg.frame]].plain)
					end := sg.plain
					for j := i; j < last && z.segs[j].frame == sg.frame; j++ {
						x := z.segs[j]
						if x.block >= 0 {
							end = x.plain + int64(fr.Blocks[x.block].DecLen)
						}
					}
					span := end - lo
					if span <= 0 {
						t.Fatal("nonpositive visible model span")
					}
					spans = append(spans, span)
					h := uint(10)
					for int64(1)<<h < fh.window && h < 22 {
						h++
					}
					dense := int64(4) << h
					// At most one distinct bucket per visible position. Model two
					// 32-bit fields/slot at <=50% load. No trial hashmap is constructed.
					pow2 := int64(1) << bits.Len64(uint64(2*span-1))
					upper := 8 * max(int64(16), pow2)
					baseBytes += dense
					boundBytes += min(upper, dense)
					if upper < dense {
						good++
					}
					if upper <= dense/2 {
						strict++
					}
					if len(spans)%8 == 1 {
						v, e := seekRead(t, a.s, root, off, n)
						mustOK(t, e)
						if !bytes.Equal(v, p[off:off+n]) {
							t.Fatal("exact modeled seek")
						}
						exact++
					}
				}
				if len(spans) == 0 {
					t.Fatal("no model-coded ranges")
				}
				slices.Sort(spans)
				t.Logf("MA469 ranges=%d checked=%d span_p50=%d span_p95=%d dense_head_B=%d optimistic_charged_B=%d lower_size=%d half_size=%d", len(spans), exact, spans[len(spans)/2], spans[(len(spans)*95+99)/100-1], baseBytes, boundBytes, good, strict)
			})
		}
	}
}
