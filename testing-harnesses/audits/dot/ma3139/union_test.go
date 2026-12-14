//go:build linux

package main

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"testing"
)

func TestMA3139ExactUnionForecast(t *testing.T) {
	defer func() { ma3139Selective = false }()
	for _, dense := range []bool{false, true} {
		g := &rgGraph{block: 4096}
		g.pol.PackSmall = true
		g.pol.JointPlacement = true
		for c := int32(0); c < 512; c++ {
			g.cphys = append(g.cphys, 10000+int64(c)*80)
			g.cprice = append(g.cprice, g.cphys[c])
			g.clen = append(g.clen, 16704+int64(c)*63)
			g.cpacked = append(g.cpacked, c%2 == 0)
			g.layoutOrder = append(g.layoutOrder, c)
		}
		e0, e1 := &rgEval{g: g, ref: make([]int32, 512)}, &rgEval{g: g, ref: make([]int32, 512)}
		rng := rand.New(rand.NewPCG(3139, 858))
		var scans [2]int64
		for i := 0; i < 640; i++ {
			op := &rgOpt{comps: []int32{rng.Int32N(512)}}
			d := int32(1)
			if dense {
				end := rng.Int32N(32) + 8
				for j := int32(0); j < end; j++ {
					op.comps = append(op.comps, j)
				}
			} else if i%2 == 1 {
				op.comps = []int32{int32(i/2) % 512}
				d = -1
			} else {
				op.comps = []int32{int32(i/2) % 512}
			}
			if i%37 == 0 {
				e0.meta, e1.meta = int64(i*12), int64(i*12)
				e0.layoutValid, e1.layoutValid = false, false
			}
			var metric [2][2]int64
			for j, e := range []*rgEval{e0, e1} {
				ma3139Selective = j != 0
				ma3139Scans.Store(0)
				e.addComps(op, d)
				metric[j][0], metric[j][1] = e.projectedPackBytes()
				scans[j] += ma3139Scans.Load()
			}
			if metric[0] != metric[1] || e0.bytes != e1.bytes {
				t.Fatal("cost changed", dense, i, metric)
			}
		}
		if dense && scans[1] >= scans[0] || !dense && scans[1] != scans[0] {
			t.Fatal("unqualified shape", dense, scans)
		}
		t.Logf("MA3139_ORACLE dense=%v points=640 old_scans=%d selective_scans=%d", dense, scans[0], scans[1])
	}
}

func TestMA3139ActualJointPlanner(t *testing.T) {
	defer func() { ma3139Selective = false }()
	l := newAuthLab(t)
	for f := range 7 {
		body := b5Text(uint64(3139+f), 168<<10)
		for i := range 5 {
			l.put(fmt.Sprintf("family-%02d/object", f), body)
			body = b5Mutate(body, uint64(f*37+i), 4)
		}
	}
	l.reclaim()
	for _, w := range []float64{0, .20} {
		p := df24NoCache(df3Policy("joint-no-cohort"))
		p.Candidates = 5
		p.MigrationWeight = w
		p.Oracle = false
		var sig [32]byte
		var opts []int32
		var state OptimizeState
		var reference int64
		for _, arm := range []bool{false, true} {
			ma3139Selective = arm
			g := df24Graph(t, l.s, p)
			sg := df24Sig(g)
			ma3139Scans.Store(0)
			e, _ := g.solve("global", g.pol.ReadWeight)
			report := e.state("global", false)
			calls := ma3139Scans.Load()
			if calls == 0 {
				t.Fatal("none of the actual forecasts were priced")
			}
			if !arm {
				sig, opts, state, reference = sg, append([]int32(nil), e.sel...), report, calls
			} else if sig != sg || !reflect.DeepEqual(opts, e.sel) || !reflect.DeepEqual(state, report) || calls > reference {
				t.Fatal("joint solve or scan count changed", w, reference, calls)
			}
			t.Logf("MA3139_NATIVE weight=%.2f candidate=%v forecasts=%d selected_bytes=%d", w, arm, calls, report.LayoutBytes)
			g.close()
		}
	}
	l.close()
	l.open()
	l.exact("MA3139 current objects")
	t.Log("MA3139 exact real joint planner pairs=2")
}
