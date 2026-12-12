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

func TestMA2029DenseAndUnrolledIndexExact(t *testing.T) {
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
			for _, maxAnchors := range []int{1 << 17, 1 << 20} {
				p := dwDcoreDefaultParams()
				p.MaxAnchors = maxAnchors
				bases := [][]byte{b[k], a[k]}
				x, e := dwDcoreBuildIndex(bases, p)
				if e != nil {
					t.Fatal(e)
				}
				want := x.MatchLocal(c[k], 32)
				for _, mode := range []int{1, 2} {
					cand, e := ma2029BuildIndexInto(bases, p, nil, mode)
					if e != nil {
						t.Fatal(e)
					}
					if !slices.Equal(x.table, cand.table) || !slices.Equal(x.starts, cand.starts) || x.Anchors != cand.Anchors || x.Dropped != cand.Dropped || !reflect.DeepEqual(want, cand.MatchLocal(c[k], 32)) {
						t.Fatalf("output changed %s %s budget %d mode %d", name, k, maxAnchors, mode)
					}
					times := func(which bool) int64 {
						begin := time.Now()
						var recycle = make([]uint64, len(x.table))
						var got *dwDcoreIndex
						for range 3 {
							if which {
								got, e = ma2029BuildIndexInto(bases, p, &recycle, mode)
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
					t.Logf("MA2029 row %s file=%q budget=%d actual_bits=%d mode=%d source=%d anchors=%d stock_ns=%d candidate_ns=%d %s %s",
						name, k, maxAnchors, x.nbits, mode, len(bases[0])+len(bases[1]), x.Anchors, a[2], b[2], fmt.Sprint(a), fmt.Sprint(b))
				}
			}
		}
	}
}
