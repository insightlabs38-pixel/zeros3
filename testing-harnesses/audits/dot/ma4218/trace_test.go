package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

type ma4218Row struct {
	weight float64
	state  OptimizeState
	labels string
	zn     int
}

type ma4218Owner struct {
	target [32]byte
	bytes  int64
}
type ma4218Capture struct {
	rows            []ma4218Row
	owners          map[[32]byte]ma4218Owner
	cross, wrongLen int
}

var ma4218Sink atomic.Pointer[ma4218Capture]

func ma4218Synthetic(target [32]byte, ps []authPiece) {
	if f := ma4218Sink.Load(); f != nil {
		for _, p := range ps {
			if o, ok := f.owners[p.SHA]; ok {
				if o.target != target {
					f.cross++
					if o.bytes != p.Len {
						f.wrongLen++
					}
				}
			} else {
				f.owners[p.SHA] = ma4218Owner{target, p.Len}
			}
		}
	}
}

func ma4218Note(e *rgEval, w float64, st OptimizeState) {
	if p := ma4218Sink.Load(); p != nil {
		var notes []string
		var zn int
		for i, n := range e.g.nodes {
			if e.req[i] == 0 {
				continue
			}
			o := e.opt(int32(i))
			if o.zn7 {
				zn++
			}
			k := fmt.Sprintf("%x:%s", n.sha[:6], o.label)
			for _, u := range o.bases {
				k += fmt.Sprintf("/%x", e.g.nodes[u].sha[:6])
			}
			notes = append(notes, k)
		}
		slices.Sort(notes)
		p.rows = append(p.rows, ma4218Row{w, st, strings.Join(notes, ","), zn})
	}
}
func ma4218Report(t *testing.T, rows []ma4218Row, p OptimizePolicy, family, mode string) {
	t.Helper()
	if len(rows) != len(p.Pareto) {
		t.Fatal("some frontiers not captured", len(rows), p.Pareto)
	}
	for j, r := range rows {
		if r.weight != p.Pareto[j] || r.state.ReadWeight != r.weight || !ma4218Finite(r.state.Objective) || r.state.Components <= 0 {
			t.Fatal("incomplete frontier", r)
		}
		t.Logf("MA4218 frontier family=%s geometry=%s weight=%g zn7=%d bytes=%d count=%d cold4=%.6f cold64=%.6f objective=%.6f choices=%s", family, mode, r.weight, r.zn, r.state.Bytes, r.state.Components, r.state.Cold4KUS, r.state.Cold64KUS, r.state.Objective, r.labels)
	}
}
func ma4218Finite(f float64) bool { return !math.IsInf(f, 0) && !math.IsNaN(f) }
