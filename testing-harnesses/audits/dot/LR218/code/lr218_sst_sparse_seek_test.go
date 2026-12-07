package main

import (
	"fmt"
	"math/rand"
	"slices"
	"sort"
	"testing"
	"time"
)

type lr218Mark struct{ physical, records uint64 }
type lr218Block struct{ physical, records uint32 }
type lr218Result struct {
	ordinal int
	first   lr218Mark
}

func lr218Checkpoints(b []lr218Block, stride int) ([]lr218Mark, lr218Mark) {
	marks := make([]lr218Mark, 0, (len(b)+stride-1)/stride)
	var cur lr218Mark
	for i, r := range b {
		if i%stride == 0 {
			marks = append(marks, cur)
		}
		cur.physical += uint64(r.physical)
		cur.records += uint64(r.records)
	}
	return marks, cur
}
func lr218Search(b []lr218Block, marks []lr218Mark, total lr218Mark, stride int, off uint64, interp bool) (lr218Result, int, bool) {
	if off >= total.physical {
		return lr218Result{len(b), total}, 0, false
	}
	var p int
	tried, fallback := 0, false
	if len(marks) > 0 {
		low, high := 0, len(marks)
		if interp {
			// Multiplication bounded by native SST block and byte budgets.
			g := int(off * uint64(len(marks)) / total.physical)
			g = min(len(marks)-1, g)
			tried++
			switch {
			case marks[g].physical > off:
				high = g
				fallback = true
			case g+1 == len(marks):
				low = g
				high = g + 1
			default:
				tried++
				if marks[g+1].physical <= off {
					low = g + 1
					fallback = true
				} else {
					low = g
					high = g + 1
				}
			}
		}
		p = low + sort.Search(high-low, func(i int) bool { tried++; return marks[low+i].physical > off }) - 1
	}
	i, cur := 0, lr218Mark{}
	if len(marks) > 0 {
		i = p * stride
		cur = marks[p]
	}
	for i < len(b) {
		tried++
		next := cur.physical + uint64(b[i].physical)
		if next > off {
			break
		}
		cur.physical = next
		cur.records += uint64(b[i].records)
		i++
	}
	return lr218Result{i, cur}, tried, fallback
}
func TestLR218SparseSSTSeekGeometry(t *testing.T) {
	var real []lr218Block
	for _, f := range ma434Cases(t) {
		c := ma434Call(t, f)
		if c.Rep.Kind != repKindSST {
			continue
		}
		_, rec, e := repSCsstParse(c)
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range rec.Blocks {
			real = append(real, lr218Block{uint32(r.CSize) + repSStrailerLen, r.Entries})
		}
	}
	if len(real) == 0 {
		t.Fatal("missing tracked SST foundations")
	}
	t.Logf("LR218 tracked native SST data blocks %d; large native-shaped cohorts bootstrap these geometries", len(real))
	rng := rand.New(rand.NewSource(218))
	for _, shape := range []string{"native-small", "native-resampled", "uniform", "log-skew", "tiled-shifts"} {
		for _, n := range []int{1024, 32768, 65536} {
			if shape == "native-small" && n != 1024 {
				continue
			}
			q := make([]lr218Block, n)
			for i := range q {
				switch shape {
				case "native-resampled":
					q[i] = real[rng.Intn(len(real))]
				case "uniform":
					q[i] = lr218Block{4096 + uint32(rng.Intn(33)), 64}
				case "log-skew":
					q[i] = lr218Block{5 + 1<<rng.Intn(19), uint32(rng.Intn(64))}
				case "tiled-shifts":
					q[i] = lr218Block{uint32(32 + (i/(n/16))*(i/(n/16))*1536), uint32(i % 53)}
				}
			}
			if shape == "native-small" {
				q = real
			}
			start := time.Now()
			full, total := lr218Checkpoints(q, 1)
			baselineBuild := time.Since(start)
			var offsets []uint64
			for i := range 2400 {
				off := rng.Uint64() % total.physical
				if i%9 == 0 {
					off = full[rng.Intn(len(full))].physical
				}
				offsets = append(offsets, off)
			}
			offsets = append(offsets, 0, total.physical, total.physical+17)
			for _, stride := range []int{0, 1, 8, 32, 128} {
				start := time.Now()
				var marks []lr218Mark
				if stride != 0 {
					marks, _ = lr218Checkpoints(q, stride)
				}
				build := time.Since(start)
				for _, interp := range []bool{false, true} {
					if stride == 0 && interp {
						continue
					}
					var probes []int
					falls := 0
					start = time.Now()
					for _, off := range offsets {
						got, checks, fallback := lr218Search(q, marks, total, stride, off, interp)
						var want lr218Result
						if off >= total.physical {
							want = lr218Result{len(q), total}
						} else {
							i := sort.Search(len(full), func(j int) bool { return full[j].physical > off }) - 1
							want = lr218Result{i, full[i]}
						}
						if got != want {
							t.Fatal(shape, n, off, stride, interp, got, want)
						}
						probes = append(probes, checks)
						if fallback {
							falls++
						}
					}
					elapsed := time.Since(start)
					slices.Sort(probes)
					t.Logf("LR218 shape=%s n=%d stride=%d interpolation=%t marks_B=%d p50_checks=%d p99_checks=%d fallback=%d queries=%d build_us=%d approx_query_and_proof_ns=%d full_build_us=%d %s",
						shape, len(q), stride, interp, 16*len(marks), probes[len(probes)/2], probes[99*(len(probes)-1)/100], falls, len(probes), build.Microseconds(), elapsed.Nanoseconds()/int64(len(probes)), baselineBuild.Microseconds(), fmt.Sprintf("exact"))
				}
			}
		}
	}
}
