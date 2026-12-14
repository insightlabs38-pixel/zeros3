package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestMA3159ExactLayoutCache(t *testing.T) {
	defer ma3159Mode.Store(0)
	g := &rgGraph{block: 4096}
	g.pol.JointPlacement, g.pol.PackSmall = true, true
	for i := int32(0); i < 256; i++ {
		g.cphys = append(g.cphys, int64(31800+i*311))
		g.cprice = append(g.cprice, int64(18000+i*71))
		g.clen = append(g.clen, int64(16000+i*627))
		g.cpacked = append(g.cpacked, i%2 == 0)
		g.layoutOrder = append(g.layoutOrder, i)
	}
	var ev [3]*rgEval
	var counts [3]int64
	for m := range ev {
		ma3159Mode.Store(uint32(m))
		ev[m] = &rgEval{g: g, ref: make([]int32, 256)}
		ev[m].addComps(&rgOpt{comps: []int32{0}}, 1)
		_, _ = ev[m].projectedPackBytes()
	}
	for i := 0; i < 192; i++ {
		var physical [3]int64
		var writes [3]int64
		for m, e := range ev {
			ma3159Mode.Store(uint32(m))
			ma3159Scans.Store(0)
			e.meta += int64(41 + i)
			if m == 0 {
				e.layoutValid = false
			} // same conservative handling as updMeta
			switch i % 3 {
			case 1:
				o := &rgOpt{comps: []int32{0}}
				e.addComps(o, -1)
				e.addComps(o, 1)
			case 2:
				e.addComps(&rgOpt{comps: []int32{int32(i)}}, 1)
			}
			physical[m], writes[m] = e.projectedPackBytes()
			counts[m] += ma3159Scans.Load()
		}
		if physical[0] != physical[1] || physical[1] != physical[2] || writes[0] != writes[1] || writes[1] != writes[2] {
			t.Fatalf("forecast changed under exact mode change %d: %v %v", i, physical, writes)
		}
	}
	if counts != [3]int64{192, 128, 64} {
		t.Fatalf("control lanes weren't exercised: %v", counts)
	}
	t.Logf("MA3159 exact forecast controls=192 scans=%v", counts)
}

func TestMA3159PartitionedSolve(t *testing.T) {
	defer ma3159Mode.Store(0)
	l := newAuthLab(t)
	for f := range 7 {
		body := b5Text(uint64(3139+f), 168<<10)
		for i := range 5 {
			l.put(fmt.Sprintf("family-%02d/object", f), body)
			body = b5Mutate(body, uint64(f*37+i), 4)
		}
	}
	l.reclaim()
	for _, weight := range []float64{0, .20} {
		p := df24NoCache(df3Policy("joint-no-cohort"))
		p.Candidates = 5
		p.MaxEvals = 256
		p.MigrationWeight = weight
		p.Oracle = false
		var wantState OptimizeState
		var wantSel []int32
		var wantSignature [32]byte
		var baseline int64
		for _, m := range []uint32{0, 1, 2} {
			ma3159Mode.Store(m)
			g := df24Graph(t, l.s, p)
			g.partition()
			if len(g.parts) == 0 || len(g.layoutOrder) == 0 {
				t.Fatal("layout partition not exercised")
			}
			sign := df24Sig(g)
			ma3159Scans.Store(0)
			ma3159Hits.Store(0)
			ma3159PeakWords.Store(0)
			ev, _ := g.solve("global", g.pol.ReadWeight)
			report := ev.state("global", false)
			scans, hits, words := ma3159Scans.Load(), ma3159Hits.Load(), ma3159PeakWords.Load()
			if report.LayoutBytes <= 0 || scans < 2 {
				t.Fatal("no real layout forecasts")
			}
			if m == 0 {
				wantState = report
				wantSel = append([]int32(nil), ev.sel...)
				wantSignature = sign
				baseline = scans
			} else if !reflect.DeepEqual(report, wantState) || !reflect.DeepEqual(ev.sel, wantSel) || sign != wantSignature || scans > baseline {
				t.Fatalf("forecast decision changed weight=%f mode=%d scans=%d", weight, m, scans)
			}
			t.Logf("MA3159_LANE weight=%.2f mode=%d scans=%d hits=%d bit_words=%d layout=%d", weight, m, scans, hits, words, report.LayoutBytes)
			g.close()
		}
	}
	l.close()
	l.open()
	l.exact("MA3159 unchanged partitioned fixture")
	t.Log("MA3159 exact partitioned current arms=6")
}
