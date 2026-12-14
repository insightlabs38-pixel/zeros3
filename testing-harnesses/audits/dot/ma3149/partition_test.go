//go:build linux

package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestMA3149PartitionedJointPlanner(t *testing.T) {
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
		p.MaxEvals = 256
		p.MigrationWeight = w
		p.Oracle = false
		var sig [32]byte
		var opts []int32
		var state OptimizeState
		var reference int64
		for _, arm := range []bool{false, true} {
			ma3139Selective = arm
			g := df24Graph(t, l.s, p)
			g.partition()
			if len(g.parts) == 0 || len(g.layoutOrder) == 0 {
				t.Fatal("no live joint-placement partition")
			}
			sg := df24Sig(g)
			ma3139Scans.Store(0)
			e, _ := g.solve("global", g.pol.ReadWeight)
			report := e.state("global", false)
			calls := ma3139Scans.Load()
			if calls < 2 || report.LayoutBytes <= 0 {
				t.Fatal("none of the actual forecasts were priced")
			}
			if !arm {
				sig, opts, state, reference = sg, append([]int32(nil), e.sel...), report, calls
			} else if sig != sg || !reflect.DeepEqual(opts, e.sel) || !reflect.DeepEqual(state, report) || calls > reference {
				t.Fatal("joint solve or scan count changed", w, reference, calls)
			}
			t.Logf("MA3149_LANE weight=%.2f candidate=%v forecasts=%d selected_bytes=%d", w, arm, calls, report.LayoutBytes)
			g.close()
		}
	}
	l.close()
	l.open()
	l.exact("MA3139 current objects")
	t.Log("MA3149 exact partitioned joint planner pairs=2")
}
