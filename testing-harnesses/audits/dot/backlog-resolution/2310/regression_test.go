package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func summedDir2310(runs []*authSimilarityRun, out authSimilarityLayout) ([]uint32, bool) {
	n := 1 << out.prefix
	d := make([]uint32, n+1)
	for _, r := range runs {
		if r.prefix < out.prefix {
			return nil, false
		}
		step := 1 << (r.prefix - out.prefix)
		for j := 0; j < n; j++ {
			d[j+1] += r.directory[(j+1)*step] - r.directory[j*step]
		}
	}
	for i := 1; i < len(d); i++ {
		d[i] += d[i-1]
	}
	return d, true
}
func scanDir2310(a []authSimilarityEntry, out authSimilarityLayout) []uint32 {
	n := 1 << out.prefix
	d := make([]uint32, n+1)
	i := 0
	for bucket := 0; bucket <= n; bucket++ {
		d[bucket] = uint32(i)
		for i < len(a) && int(a[i].feature>>(64-out.prefix)) == bucket {
			i++
		}
	}
	return d
}
func TestBacklogVerifiedDirectoryHistogram2310(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	var features [][]uint64
	for i := 0; i < 1024; i++ {
		at := i * 11037 % (len(raw) - (64 << 10))
		p := raw[at : at+(64<<10)]
		f, e := authSketchAt(bytes.NewReader(p), int64(len(p)), 16)
		must(e)
		slices.Sort(f)
		f = slices.Compact(f)
		if len(f) > 0 {
			features = append(features, f)
		}
	}
	if len(features) < 900 {
		t.Fatal("actual native source features", len(features))
	}
	for _, per := range []int{4096, 32768, 262144} {
		t.Run(fmt.Sprint(per), func(t *testing.T) {
			var all []authSimilarityEntry
			var runs []*authSimilarityRun
			var id uint32 = 1
			start := time.Now()
			for j := 0; j < 8; j++ {
				var a []authSimilarityEntry
				for len(a) < per {
					f := features[int(id)%len(features)]
					for _, v := range f {
						if len(a) >= per {
							break
						}
						a = append(a, authSimilarityEntry{feature: v, id: id})
					}
					id++
				}
				var out bytes.Buffer
				must(writeAuthSimilarityRun(&out, 227, a))
				b := out.Bytes()
				r, e := openAuthSimilarityRun(bytes.NewReader(b), int64(len(b)))
				must(e)
				runs = append(runs, r)
				all = append(all, a...)
			}
			activation := time.Since(start)
			var canonical bytes.Buffer
			must(writeAuthSimilarityRun(&canonical, 227, all))
			out, e := openAuthSimilarityRun(bytes.NewReader(canonical.Bytes()), int64(canonical.Len()))
			must(e)
			if out.count != uint32(len(all)) {
				t.Fatal("actual canonical native count")
			}
			d, ok := summedDir2310(runs, out.authSimilarityLayout)
			if !ok {
				if runs[0].prefix >= out.prefix {
					t.Fatal("compatible geometry unexpectedly refused")
				}
				t.Logf("per=%d runs=%d input_prefix=%d output_prefix=%d clean refusal activation=%s canonical=%d", per, len(runs), runs[0].prefix, out.prefix, activation, canonical.Len())
				return
			}
			if !slices.Equal(d, out.directory) || !slices.Equal(d, scanDir2310(all, out.authSimilarityLayout)) {
				t.Fatal("native canonical output directory mismatch")
			}
			// Compare directory bytes themselves, not only prefix sums.
			head := canonical.Bytes()[out.header:out.base]
			for i, x := range d {
				if binary.LittleEndian.Uint32(head[i*4:]) != x {
					t.Fatal("native output directory bytes", i)
				}
			}
			for i := 0; i < 128; i++ {
				f := all[i*(len(all)/128)].feature
				got, e := out.lookup(f, 8)
				must(e)
				if len(got) == 0 {
					t.Fatal("native canonical lookup absent")
				}
			}
			for rep := 0; rep < 5; rep++ {
				for j := 0; j < 2; j++ {
					arm := (rep + j) % 2
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					start := time.Now()
					for k := 0; k < 8; k++ {
						var v []uint32
						if arm == 0 {
							v = scanDir2310(all, out.authSimilarityLayout)
						} else {
							v, ok = summedDir2310(runs, out.authSimilarityLayout)
							if !ok {
								t.Fatal("compatible after open")
							}
						}
						if !slices.Equal(v, out.directory) {
							t.Fatal("timed exact directory")
						}
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&m1)
					t.Logf("per=%d posting=%d input_prefix=%d output_prefix=%d activation=%s arm=%d rep=%d alloc=%d directory_wall=%s canonical=%d", per, len(all), runs[0].prefix, out.prefix, activation, arm, rep, m1.TotalAlloc-m0.TotalAlloc, elapsed, canonical.Len())
				}
			}
		})
	}
}
