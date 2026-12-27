package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogExactArcDedup2463(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("source"))
	must(s.KeepVersions("source"))
	markers := []string{"func (s *Store) rgBuild(", "func (g *rgGraph) generate(", "func (s *Store) AuthorityOptimize(", "func (s *Store) FileTreeCreate(", "func (s *Store) AuthorityRevertAll(", "func (s *Store) Transact("}
	var mans []manifestV1
	var bodies [][]byte
	for _, owner := range []int{191, 195, 199, 203, 207, 211, 215, 219, 223, 227, 231, 235} {
		raw, e := os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go", owner))
		must(e)
		t.Logf("actual revision DF%d source_sha=%x", owner, sha256.Sum256(raw))
		for i, marker := range markers {
			at := bytes.Index(raw, []byte(marker))
			if at < 0 {
				t.Fatal("missing actual stable marker", owner, marker)
			}
			p := bytes.Clone(raw[at:min(at+(192<<10), len(raw))])
			en, e := s.PutObject("source", fmt.Sprintf("history/%02d/source", i), p, "application/octet-stream", nil)
			must(e)
			m, e := s.readVerifiedManifest(en.manifestUUID, en.manifestSHA256)
			must(e)
			mans = append(mans, m)
			bodies = append(bodies, p)
		}
	}
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{AllowDelta: true, AllowRep: true, Candidates: 6, MinObject: 4096, MaxDepth: 3, MaxBases: 2, Workers: 2, Order: "newest"}, Profile: "mixed", Algorithm: "global", Discovery: "region", MaxEvals: 32768, JointPlacement: true, CohortExchange: true, noPlanCache: true}.norm()
	start := time.Now()
	g, e := s.rgBuild(t.Context(), pol)
	must(e)
	defer g.close()
	must(g.generate(t.Context()))
	g.markSurvivors()
	g.partition()
	cdc := g.currentSel()
	var opts, largest int
	for i, n := range g.nodes {
		opts += len(n.opts)
		for j, o := range n.opts {
			if o.kind == rgCDC {
				cdc[i] = int32(j)
			}
		}
	}
	ec := newRGEval(g, cdc)
	for i, n := range g.nodes {
		if n.live {
			n.cdcRead = ec.readCost(int32(i))
			n.cdcWhole = g.wholeCost(ec, int32(i))
		}
	}
	for _, p := range g.parts {
		largest = max(largest, len(p))
	}
	t.Logf("actual histories=%d nodes=%d opts=%d partitions=%d largest=%d joint_groups=%d prefix_generation=%s", len(mans), len(g.nodes), opts, len(g.parts), largest, len(g.joint), time.Since(start))
	if len(g.nodes) < 32 || opts <= len(g.nodes) {
		t.Fatal("actual native graph not sufficiently diverse")
	}
	arcPanel2463(t, "initialCDC", ec, g.parts)
	var hi []int32
	var highCost float64
	for _, cap := range []int64{65536, 64, 256, 1024, 4096, 16384, 32768, 65536} {
		g.pol.MaxEvals = cap
		start := time.Now()
		ev, _ := g.solve("global", g.pol.ReadWeight)
		wall := time.Since(start)
		for _, p := range g.parts {
			if !ev.feasibleAll(p) {
				t.Fatal("native solver produced infeasible state", cap)
			}
		}
		var selectedJoint int
		for _, grp := range g.joint {
			ok := true
			for _, x := range grp {
				if ev.sel[x.v] != x.o {
					ok = false
					break
				}
			}
			if ok {
				selectedJoint++
			}
		}
		arcPanel2463(t, fmt.Sprint(cap), ev, g.parts)
		cost := ev.objective()
		if cap == 65536 {
			if hi == nil {
				hi = slices.Clone(ev.sel)
				highCost = cost
			} else if !slices.Equal(hi, ev.sel) || highCost != cost {
				t.Fatal("repeated high cap drift")
			}
		}
		t.Logf("nominal_per_partition_cap=%d actual_total_evals=%d objective=%f retained=%d selected_joint=%d wall=%s", cap, ev.evals, cost, ev.retainedBytes(), selectedJoint, wall)
	}
	for i, m := range mans {
		p, e := s.manifestBytes(m)
		must(e)
		if !bytes.Equal(p, bodies[i]) {
			t.Fatal("exact actual history")
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}

func actualEdges2463(e *rgEval, part []int32) []rgEdge {
	g := e.g
	local := map[int32]int{}
	for i, v := range part {
		local[v] = i
	}
	n := len(part)
	holders := map[int32]int{}
	for _, v := range part {
		for _, c := range g.nodes[v].opts[0].comps {
			holders[c]++
		}
	}
	price := func(o *rgOpt) float64 {
		var b float64
		for _, c := range o.comps {
			h := max(1, holders[c]+int(g.ext[c]))
			if o.kind == rgCDC || o.kind == rgKeep && len(o.bases) == 0 {
				b += float64(g.cphys[c]) / float64(h)
			} else {
				b += float64(g.cphys[c])
			}
		}
		return b + float64(o.meta) + g.pol.MigrationWeight*float64(o.write)*b2f(!o.cur)
	}
	var es []rgEdge
	for i, v := range part {
		for o, opt := range g.nodes[v].opts {
			if !e.allowed(v, int32(o)) {
				continue
			}
			switch {
			case opt.kind == rgCDC || len(opt.bases) == 0:
				es = append(es, rgEdge{n, i, price(opt)})
			case len(opt.bases) >= 1:
				if j, ok := local[opt.bases[0]]; ok {
					es = append(es, rgEdge{j, i, price(opt)})
				} else if opt.cur {
					es = append(es, rgEdge{n, i, price(opt)})
				}
			}
		}
	}
	return es
}

type arcKey2463 struct {
	from, to int
	bits     uint64
}

func dedupArcs2463(edges []rgEdge) ([]rgEdge, []int) {
	unique := make([]rgEdge, 0, len(edges))
	ids := make([]int, 0, len(edges))
	seen := make(map[arcKey2463]bool, len(edges))
	for i, e := range edges {
		k := arcKey2463{e.from, e.to, math.Float64bits(e.w)}
		if seen[k] {
			continue
		}
		seen[k] = true
		unique = append(unique, e)
		ids = append(ids, i)
	}
	return unique, ids
}
func arcPanel2463(t *testing.T, label string, e *rgEval, parts [][]int32) {
	var graphs [][]rgEdge
	var sizes []int
	orig, uniq, parallel := 0, 0, 0
	for _, part := range parts {
		edges := actualEdges2463(e, part)
		u, ids := dedupArcs2463(edges)
		orig += len(edges)
		uniq += len(u)
		seen := map[[2]int]bool{}
		for _, edge := range edges {
			if math.IsNaN(edge.w) || math.IsInf(edge.w, 0) {
				t.Fatal("nonfinite outside ablation scope")
			}
			k := [2]int{edge.from, edge.to}
			if seen[k] {
				parallel++
			}
			seen[k] = true
		}
		stock := rgEdmonds(len(part)+1, len(part), edges)
		candidate := rgEdmonds(len(part)+1, len(part), u)
		if (stock == nil) != (candidate == nil) {
			t.Fatal("reachability changed")
		}
		for j, id := range candidate {
			candidate[j] = ids[id]
		}
		if !slices.Equal(stock, candidate) {
			t.Fatalf("original ordered edge IDs changed: %v %v", stock, candidate)
		}
		graphs = append(graphs, edges)
		sizes = append(sizes, len(part))
	}
	t.Logf("state=%s nativeEdges=%d bitwiseUnique=%d parallelEndpointOccurrences=%d", label, orig, uniq, parallel)
	for round := 0; round < 3; round++ {
		for arm := 0; arm < 2; arm++ {
			packed := (arm+round)%2 == 1
			runtime.GC()
			var b, a runtime.MemStats
			runtime.ReadMemStats(&b)
			start := time.Now()
			sum := 0
			for range 100 {
				for i, edges := range graphs {
					if packed {
						u, ids := dedupArcs2463(edges)
						ans := rgEdmonds(sizes[i]+1, sizes[i], u)
						for _, id := range ans {
							sum += ids[id] + 1
						}
					} else {
						ans := rgEdmonds(sizes[i]+1, sizes[i], edges)
						for _, id := range ans {
							sum += id + 1
						}
					}
				}
			}
			wall := time.Since(start)
			runtime.ReadMemStats(&a)
			t.Logf("state=%s round=%d exactDedup=%v originalIdChecksum=%d wall=%s allocation=%d", label, round, packed, sum, wall, a.TotalAlloc-b.TotalAlloc)
		}
	}
}
