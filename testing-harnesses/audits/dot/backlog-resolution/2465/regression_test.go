package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/bits"
	"os"
	"slices"
	"testing"
	"time"
)

func TestBacklogBudgetedJoint2465(t *testing.T) {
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
		if cap == 64 || cap == 256 || cap == 1024 {
			boundedJoint2465(t, ev, g)
		}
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

func boundedJoint2465(t *testing.T, base *rgEval, g *rgGraph) {
	start := time.Now()
	j0 := base.objective()
	const bound = 8
	var eligible, skipped, visited, feasible, unconstrainedReject, missed int
	bestBy := make([]float64, bound+1)
	for i := range bestBy {
		bestBy[i] = j0
	}
	for _, grp := range g.joint {
		var opts []rgJointIn
		seen := map[int32]bool{}
		valid := true
		for _, x := range grp {
			if x.v < 0 || int(x.v) >= len(g.nodes) || x.o < 0 || int(x.o) >= len(g.nodes[x.v].opts) || seen[x.v] {
				valid = false
				break
			}
			seen[x.v] = true
			if base.sel[x.v] != x.o && base.allowed(x.v, x.o) {
				opts = append(opts, x)
			}
		}
		if !valid || len(opts) == 0 || len(opts) > bound {
			skipped++
			continue
		}
		eligible++
		best := j0
		bestCount := 0
		local := make([]float64, bound+1)
		for i := range local {
			local[i] = j0
		}
		for mask := 1; mask < 1<<len(opts); mask++ {
			count := bits.OnesCount(uint(mask))
			sel := slices.Clone(base.sel)
			for i, x := range opts {
				if mask&(1<<i) != 0 {
					sel[x.v] = x.o
				}
			}
			ev := newRGEval(g, sel)
			ev.noRep, ev.noCanon, ev.noSplice, ev.maxBases = base.noRep, base.noCanon, base.noSplice, base.maxBases
			visited++
			ok := true
			for _, p := range g.parts {
				if !ev.feasibleAll(p) {
					ok = false
					break
				}
			}
			if !ok {
				continue
			}
			feasible++
			j := ev.objective()
			if j < best {
				best, bestCount = j, count
			}
			for k := count; k <= bound; k++ {
				if j < local[k] {
					local[k] = j
				}
				if j < bestBy[k] {
					bestBy[k] = j
				}
			}
		}
		for k := 1; k < bestCount; k++ {
			unconstrainedReject++
			if local[k] < j0-1 {
				missed++
			}
		}
	}
	t.Logf("cap=%d base=%f groups=%d skipped=%d subsetStates=%d feasible=%d unconstrainedBestOverCardinality=%d ofThoseFeasibleImprovements=%d bestWithinK=%v wall=%s", g.pol.MaxEvals, j0, eligible, skipped, visited, feasible, unconstrainedReject, missed, bestBy, time.Since(start))
	if base.objective() != j0 {
		t.Fatal("base mutated")
	}
}
