package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type tuple5580 struct{ a, b, n int }

func cmp5580(a, b tuple5580) int {
	if a.a != b.a {
		return a.a - b.a
	}
	if a.b != b.b {
		return a.b - b.b
	}
	return a.n - b.n
}
func oracle5580(g graph5565, seeds []int, H int) []tuple5580 {
	var out []tuple5580
	for _, s := range seeds {
		d := map[int]int{}
		front := []int{s}
		for n := 1; n <= H && len(front) > 0; n++ {
			var next []int
			for _, v := range front {
				for _, e := range g.g[v] {
					if d[e.to] == 0 {
						d[e.to] = n
						next = append(next, e.to)
					}
				}
			}
			front = next
		}
		for v, n := range d {
			out = append(out, tuple5580{g.ids[s], g.ids[v], n})
		}
	}
	slices.SortFunc(out, cmp5580)
	return out
}
func hopStats5580(b *BagStats) (int64, int64) {
	if b == nil {
		return 0, 0
	}
	var r, h int64
	if b.Op == "hop" {
		r, h = b.Read, b.Built
	}
	for _, c := range b.Inputs {
		x, y := hopStats5580(c)
		r += x
		h += y
	}
	return r, h
}
func TestNativeFinalHopPolicy5580(t *testing.T) {
	graph := load5565(os.Getenv("ZS_FLIGHT5565"))
	if len(graph.g) != 3214 || graph.edges != 36906 {
		t.Fatal("source")
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	r := graph5565Build(t, s, graph, "int64")
	if _, e = s.AdjCreate(AdjacencyDef{Source: r.ID}, AdjRefreshOptions{}); e != nil {
		t.Fatal(e)
	}
	oldF, oldP := gtForce, gtFinalHopNear
	defer func() { gtForce, gtFinalHopNear = oldF, oldP }()
	high, random := make([]int, len(graph.ids)), make([]int, len(graph.ids))
	for i := range high {
		high[i], random[i] = i, i
	}
	slices.SortFunc(high, func(a, b int) int {
		if len(graph.g[a]) != len(graph.g[b]) {
			return len(graph.g[b]) - len(graph.g[a])
		}
		return a - b
	})
	rng := rand.New(rand.NewPCG(5580, 263))
	rng.Shuffle(len(random), func(a, b int) { random[a], random[b] = random[b], random[a] })
	type result struct {
		read, held, peak, ns int64
		rows                 int
	}
	var better, worse, equal int
	for mode, order := range [][]int{random, high} {
		for _, n := range []int{1, 4, 16, 64} {
			for _, cap := range []int{2, 3} {
				seeds := order[:n]
				want := oracle5580(graph, seeds, cap)
				var ids []string
				for _, v := range seeds {
					ids = append(ids, strconv.Itoa(graph.ids[v]))
				}
				sql := fmt.Sprintf(`SELECT * FROM GRAPH_TABLE (g MATCH p = ANY SHORTEST (a)-[e]->{1,%d}(b) WHERE a._id IN (%s) COLUMNS (a._id AS src, b._id AS dst, path_length(p) AS n))`, cap, strings.Join(ids, ","))
				req := &SQLRequest{Version: 1, SQL: sql, From: map[string]SQLFrom{"g": {Records: r.ID, Generation: r.Gen}}, Memory: 128 << 20}
				var base result
				for _, on := range []bool{false, true} {
					gtFinalHopNear = on
					gtForce = 0
					var got []tuple5580
					start := time.Now()
					end, e := s.SQL(t.Context(), req, func(*SQLHead) error { return nil }, func(b []byte) error {
						var v []int
						if e := json.Unmarshal(b, &v); e != nil {
							return e
						}
						if len(v) != 3 {
							return fmt.Errorf("row")
						}
						got = append(got, tuple5580{v[0], v[1], v[2]})
						return nil
					})
					ns := time.Since(start).Nanoseconds()
					if e != nil {
						t.Fatal("native SQL source", mode, n, cap, e)
					}
					slices.SortFunc(got, cmp5580)
					if !slices.Equal(got, want) || end.Rows != int64(len(want)) {
						t.Fatal("exact real pattern", mode, n, cap, len(got), len(want))
					}
					var stats sqlStats
					if e = json.Unmarshal(end.Stats, &stats); e != nil {
						t.Fatal(e)
					}
					read, held := hopStats5580(stats.Plan)
					if read == 0 && len(want) > 0 {
						t.Fatal("hop stats not present", string(end.Stats))
					}
					x := result{read, held, stats.Peak, ns, len(got)}
					t.Logf("mode%d seeds%d cap%d deferred%t rows%d hopRead%d hopHeld%d peak%d ns%d", mode, n, cap, on, x.rows, x.read, x.held, x.peak, x.ns)
					if !on {
						base = x
					} else if x.read < base.read {
						better++
					} else if x.read > base.read {
						worse++
					} else {
						equal++
					}
				}
			}
		}
	}
	t.Logf("actual final hop policy panel improved%d worse%d equal%d", better, worse, equal)
	// This is an economic candidate; do not accept a no-op or extra source reads
	// as a general improvement without a subsequent policy refinement.
	if better == 0 {
		t.Fatal("no changed beneficial policy case")
	}
}
