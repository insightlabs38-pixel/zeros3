package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

var ma4170Enabled atomic.Bool

func ma4170Baseline(es []packEntry, total int64, seed uint64) (out [rawSampleStrata]int) {
	ends := make([]int64, len(es))
	var pos int64
	for i, e := range es {
		pos += int64(e.logical)
		ends[i] = pos
	}
	rng := rand.New(rand.NewPCG(seed, uint64(total)))
	for j, k := range rawSampleOrder {
		lo, hi := int64(k)*total/rawSampleStrata, (int64(k)+1)*total/rawSampleStrata
		out[j], _ = slices.BinarySearch(ends, lo+rng.Int64N(max(1, hi-lo))+1)
	}
	return
}

func TestMA4170SampleGeometry(t *testing.T) {
	rng := rand.New(rand.NewPCG(4170, 21))
	cases := 0
	for _, n := range []int{1, 2, 3, 15, 16, 17, 128, 4096, 65536, 262144} {
		for _, kind := range []string{"uniform", "periodic", "tiny", "skew"} {
			es := make([]packEntry, n)
			var total int64
			for i := range es {
				switch kind {
				case "uniform":
					es[i].logical = uint32(1 + rng.IntN(4096))
				case "periodic":
					es[i].logical = uint32(1 + (i%7)*3000)
				case "tiny":
					es[i].logical = 1
				case "skew":
					if i%129 == 0 {
						es[i].logical = 16 << 20
					} else {
						es[i].logical = uint32(i % 9)
					}
				}
				total += int64(es[i].logical)
			}
			count := 48
			if n >= 65536 {
				count = 12
			}
			for k := range count {
				seed := uint64(k) * 4170
				if a, b := ma4170Baseline(es, total, seed), ma4170Picks(es, total, seed); a != b {
					t.Fatal(kind, n, k, a, b)
				}
				cases++
			}
			if n < 65536 {
				continue
			}
			for round := range 6 {
				for order := range 2 {
					arm := (round + order) % 2
					sample := ma4170Baseline
					if arm == 1 {
						sample = ma4170Picks
					}
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					begin := time.Now()
					var sink int
					for k := range 8 {
						sink += sample(es, total, uint64(4170+k))[k]
					}
					elapsed := time.Since(begin)
					runtime.ReadMemStats(&m1)
					t.Logf("MA4170 structural n=%d kind=%s round=%d arm=%d alloc=%d ns=%d sum=%d", n, kind, round, arm, m1.TotalAlloc-m0.TotalAlloc, elapsed.Nanoseconds(), sink)
				}
			}
		}
	}
	t.Logf("MA4170 geometry exact: %d", cases)
}

func TestMA4170RealSample(t *testing.T) {
	defer ma4170Enabled.Store(false)
	g1CDCSpecific(t, "layout")
	for _, kind := range []string{"text", "random", "mixed"} {
		t.Run(kind, func(t *testing.T) {
			gen := func(i, n int) []byte {
				if kind == "text" || (kind == "mixed" && i%3 != 1) {
					return df72Text(i, n)
				}
				return b4Body(i, n)
			}
			s, _ := df72Segments(t, t.TempDir(), 48, 20<<10, gen)
			defer s.Close()
			for i := range 8 {
				_, e := s.PutObject("b", fmt.Sprintf("open-%d", i), gen(50+i, 20<<10), "text/plain", nil)
				mustOK(t, e)
			}
			rr, e := s.reachabilityScan(false, nil)
			mustOK(t, e)
			live := rr.liveSet()
			st := s.packSnap()
			sealed, opened := 0, 0
			testPack := func(u packUsage, es []packEntry) int {
				tests := 0
				for _, lim := range []int64{0, 1, 8192, 20000, 49152, 128 << 10, math.MaxInt64} {
					for _, bl := range []uint8{0, 12} {
						var numbers [2]uint64
						var reads [2]int64
						var errs [2]string
						for arm := range 2 {
							ma4170Enabled.Store(arm == 1)
							q := newRawSampler(st, live, bl)
							f, e := q.savingOf(u, slices.Clone(es), lim)
							numbers[arm], reads[arm], errs[arm] = math.Float64bits(f), q.read, fmt.Sprint(e)
							q.close()
						}
						if numbers[0] != numbers[1] || reads[0] != reads[1] || errs[0] != errs[1] {
							t.Fatal("different seen float, read bytes or error", kind, lim, bl, numbers, reads, errs)
						}
						tests++
					}
				}
				return tests
			}
			for _, u := range s.packUsagesLive(live) {
				if !u.rawCandidate() {
					continue
				}
				_, es, e := loadPackFile(st.packs[u.idx].path)
				mustOK(t, e)
				sealed += testPack(u, es)
			}
			var seq uint64
			var es []packEntry
			_, e = s.segs.rotate(func(q uint64, entries []packEntry, _ int64) bool {
				seq, es = q, slices.Clone(entries)
				return false
			})
			mustOK(t, e)
			if len(es) == 0 || seq == 0 {
				t.Fatal("no open segment for control")
			}
			id := segID(seq, es[0].v2)
			idx := slices.IndexFunc(st.packs, func(p packInfo) bool { return p.open && p.id == id })
			if idx < 0 {
				t.Fatal("open segment missing")
			}
			opened = testPack(packUsage{idx: int32(idx), ID: id, tier: tierHot}, es)
			if sealed < 14 || opened != 14 {
				t.Fatal("missing sealed/open lanes", sealed, opened)
			}
			t.Logf("MA4170 native exact: %s sealed=%d open=%d", kind, sealed, opened)
		})
	}
}

func TestMA4170RepackRegression(t *testing.T) {
	ma4170Enabled.Store(true)
	defer ma4170Enabled.Store(false)
	t.Run("default-compress", TestDF72DefaultPassCompressesRawPacks)
	t.Run("selective-repack", TestDF72RepackRawMinBenefit)
	t.Run("quiet-segment", TestDF72QuietSegmentRotation)
	t.Log("MA4170 repack exact: selected sampler in existing repack and maintenance controls")
}
