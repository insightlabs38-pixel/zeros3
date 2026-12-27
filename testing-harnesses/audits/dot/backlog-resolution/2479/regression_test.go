package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
	"math/bits"
	"os"
	"slices"
	"testing"
	"time"
)

func TestBacklogEqualWorkJoint2479(t *testing.T) {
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
			compareJoint2479(t, ev, g, "post-solve")
			// Same candidate graph, actual current physical selections, no solver mutation.
			current := fresh2479(ev, g.currentSel())
			if feasible2479(current) {
				compareJoint2479(t, current, g, "current")
			}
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

func fresh2479(base *rgEval, sel []int32) *rgEval {
	e := newRGEval(base.g, sel)
	e.noRep, e.noCanon, e.noSplice, e.maxBases = base.noRep, base.noCanon, base.noSplice, base.maxBases
	return e
}
func feasible2479(e *rgEval) bool {
	for _, p := range e.g.parts {
		if !e.feasibleAll(p) {
			return false
		}
	}
	return true
}
func compare2479(t *testing.T, a, b *rgEval) {
	t.Helper()
	if !slices.Equal(a.sel, b.sel) || !slices.Equal(a.req, b.req) || !slices.Equal(a.ref, b.ref) || a.bytes != b.bytes || a.writes != b.writes {
		t.Fatalf("state drift req=%v ref=%v bytes=%d/%d writes=%d/%d", slices.Equal(a.req, b.req), slices.Equal(a.ref, b.ref), a.bytes, b.bytes, a.writes, b.writes)
	}
	fa, fb := feasible2479(a), feasible2479(b)
	if fa != fb {
		t.Fatal("feasibility drift")
	}
	if fa && math.Abs(a.objective()-b.objective()) > 1e-6 {
		t.Fatalf("objective drift %.12f %.12f", a.objective(), b.objective())
	}
}
func strictJoint2479(t *testing.T, base *rgEval, g *rgGraph, cap int64) (*rgEval, time.Duration) {
	initial := slices.Clone(base.sel)
	m := fresh2479(base, initial)
	j0 := m.objective()
	best := j0
	bestSel := slices.Clone(initial)
	const reserve int64 = 8
	var states, feasible, groups, skipped int
	var walkWall, oracleWall time.Duration
	start := time.Now()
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
			if initial[x.v] != x.o && m.allowed(x.v, x.o) {
				opts = append(opts, x)
			}
		}
		if !valid || len(opts) == 0 || len(opts) > int(reserve) {
			skipped++
			continue
		}
		groups++
		prev := 0
		for j := 1; j < 1<<len(opts); j++ {
			mask := j ^ (j >> 1)
			nextRollback := int64(bits.OnesCount(uint(mask)))
			if m.evals+1+nextRollback+reserve > cap {
				break
			}
			i := bits.TrailingZeros(uint(prev ^ mask))
			x := opts[i]
			o := initial[x.v]
			if mask&(1<<i) != 0 {
				o = x.o
			}
			st := time.Now()
			m.set(x.v, o)
			f := feasible2479(m)
			states++
			if f {
				feasible++
				j := m.objective()
				if j < best-1 {
					best = j
					bestSel = slices.Clone(m.sel)
				}
			}
			walkWall += time.Since(st)
			st = time.Now()
			compare2479(t, m, fresh2479(base, m.sel))
			oracleWall += time.Since(st)
			prev = mask
		}
		st := time.Now()
		for i := len(opts) - 1; i >= 0; i-- {
			if prev&(1<<i) != 0 {
				m.set(opts[i].v, initial[opts[i].v])
			}
		}
		walkWall += time.Since(st)
		st = time.Now()
		compare2479(t, m, fresh2479(base, initial))
		oracleWall += time.Since(st)
		if m.evals+1+1+reserve > cap {
			break
		}
	}
	st := time.Now()
	var selected int
	for i, v := range bestSel {
		if initial[i] != v {
			m.set(int32(i), v)
			selected++
		}
	}
	walkWall += time.Since(st)
	if m.evals > cap || !feasible2479(m) || m.objective() > j0+1e-6 || !slices.Equal(base.sel, initial) {
		t.Fatal("strict transition or incumbent constraint")
	}
	st = time.Now()
	compare2479(t, m, fresh2479(base, bestSel))
	oracleWall += time.Since(st)
	t.Logf("nominalStock=%d extraStrictCap=%d actualSetTransitions=%d groups=%d skipped=%d subsetStates=%d feasible=%d selected=%d baseline=%f final=%f measuredWalkWall=%s separateFreshOracleWall=%s completeWall=%s", g.pol.MaxEvals, cap, m.evals, groups, skipped, states, feasible, selected, j0, m.objective(), walkWall, oracleWall, time.Since(start))
	return m, walkWall
}
func compareJoint2479(t *testing.T, base *rgEval, g *rgGraph, label string) {
	initial := slices.Clone(base.sel)
	stock := fresh2479(base, initial)
	st := time.Now()
	for _, part := range g.parts {
		g.searchJoint(stock, part)
	}
	wall := time.Since(st)
	compare2479(t, stock, fresh2479(base, stock.sel))
	if !feasible2479(stock) || stock.objective() > base.objective()+1e-6 {
		t.Fatal("stock joint not monotone")
	}
	alternative, altWall := strictJoint2479(t, base, g, stock.evals)
	t.Logf("EQUAL_WORK start=%s nominal=%d base=%f stock=%f strict=%f stockTransitions=%d strictTransitions=%d stockWall=%s strictWalkWall=%s stockRetained=%d strictRetained=%d", label, g.pol.MaxEvals, base.objective(), stock.objective(), alternative.objective(), stock.evals, alternative.evals, wall, altWall, stock.retainedBytes(), alternative.retainedBytes())
	if !slices.Equal(base.sel, initial) {
		t.Fatal("same starting incumbent was mutated")
	}
}
