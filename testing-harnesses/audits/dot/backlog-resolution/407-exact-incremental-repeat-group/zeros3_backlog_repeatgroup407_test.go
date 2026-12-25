package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"testing"
	"time"
)

type rg407Member struct {
	pack int
	cost float64
}
type rg407Cell struct{ members []rg407Member }

func rg407Exact(costs []map[uint64]float64, dead, size []int64) (bool, int) {
	// Every sum and difference of nonnegative dyadic terms is exact if
	// scaled integer magnitude of their complete sum is < 2^53.
	for k := 0; k <= 32; k++ {
		var sum float64
		good := true
		for _, m := range costs {
			for _, c := range m {
				x := math.Ldexp(c, k)
				if x < 0 || math.IsNaN(x) || math.IsInf(x, 0) || x != math.Trunc(x) || x >= 1<<53 || sum+x >= 1<<53 {
					good = false
					break
				}
				sum += x
			}
			if !good {
				break
			}
		}
		if !good {
			continue
		}
		var sizes float64
		for i, d := range dead {
			if d < 0 || size[i] <= 0 || size[i] >= 1<<53 {
				good = false
				break
			}
			sizes += float64(size[i])
			if sizes >= 1<<53 {
				good = false
				break
			}
			x := math.Ldexp(float64(d), k)
			if x >= 1<<53 || sum+x >= 1<<53 {
				good = false
				break
			}
			sum += x
		}
		if good {
			return true, k
		}
	}
	return false, 0
}

// Reference only. Exact native behavior fallback if any arithmetic could
// round differently; native comparisons and tie ordering are unchanged.
func rg407Incremental(costs []map[uint64]float64, dead, size []int64, fixed []bool) ([]bool, []float64, bool, int) {
	ok, k := rg407Exact(costs, dead, size)
	if !ok {
		in, g := repeatGroup(costs, dead, size, fixed)
		return in, g, false, k
	}
	n := 0
	in := make([]bool, len(costs))
	gain := make([]float64, len(costs))
	cells := make(map[uint64]*rg407Cell)
	var read, freed, saved float64
	for i, m := range costs {
		in[i] = true
		gain[i] = float64(dead[i])
		if !fixed[i] {
			n++
			read += float64(size[i])
			freed += float64(dead[i])
		}
		for h, c := range m {
			x := cells[h]
			if x == nil {
				x = &rg407Cell{}
				cells[h] = x
			}
			x.members = append(x.members, rg407Member{i, c})
		}
	}
	if n == 0 {
		return in, make([]float64, len(costs)), true, k
	}
	for _, x := range cells {
		sort.Slice(x.members, func(i, j int) bool {
			a, b := x.members[i], x.members[j]
			if a.cost == b.cost {
				return a.pack < b.pack
			}
			return a.cost > b.cost
		})
		for i, m := range x.members {
			if i == 0 {
				if len(x.members) > 1 {
					gain[m.pack] += x.members[1].cost
				}
			} else {
				saved += m.cost
				gain[m.pack] += m.cost
			}
		}
	}
	top := func(x *rg407Cell) (a, b rg407Member) {
		a.pack, b.pack = -1, -1
		for _, m := range x.members {
			if !in[m.pack] {
				continue
			}
			if a.pack < 0 {
				a = m
			} else {
				b = m
				break
			}
		}
		return
	}
	for n > 0 {
		worst, least := -1, math.MaxFloat64
		for i, g := range gain {
			if in[i] && !fixed[i] {
				if r := g / float64(size[i]); r < least {
					worst, least = i, r
				}
			}
		}
		if least >= sketchMinGain && saved+freed >= archiveMinBenefit*read && saved >= sketchMinRepeats*read {
			break
		}
		// Native leaves the gain of a removed pack frozen at the prior step.
		if n == 1 {
			in[worst] = false
			break
		}
		for h, c := range costs[worst] {
			x := cells[h]
			a, b := top(x)
			if a.pack == worst {
				saved -= b.cost
				if b.pack >= 0 {
					gain[b.pack] -= b.cost
					for _, m := range x.members {
						if in[m.pack] && m.pack != a.pack && m.pack != b.pack {
							gain[b.pack] += m.cost
							break
						}
					}
				}
			} else {
				saved -= c
				if b.pack == worst {
					gain[a.pack] -= b.cost
					for _, m := range x.members {
						if in[m.pack] && m.pack != a.pack && m.pack != b.pack {
							gain[a.pack] += m.cost
							break
						}
					}
				}
			}
		}
		in[worst] = false
		n--
		read -= float64(size[worst])
		freed -= float64(dead[worst])
	}
	return in, gain, true, k
}
func TestBacklogRepeatGroup407(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	ids := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "acf2bf82de896654b4f975ba9620f85de9106e7e", "6a8f18084021014b79f5b379c56c77554baa746e"}
	var srcs [][]byte
	for _, id := range ids {
		b, e := os.ReadFile(filepath.Join(root, "wholetrace47", "corpus", id+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		srcs = append(srcs, b)
	}
	for _, name := range []string{"ingest84/corpus/real-cldr-crd-concat", "ext94/exact-image-cache/a3.ext4.gz", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"} {
		b, e := os.ReadFile(filepath.Join(root, name))
		if e != nil {
			t.Fatal(e)
		}
		srcs = append(srcs, b)
	}
	costs := []map[uint64]float64{}
	size := []int64{}
	dead := []int64{}
	fix := []bool{}
	for i := range 32 {
		b := srcs[i%len(srcs)]
		off := (i / len(srcs)) * 734003
		off %= len(b) - (1 << 20)
		data := b[off : off+(1<<20)]
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		rows := map[[32]byte][]byte{}
		var batch []compactCandidate
		c := newCDCChunker(bytes.NewReader(data))
		for {
			v, e := c.nextView()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatal(e)
			}
			h := sha256.Sum256(v)
			if rows[h] == nil {
				rows[h] = bytes.Clone(v)
				batch = append(batch, compactCandidate{sum: h, size: int64(len(v))})
			}
		}
		c.release()
		p, _, e := s.stagePack(tierHot, batch, func(h [32]byte) ([]byte, error) { return rows[h], nil }, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
		if e != nil {
			t.Fatal(e)
		}
		info, entries, e := verifyPackFile(p)
		if e != nil {
			t.Fatal(e)
		}
		info, e = s.publishPack(tierHot, p, entries)
		if e != nil {
			t.Fatal(e)
		}
		st := s.packSnap()
		idx := slices.IndexFunc(st.packs, func(p packInfo) bool { return p.id == info.id })
		if idx < 0 {
			t.Fatal("missing pack")
		}
		k, e := st.sketch(packUsage{idx: int32(idx), ID: info.id, tier: tierHot}, .875)
		if e != nil {
			t.Fatal(e)
		}
		m := map[uint64]float64{}
		for _, seg := range k.segs {
			m[seg.h] += float64(seg.cost)
		}
		costs = append(costs, m)
		size = append(size, info.size)
		dead = append(dead, 0)
		fix = append(fix, false)
		t.Logf("native pack=%s size=%d records=%d segments=%d unique=%d", info.id, info.size, len(k.recs), len(k.segs), len(m))
		s.Close()
	}
	for _, n := range []int{8, 16, 32} {
		for _, mode := range []string{"mixed", "fixed", "dead"} {
			d := slices.Clone(dead[:n])
			f := slices.Clone(fix[:n])
			if mode == "fixed" {
				f[0], f[1] = true, true
			}
			if mode == "dead" {
				for i := range d {
					d[i] = size[i] / int64(3+i%4)
				}
			}
			a, g := repeatGroup(costs[:n], d, size[:n], f)
			b, h, fast, scale := rg407Incremental(costs[:n], d, size[:n], f)
			if !slices.Equal(a, b) || !slices.Equal(g, h) {
				t.Fatal("exact native selection/gain", n, mode, a, b, g, h)
			}
			for rep := range 3 {
				for j := range 2 {
					which := (rep + j) % 2
					var x, y runtime.MemStats
					runtime.ReadMemStats(&x)
					at := time.Now()
					for range 10 {
						if which == 0 {
							a, g = repeatGroup(costs[:n], d, size[:n], f)
						} else {
							b, h, fast, scale = rg407Incremental(costs[:n], d, size[:n], f)
						}
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&y)
					if !slices.Equal(a, b) || !slices.Equal(g, h) {
						t.Fatal("rotated exact selection/gain")
					}
					t.Logf("packs=%d mode=%s rep=%d incremental=%t exact_fast=%t scale=%d wall=%s alloc=%d selected=%d", n, mode, rep, which == 1, fast, scale, wall, y.TotalAlloc-x.TotalAlloc, len(slices.DeleteFunc(slices.Clone(a), func(v bool) bool { return !v })))
				}
			}
		}
	}
	// IEEE non-dyadic guard: ordinary fallback must be selected.
	_, _, fast, _ := rg407Incremental([]map[uint64]float64{{1: .1}, {1: .2}}, []int64{0, 0}, []int64{1, 1}, []bool{false, false})
	if fast {
		t.Fatal("nonexact arithmetic admitted")
	}
}

func TestBacklogRepeatGroup407Properties(t *testing.T) {
	rng := rand.New(rand.NewPCG(407, 151))
	for x := range 1200 {
		n := 1 + rng.IntN(16)
		costs := make([]map[uint64]float64, n)
		dead := make([]int64, n)
		size := make([]int64, n)
		fixed := make([]bool, n)
		for i := range costs {
			m := map[uint64]float64{}
			for range rng.IntN(25) {
				m[uint64(rng.IntN(50))] = float64(rng.IntN(10000)) / 64
			}
			costs[i] = m
			size[i] = int64(1 + rng.IntN(20000))
			dead[i] = int64(rng.IntN(int(size[i])))
			fixed[i] = rng.IntN(4) == 0
		}
		a, g := repeatGroup(costs, dead, size, fixed)
		b, h, fast, _ := rg407Incremental(costs, dead, size, fixed)
		if !fast || !slices.Equal(a, b) || !slices.Equal(g, h) {
			t.Fatal("exact native property", x, a, b, g, h)
		}
	}
}
