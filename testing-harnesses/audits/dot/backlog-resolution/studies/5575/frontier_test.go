package main

import (
	"context"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type trip5575 struct{ v, u, id uint64 }

func cmp5575(a, b trip5575) int {
	if a.v < b.v {
		return -1
	}
	if a.v > b.v {
		return 1
	}
	if a.u < b.u {
		return -1
	}
	if a.u > b.u {
		return 1
	}
	if a.id < b.id {
		return -1
	}
	if a.id > b.id {
		return 1
	}
	return 0
}
func TestNativeGraphFrontier5575(t *testing.T) {
	for _, kind := range []string{"flights", "road"} {
		t.Run(kind, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			var r *RecordsRoot
			var ids []uint64
			if kind == "flights" {
				g := load5565(os.Getenv("ZS_FLIGHT5565"))
				if len(g.g) != 3214 || g.edges != 36906 {
					t.Fatal("source")
				}
				r = graph5565Build(t, s, g, "int64")
				for _, i := range g.ids {
					ids = append(ids, uint64(i))
				}
			} else {
				r, ids, _ = buildRoad5568(t, s, filepath.Join(os.Getenv("ZS_ROAD5556"), "roadNet-PA.txt.gz.subset"), 0)
			}
			g, e := s.GraphOpen(r.ID, r.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer g.Close()
			// Coverage and cardinality are actual native graph source, not planner estimates.
			var oracle []trip5575
			deg := map[uint64]int{}
			start := time.Now()
			a := &gtAdjacent{g: g, dir: GraphOut}
			e = a.all(context.Background(), false, func(v, u, id uint64) error { oracle = append(oracle, trip5575{v, u, id}); deg[v]++; return nil })
			if e != nil {
				t.Fatal(e)
			}
			fullNs := time.Since(start).Nanoseconds()
			slices.SortFunc(oracle, cmp5575)
			byDegree := slices.Clone(ids)
			slices.SortFunc(byDegree, func(a, b uint64) int {
				if deg[a] != deg[b] {
					return deg[b] - deg[a]
				}
				if a < b {
					return -1
				}
				if a > b {
					return 1
				}
				return 0
			})
			random := slices.Clone(ids)
			rng := rand.New(rand.NewPCG(5575, 263))
			rng.Shuffle(len(random), func(i, j int) { random[i], random[j] = random[j], random[i] })
			t.Logf("source%s vertices%d storedEdges%d fullDirectedEmits%d fullNs%d currentThreshold%.1f", kind, len(ids), g.st.n[1], len(oracle), fullNs, float64(g.st.n[1])/16)
			for _, indexed := range []bool{false, true} {
				if indexed {
					if _, e = s.AdjCreate(AdjacencyDef{Source: r.ID}, AdjRefreshOptions{}); e != nil {
						t.Fatal(e)
					}
				}
				near, e := s.gtNearOf(t.Context(), g)
				if e != nil {
					t.Fatal(e)
				}
				if (near.ix != nil) != indexed {
					t.Fatal("actual access", near.way())
				}
				a.near = near
				// Uniform and high-degree first; nested sets track actual incremental
				// cumulative requested records+misses. Compare all source tuples.
				for mode, order := range [][]uint64{random, byDegree} {
					var asked int
					prev := 0
					promoted16, promoted2 := false, false
					for _, n := range []int{16, 64, 256, 512, 1024, 2048, min(len(ids), 4096)} {
						if n <= prev {
							continue
						}
						vs := slices.Clone(order[prev:n])
						slices.Sort(vs)
						selectV := map[uint64]bool{}
						for _, v := range vs {
							selectV[v] = true
						}
						want := []trip5575{}
						for _, p := range oracle {
							if selectV[p.v] {
								want = append(want, p)
							}
						}
						var out []trip5575
						st := time.Now()
						e = a.read(t.Context(), vs, false, func(v, u, id uint64) error { out = append(out, trip5575{v, u, id}); return nil })
						ns := time.Since(st).Nanoseconds()
						if e != nil {
							t.Fatal("native near", e)
						}
						slices.SortFunc(out, cmp5575)
						if !slices.Equal(out, want) {
							t.Fatal("selected native tuples", kind, mode, n, len(out), len(want))
						}
						if !promoted16 && float64(asked+len(vs)) > float64(g.st.n[1])/16 {
							promoted16 = true
						}
						if !promoted2 && float64(asked+len(vs)) > float64(g.st.n[1])/2 {
							promoted2 = true
						}
						asked += len(vs) + len(out)
						t.Logf("source%s indexed%t mode%d cumulativeVertices%d new%d selected%d asked%d nearNs%d whole16%t whole2%t", kind, indexed, mode, n, len(vs), len(out), asked, ns, promoted16, promoted2)
						prev = n
					}
				}
				near.Close()
			}
		})
	}
}
