package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"
)

func TestBacklogHolderSequence2461(t *testing.T) {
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
	panel2461(t, "initialCDC", ec, g.parts)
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
		panel2461(t, fmt.Sprint(cap), ev, g.parts)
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

func holderDecimal2461(hs []int32) string {
	var scratch [64]byte
	b := append(scratch[:0], '[')
	for i, v := range hs {
		if i > 0 {
			b = append(b, ' ')
		}
		b = strconv.AppendInt(b, int64(v), 10)
	}
	return string(append(b, ']'))
}

type holderEntry2461 struct{ hs []int32 }

func holderHash2461(hs []int32) uint64 {
	h := uint64(14695981039346656037)
	for _, v := range hs {
		h ^= uint64(uint32(v))
		h *= 1099511628211
	}
	return h ^ uint64(len(hs))
}
func holderGroups2461(holders map[int32][]int32, mode int) (map[string][]int32, int) {
	groups := map[string][]int32{}
	var unique map[uint64][]holderEntry2461
	if mode == 2 {
		unique = make(map[uint64][]holderEntry2461)
	}
	formatted := 0
	for _, hs := range holders {
		if len(hs) < 2 || len(hs) > 64 {
			continue
		}
		if mode == 2 {
			h := holderHash2461(hs)
			exists := false
			for _, e := range unique[h] {
				if slices.Equal(e.hs, hs) {
					exists = true
					break
				}
			}
			if exists {
				continue
			}
			unique[h] = append(unique[h], holderEntry2461{hs})
		}
		var k string
		if mode == 0 {
			k = fmt.Sprint(hs)
		} else {
			k = holderDecimal2461(hs)
		}
		formatted++
		groups[k] = hs
	}
	return groups, formatted
}
func panel2461(t *testing.T, label string, e *rgEval, parts [][]int32) {
	total, eligible, unique := 0, 0, 0
	var holderMaps []map[int32][]int32
	for _, part := range parts {
		holders := map[int32][]int32{}
		for _, v := range part {
			if o := e.opt(v); o.kind == rgCDC || o.kind == rgKeep && len(o.bases) == 0 {
				for _, c := range o.comps {
					holders[c] = append(holders[c], v)
				}
			}
		}
		stock, count := holderGroups2461(holders, 0)
		total += len(holders)
		eligible += count
		unique += len(stock)
		keys := slices.Sorted(maps.Keys(stock))
		for _, mode := range []int{1, 2} {
			candidate, _ := holderGroups2461(holders, mode)
			if !slices.Equal(keys, slices.Sorted(maps.Keys(candidate))) {
				t.Fatal("lexical group order")
			}
			for _, k := range keys {
				if !slices.Equal(stock[k], candidate[k]) {
					t.Fatal("exact holders")
				}
			}
		}
		holderMaps = append(holderMaps, holders)
	}
	t.Logf("state=%s holders=%d eligible=%d distinct=%d", label, total, eligible, unique)
	if eligible == 0 {
		return
	}
	for round := 0; round < 3; round++ {
		for arm := 0; arm < 3; arm++ {
			mode := (arm + round) % 3
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			start := time.Now()
			count := 0
			sum := 0
			for range 200 {
				for _, m := range holderMaps {
					g, n := holderGroups2461(m, mode)
					sum += len(g)
					count += n
				}
			}
			wall := time.Since(start)
			runtime.ReadMemStats(&after)
			if sum != unique*200 {
				t.Fatal("distinct count changed")
			}
			t.Logf("state=%s round=%d mode=%d formatted=%d wall=%s alloc=%d", label, round, mode, count, wall, after.TotalAlloc-before.TotalAlloc)
		}
	}
}
