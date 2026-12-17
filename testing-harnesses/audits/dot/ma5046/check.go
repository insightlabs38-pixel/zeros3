package ma5046

import (
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

var variants = []struct {
	name string
	call func(*Store, []packUsage, *MaintReport) []packUsage
}{
	{"stock", (*Store).maintFitSpace},
	{"path", (*Store).fitSpaceCached},
	{"tier", (*Store).fitSpaceKnownTiers},
}

type statSample struct {
	path         string
	avail, total int64
	err          bool
}

func TestMA5046DynamicSpace(t *testing.T) {
	cases := 0
	for _, n := range []int{0, 1, 2, 8, 31, 128, 1024} {
		for trial := int64(0); trial < 37; trial++ {
			r := rand.New(rand.NewSource(int64(n)*101 + trial))
			packs := make([]packUsage, n)
			for i := range packs {
				k := tier(r.Intn(5))
				l := r.Intn(5)
				packs[i] = packUsage{tier: k, LiveBytes: int64(r.Intn(90)), overhead: 31, Records: 5, LiveRecords: l, Size: 500, id: i}
			}
			var expected []packUsage
			var metrics MaintReport
			var path []statSample
			for j, v := range variants {
				var samples []statSample
				s := &Store{root: "/dummy/with//dot/../packstore"}
				s.space.floor = []int64{-1, 0, 384}[trial%3]
				r := rand.New(rand.NewSource(trial))
				s.space.statfs = func(path string) (int64, int64, error) {
					// Gate input changes between calls, even for an unchanged path.
					avail, total := int64(r.Intn(50000)), int64(40000+r.Intn(90000))
					fail := r.Intn(13) == 0
					s.space.inflight.Store(int64(r.Intn(450)))
					samples = append(samples, statSample{path, avail, total, fail})
					if fail {
						return avail, total, errors.New("stat unavailable")
					}
					return avail, total, nil
				}
				rep := MaintReport{RewriteSourceBytes: int64(n * 500)}
				result := v.call(s, slices.Clone(packs), &rep)
				if j == 0 {
					expected, metrics, path = result, rep, samples
					continue
				}
				if !slices.Equal(result, expected) || !slices.Equal(samples, path) || rep != metrics {
					t.Fatalf("n=%d trial=%d variant=%s state=%+v/%+v checks=%d/%d", n, trial, v.name, rep, metrics, len(samples), len(path))
				}
			}
			cases++
		}
	}
	t.Logf("MA5046 exact cases=%d, stock/path/tier kept IDs, report and full dynamic gate-call trace", cases)
}

func BenchmarkMA5046Fit(b *testing.B) {
	root, err := os.MkdirTemp(os.Getenv("MA5046_FS_ROOT"), "bench-")
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { os.RemoveAll(root) })
	for _, k := range []tier{tierHot, tierWarm, tierCold} {
		if err := os.MkdirAll(tierPackDir(root, k), 0700); err != nil {
			b.Fatal(err)
		}
	}
	for _, n := range []int{1, 8, 128, 4096} {
		for _, real := range []bool{false, true} {
			packs := make([]packUsage, n)
			for i := range packs {
				packs[i] = packUsage{tier: tier(i % int(numTiers)), LiveBytes: 384, overhead: 9, LiveRecords: 1, Records: 3, Size: 1024, id: i}
			}
			for _, v := range variants {
				b.Run(fmt.Sprintf("n%d/real%t/%s", n, real, v.name), func(b *testing.B) {
					s := &Store{root: filepath.Clean(root), space: spaceGate{floor: -1}}
					if !real {
						s.space.statfs = func(string) (int64, int64, error) { return 8 << 30, 16 << 30, nil }
					}
					tmp := make([]packUsage, len(packs))
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						copy(tmp, packs)
						var rep MaintReport
						r := v.call(s, tmp, &rep)
						if len(r) != n || rep.SpaceDeferred != 0 {
							b.Fatalf("control failed: %+v", rep)
						}
					}
				})
			}
		}
	}
}
