package main

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"time"
)

type fixture struct {
	st         *packState
	small, sel []packUsage
	base       string
	times      []time.Time
	seen       []string
}

func makeFixture(tb testing.TB, n, span int, real bool, kind int) *fixture {
	tb.Helper()
	f := &fixture{st: &packState{packs: make([]probePack, n)}, small: make([]packUsage, n), times: make([]time.Time, n)}
	if real {
		f.base = tb.TempDir()
	}
	r := rand.New(rand.NewSource(86221 + int64(n) + int64(kind)))
	// Pre-fabricate ordering with both mtime and ID ties. All underlying
	// observations are identical between arms and in the order of tier scan.
	for i := range n {
		file := strconv.Itoa(i)
		if real {
			file = filepath.Join(f.base, file)
		}
		f.st.packs[i] = probePack{file}
		u := packUsage{idx: int32(i), tier: tier(i % span), ID: fmt.Sprintf("p%05d", r.Intn((n+1)/2)), Size: int64(512 + r.Intn(64<<10)), Reclaimable: int64(i % 27), gain: int64(i % 6200)}
		if kind == 1 {
			u.Size = 1024
		}
		f.small[i] = u
		if kind == 2 && i%11 == 0 {
			f.sel = append(f.sel, u)
		}
		if kind == 3 && i%7 == 0 {
			continue
		}
		at := time.Unix(1728220000+int64(r.Intn((n+1)/2)), int64(i%3)*1234)
		if real {
			if err := os.WriteFile(file, nil, 0600); err != nil {
				tb.Fatal(err)
			}
			if err := os.Chtimes(file, at, at); err != nil {
				tb.Fatal(err)
			}
			at = mergeStat(file)
		}
		f.times[i] = at
	}
	r.Shuffle(len(f.small), func(i, j int) { f.small[i], f.small[j] = f.small[j], f.small[i] })
	return f
}

func (f *fixture) observed(path string) time.Time {
	i, err := strconv.Atoi(filepath.Base(path))
	if err != nil {
		panic(err)
	}
	return f.times[i]
}
func (f *fixture) arm(i int, real bool) ([]packUsage, int) {
	sel := f.sel[:len(f.sel):len(f.sel)]
	var rep MaintReport
	obs := f.observed
	if real {
		obs = mergeStat
	}
	if i == 0 {
		if real {
			got := maintMergeSmall(f.st, f.small, sel, &rep)
			return got, rep.SmallMerged
		}
		got := stockMergeInjected(f.st, f.small, sel, &rep, obs)
		return got, rep.SmallMerged
	}
	got := compactMergeSmall(f.st, f.small, sel, &rep, obs, i == 2)
	return got, rep.SmallMerged
}

func TestMA4986Exact(t *testing.T) {
	cases := 0
	for _, real := range []bool{true, false} {
		for _, n := range []int{1, 7, 8, 9, 23, 64, 129, 1024} {
			for _, span := range []int{1, 3} {
				for kind := range 4 {
					if real && n >= 1024 {
						continue
					}
					f := makeFixture(t, n, span, real, kind)
					want, wn := f.arm(0, real)
					if real {
						a, an := f.arm(0, false)
						if !reflect.DeepEqual(a, want) || an != wn {
							t.Fatalf("injected stock differs real n=%d kind=%d", n, kind)
						}
					}
					for i := 1; i <= 2; i++ {
						got, gn := f.arm(i, real)
						if !slices.Equal(got, want) || gn != wn {
							t.Fatalf("n=%d kind=%d span=%d real=%v arm=%d, got %d/%d want %d/%d", n, kind, span, real, i, len(got), gn, len(want), wn)
						}
					}
					var trace [][]string
					for arm := range 2 {
						var paths []string
						obs := func(path string) time.Time {
							paths = append(paths, path)
							return f.observed(path)
						}
						var rep MaintReport
						if arm == 0 {
							_ = stockMergeInjected(f.st, f.small, f.sel[:len(f.sel):len(f.sel)], &rep, obs)
						} else {
							_ = compactMergeSmall(f.st, f.small, f.sel[:len(f.sel):len(f.sel)], &rep, obs, true)
						}
						trace = append(trace, paths)
					}
					if !slices.Equal(trace[0], trace[1]) {
						t.Fatalf("probe order differs n=%d span=%d", n, span)
					}
					cases++
				}
			}
		}
	}
	t.Logf("MA4986 exact layouts=%d both alternatives; probe counts and order exact", cases)
}

var result []packUsage

func TestMA4986Paired(t *testing.T) {
	for _, k := range []struct {
		n    int
		real bool
	}{{8, false}, {64, false}, {1024, false}, {8192, false}, {64, true}, {1024, true}} {
		f := makeFixture(t, k.n, 1, k.real, 3)
		for round := range 3 {
			for j := range 3 {
				arm := (round + j) % 3
				b := testing.Benchmark(func(b *testing.B) {
					b.ReportAllocs()
					for range b.N {
						result, _ = f.arm(arm, k.real)
					}
				})
				t.Logf("MA4986 n=%d real=%v round=%d arm=%d ns=%d bytes=%d allocs=%d", k.n, k.real, round, arm, b.NsPerOp(), b.AllocedBytesPerOp(), b.AllocsPerOp())
			}
		}
	}
}
