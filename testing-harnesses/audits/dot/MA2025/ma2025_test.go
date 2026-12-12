package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// Form several independent rolling streams, then insert in exactly the same
// base/offset order as the incumbent. Scratch stays stack-local and bounded.
func (x *dwDcoreIndex) ma2025IndexBase(bi int, b []byte, stripe int) {
	w := x.p.Window
	end := len(b) - w + 1
	if end <= 0 {
		return
	}
	if stripe <= 0 || stripe > 256 {
		panic("test stripe bound")
	}
	var ms [4][256]uint64
	var os [4][256]int64
	var h [4]uint64
	var k [4]int
	for start := 0; start < end; start += 4 * stripe {
		for lane := range 4 {
			a := start + stripe*lane
			k[lane] = 0
			if a < end {
				h[lane] = x.hash0(b[a:])
			}
		}
		for dl := 0; dl < stripe; dl++ {
			for lane := range 4 {
				pos := start + stripe*lane + dl
				if pos >= end {
					break
				}
				if x.sampled(h[lane]) {
					at := k[lane]
					ms[lane][at] = dwDcore_mix64(h[lane])
					os[lane][at] = x.starts[bi] + int64(pos)
					k[lane]++
				}
				if pos+w < len(b) {
					h[lane] = dwDcore_rollNext(h[lane], b[pos], b[pos+w], w)
				}
			}
		}
		for lane := range 4 {
			x.insertMixed(ms[lane][:k[lane]], os[lane][:k[lane]])
		}
	}
}
func TestMA2025InterleavedIndexStreamsExact(t *testing.T) {
	root := os.Getenv("LR631_CORPUS")
	for _, name := range []string{"curl", "nginx", "zstd"} {
		ff, e := filepath.Glob(filepath.Join(root, name+"-*.tar.gz"))
		if e != nil || len(ff) != 4 {
			t.Fatalf("missing %s", name)
		}
		a, b, c := lr651Tar(t, ff[1]), lr651Tar(t, ff[2]), lr651Tar(t, ff[3])
		var keys []string
		for k, z := range c {
			if a[k] != nil && b[k] != nil && !bytes.Equal(z, b[k]) {
				keys = append(keys, k)
			}
		}
		slices.SortFunc(keys, func(a, b string) int {
			if len(c[b]) != len(c[a]) {
				return len(c[b]) - len(c[a])
			}
			return strings.Compare(a, b)
		})
		if len(keys) < 3 {
			t.Fatal("need archives with actual changed files")
		}
		for _, k := range keys[:3] {
			for _, sampling := range []int{0, 2} {
				p := dwDcoreDefaultParams()
				p.MaxAnchors = 1 << 17
				p.MinSampleBits = sampling
				bases := [][]byte{b[k], a[k]}
				x, e := dwDcoreBuildIndex(bases, p)
				if e != nil {
					t.Fatal(e)
				}
				want := x.MatchLocal(c[k], 32)
				for _, stripe := range []int{32, 64, 128, 256} {
					cand, e := ma2025BuildIndexInto(bases, p, nil, stripe)
					if e != nil {
						t.Fatal(e)
					}
					if !slices.Equal(x.table, cand.table) || !slices.Equal(x.starts, cand.starts) || x.Anchors != cand.Anchors || x.Dropped != cand.Dropped || !reflect.DeepEqual(want, cand.MatchLocal(c[k], 32)) {
						t.Fatalf("output changed %s %s sampling %d stripe %d", name, k, sampling, stripe)
					}
					times := func(which bool) int64 {
						begin := time.Now()
						var recycle = make([]uint64, len(x.table))
						var got *dwDcoreIndex
						for range 3 {
							if which {
								got, e = ma2025BuildIndexInto(bases, p, &recycle, stripe)
							} else {
								got, e = dwDcoreBuildIndexInto(bases, p, &recycle)
							}
							if e != nil {
								t.Fatal(e)
							}
							if got.Anchors != x.Anchors || got.Dropped != x.Dropped {
								t.Fatal("recycled table changed")
							}
							recycle = got.table
						}
						return time.Since(begin).Nanoseconds() / 3
					}
					var a, b []int64
					for i := range 4 {
						if i%2 == 0 {
							a = append(a, times(false))
							b = append(b, times(true))
						} else {
							b = append(b, times(true))
							a = append(a, times(false))
						}
					}
					slices.Sort(a)
					slices.Sort(b)
					t.Logf("MA2025 row %s file=%q sample=%d actual_bits=%d stripe=%d source=%d anchors=%d stock_ns=%d candidate_ns=%d %s %s",
						name, k, sampling, x.nbits, stripe, len(bases[0])+len(bases[1]), x.Anchors, a[2], b[2], fmt.Sprint(a), fmt.Sprint(b))
				}
			}
		}
	}
}
