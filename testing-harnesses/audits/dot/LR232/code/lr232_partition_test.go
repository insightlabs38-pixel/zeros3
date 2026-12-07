package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
	"math/bits"
	"math/rand"
	"os"
	"slices"
	"testing"
)

const lr232Atom = 8192

type lr232Layout struct {
	count   int
	recipe  []byte
	wire    []byte
	get     func([32]byte) ([]byte, error)
	members []repMember
	plan    *deflateTranslatePlan
}

func lr232Compile(t *testing.T, b, v []byte, spans []int) lr232Layout {
	t.Helper()
	data := map[[32]byte][]byte{}
	emit := func(p []byte) [32]byte { h := sha256.Sum256(p); data[h] = bytes.Clone(p); return h }
	mem := []repMember{}
	at := 0
	for _, end := range spans {
		p := b[at:end]
		mem = append(mem, repMember{Role: repStored, SHA: emit(p), Size: int64(len(p))})
		at = end
	}
	if at != len(b) {
		t.Fatal("partition does not cover source")
	}
	rec, mem2, stats, e := compileDeflateTranslation(t.Context(), b, v, "relative", mem, emit)
	if e != nil || stats.PlannedBlocks == 0 {
		t.Fatal("translation unavailable", e)
	}
	obj := repObject{Kind: repKindDeflateTranslate, Size: int64(len(v)), Recipe: rec, Members: mem2}
	w, e := obj.marshal()
	if e != nil {
		t.Fatal(e)
	}
	p, e := parseDeflateTranslate(rec)
	if e != nil {
		t.Fatal(e)
	}
	return lr232Layout{len(mem), rec, w, func(h [32]byte) ([]byte, error) {
		if p, ok := data[h]; ok {
			return p, nil
		}
		return nil, fmt.Errorf("unlisted content")
	}, mem2, p}
}

func lr232Fixed(n, k int) (out []int) {
	for at := 0; at < n; {
		at = min(at+k, n)
		out = append(out, at)
	}
	return
}

// Dynamic program optimizes bytes plus one fetch cost per touched auth part,
// subject to the same member count as 32 KiB fixed. Each row is one atom's
// participation in 64 training requests; unions model exactly one fetch/part.
func lr232Optimize(t *testing.T, masks []uint64, n, parts, fetchCost int) []int {
	t.Helper()
	D := make([][]int, parts+1)
	from := make([][]int, parts+1)
	for k := range D {
		D[k] = make([]int, len(masks)+1)
		from[k] = make([]int, len(masks)+1)
		for j := range D[k] {
			D[k][j] = math.MaxInt / 4
		}
	}
	D[0][0] = 0
	for i := range len(masks) {
		var union uint64
		for j := i + 1; j <= min(i+8, len(masks)); j++ {
			union |= masks[j-1]
			link := bits.OnesCount64(union) * (min(j*lr232Atom, n) - i*lr232Atom + fetchCost)
			for k := 1; k <= parts; k++ {
				if v := D[k-1][i] + link; v < D[k][j] {
					D[k][j] = v
					from[k][j] = i
				}
			}
		}
	}
	var spans []int
	for k, j := parts, len(masks); k > 0; k-- {
		if D[k][j] >= math.MaxInt/4 {
			t.Fatal("no feasible partition")
		}
		spans = append(spans, min(j*lr232Atom, n))
		j = from[k][j]
	}
	slices.Reverse(spans)
	return spans
}

func TestLR232TracePartition(t *testing.T) {
	root := os.Getenv("LR222_INPUT")
	if root == "" {
		t.Fatal("set LR222_INPUT")
	}
	for _, row := range []struct{ family, a, b, ha, hb string }{
		{"lua", "lua-5.4.8.tar.gz", "lua-5.4.9.tar.gz", "4f18ddae154e793e46eeab727c59ef1c0c0c2b744e7b94219710d76f530629ae", "2335b6c582a52654f94612bf10d2f4672805d05329aa6568b1d8cd9e5c6fb8e6"},
		{"nginx", "nginx-1.28.2.tar.gz", "nginx-1.28.3.tar.gz", "20e5e0f2c917acfb51120eec2fba9a4ba4e1e10fd28465067cc87a7d81a829a3", "2c96a946bfb0882a21744ed429770a2123ae1828c7c48665092993ddee91a918"},
	} {
		t.Run(row.family, func(t *testing.T) {
			b, v := lr222Read(t, root, row.a, row.ha), lr222Read(t, root, row.b, row.hb)
			fine, coarse := lr232Fixed(len(b), lr232Atom), lr232Fixed(len(b), 4*lr232Atom)
			dense := lr232Compile(t, b, v, fine)
			sample := func(seed int64, mode string) []int {
				g := rand.New(rand.NewSource(seed))
				out := make([]int, 64)
				for i := range out {
					lo, hi := 0, len(v)-4096
					if mode == "west" && i < 48 {
						hi = len(v) / 5
					}
					if mode == "east" && i < 48 {
						lo = 4 * len(v) / 5
					}
					out[i] = lo + g.Intn(hi-lo)
				}
				return out
			}
			train := sample(3201, "west")
			tests := []struct {
				tag string
				p   []int
			}{{"uniform", sample(3202, "uniform")}, {"west", sample(3203, "west")}, {"drift-east", sample(3204, "east")}}
			masks := make([]uint64, len(fine))
			for i, at := range train {
				out, _, e := dense.plan.readMembersContext(nil, at, 4096, len(dense.recipe), func(j int, h [32]byte) ([]byte, error) {
					if j < dense.count {
						masks[j] |= 1 << i
					}
					return dense.get(h)
				})
				if e != nil || !bytes.Equal(out, v[at:at+4096]) {
					t.Fatal("train mismatch", e)
				}
			}
			for _, lane := range []struct {
				name  string
				spans []int
			}{
				{"uniform8", fine}, {"uniform32", coarse},
				{"trained+0K", lr232Optimize(t, masks, len(b), len(coarse), 0)},
				{"trained+8K", lr232Optimize(t, masks, len(b), len(coarse), 8<<10)},
				{"trained+32K", lr232Optimize(t, masks, len(b), len(coarse), 32<<10)},
			} {
				z := lr232Compile(t, b, v, lane.spans)
				pk := lr220Store(t, z.members, z.get, z.wire, true)
				run := func(at, n int) (out []byte, count, size int) {
					out, _, e := z.plan.readMembersContext(nil, at, n, len(z.recipe), func(i int, h [32]byte) ([]byte, error) {
						p, e := pk.get(h)
						if e == nil && i < z.count {
							count++
							size += len(p)
						}
						return p, e
					})
					if e != nil || !bytes.Equal(out, v[at:at+n]) {
						t.Fatal("packed range mismatch", e)
					}
					return
				}
				run(0, len(v))
				for _, test := range tests {
					var sums, counts []int
					sum, sumN := 0, 0
					for _, at := range test.p {
						_, n, size := run(at, 4096)
						sums = append(sums, size)
						counts = append(counts, n)
						sum += size
						sumN += n
					}
					slices.Sort(sums)
					slices.Sort(counts)
					df0Log(t, "LR232", map[string]any{"family": row.family, "lane": lane.name, "workload": test.tag, "alloc": pk.alloc, "pieces": len(lane.spans), "mean_source_B": sum / len(sums), "mean_count": float64(sumN) / float64(len(sums)), "p95_B": sums[95*len(sums)/100], "p95_count": counts[95*len(counts)/100]})
				}
			}
		})
	}
}
