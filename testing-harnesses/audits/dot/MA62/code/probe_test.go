package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
)

func ma62Graph(n int, reports bool) *rgGraph {
	p := OptimizePolicy{Profile: "archive", Algorithm: "global", MaxEvals: 8}
	p.MaxDepth = 8
	g := &rgGraph{pol: p, model: rgDefaultModel, block: 4096, nodes: make([]*rgNode, n), ext: make([]int32, 2*n), cphys: make([]int64, 2*n), clen: make([]int64, 2*n), craw: make([]bool, 2*n)}
	if reports {
		g.model.Block = 4096
	}
	for i := range n {
		a, b := int32(2*i), int32(2*i+1)
		g.cphys[a], g.cphys[b] = int64(12003+i%29), int64(9477+i%22)
		const L = 32 << 10
		g.clen[a], g.clen[b] = L, L
		g.craw[a], g.craw[b] = i%2 == 0, i%7 == 0
		old := &rgOpt{kind: rgCDC, cur: true, comps: []int32{a}, meta: int64(73 + i%23), pieces: []int32{a}, units: []rgUnit{{tpos: 0, tend: L, p0: 0, p1: 1}}, chunky: true}
		next := &rgOpt{kind: rgCDC, comps: []int32{b}, pieces: []int32{b}, units: []rgUnit{{tpos: 0, tend: L, p0: 0, p1: 1}}, chunky: true}
		size := int64(L)
		if reports && i%13 == 7 {
			size = 0
		}
		nd := &rgNode{size: size, live: true, opts: []*rgOpt{old, next}}
		binary.LittleEndian.PutUint64(nd.sha[:], uint64(i+1))
		g.nodes[i] = nd
	}
	g.partition()
	return g
}
func TestMA62SparseSnapshot(t *testing.T) {
	g := ma62Graph(48, false)
	e := newRGEval(g, g.currentSel())
	part := []int32{36, 2, 27, 9, 11}
	for i, v := range part {
		if i%2 == 0 {
			e.set(v, 1)
		}
	}
	old := slices.Clone(e.sel)
	saved := snapshotSel(e, part)
	for _, v := range part {
		e.set(v, 1-e.sel[v])
	}
	e.set(20, 1)
	old[20] = 1
	start := e.evals
	restoreSel(e, part, saved)
	if !slices.Equal(e.sel, old) || e.evals-start != int64(len(part)) {
		t.Fatal("scoped restore differs", e.sel, old, e.evals-start)
	}
	rebuilt := newRGEval(g, old)
	if rebuilt.bytes != e.bytes || !slices.Equal(e.ref, rebuilt.ref) || !slices.Equal(e.req, rebuilt.req) {
		t.Fatal("restore occupancy differs")
	}
}
func TestMA62ScaleExact(t *testing.T) {
	g := ma62Graph(273, false)
	for i, nd := range g.nodes {
		if i%11 == 7 {
			nd.opts = nd.opts[:1]
		}
	}
	g.partition()
	for _, alg := range []string{"current", "local", "single", "edmonds", "global", "oracle"} {
		e, x := g.solve(alg, 0)
		want := newRGEval(g, e.sel)
		if !slices.Equal(want.ref, e.ref) || e.bytes != want.bytes || !slices.Equal(want.req, e.req) {
			t.Fatal(alg, "invalid state")
		}
		for i, v := range e.sel {
			if len(g.nodes[i].opts) == 1 && v != 0 {
				t.Fatal("fixed choice changed", i)
			}
			if alg == "global" && len(g.nodes[i].opts) > 1 && v != 1 {
				t.Fatal("missed independent improvement", i)
			}
		}
		b, err := json.Marshal([]any{e.sel, e.ref, e.req, e.bytes, e.meta, e.evals, x})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("MA62SCALE mode=%s bytes=%d trans=%d exact=%x", alg, e.bytes, e.evals, sha256.Sum256(b))
	}
}
func ma62ReportGraph(n int) (*rgGraph, *rgEval) {
	g := ma62Graph(n, true)
	// Native-shaped COPY dependencies and primed dictionaries. Retain a
	// shared root and wide blocked touches, as well as zero-length controls.
	for i := 2; i < n; i++ {
		if i%3 != 0 && i%5 != 0 {
			continue
		}
		nd := g.nodes[i]
		if nd.size == 0 {
			continue
		}
		o := nd.opts[0]
		o.kind, o.bases, o.hdr = rgDelta, []int32{1}, o.comps
		o.copies = []rgCopy{{base: 0, tpos: 0, n: nd.size, off: 0}}
		o.dicts = []rgCopy{{base: 0, tpos: 0, n: nd.size, off: 0}}
		o.dictN = []int64{32768}
	}
	if n > 12 {
		g.survives = make([]bool, n)
		g.survives[0], g.survives[1], g.survives[12] = true, true, true
	}
	return g, newRGEval(g, g.currentSel())
}
func TestMA62ReportExact(t *testing.T) {
	g, e := ma62ReportGraph(85)
	for _, whole := range []bool{false, true} {
		var c4, c64, r4, d4 float64
		var total float64
		for v, nd := range g.nodes {
			if !nd.live {
				continue
			}
			total++
			var a4, a64, b4, z4 float64
			for k, p := range rgProbes(nd.size) {
				s := g.readStats(e, int32(v), p[0], p[1])
				if k < 8 {
					a4 += s.US / 8
					b4 += float64(s.Records) / 8
					z4 += float64(s.Decoded) / 8
				} else {
					a64 += s.US / 4
				}
			}
			c4 += a4
			c64 += a64
			r4 += b4
			d4 += z4
		}
		st := e.state("reference", whole)
		if st.Cold4KUS != c4/total || st.Cold64KUS != c64/total || st.Records4K != r4/total || st.Decoded4K != d4/total {
			t.Fatal("report is not bit-identical to readStats", st)
		}
		b, err := json.Marshal(st)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("MA62REPORT whole=%t bytes=%d pins=%d cdc=%d state=%x", whole, st.Bytes, st.Pins, st.CDC, sha256.Sum256(b))
	}
}
func TestMA62ExternalPinReport(t *testing.T) {
	g := ma62Graph(5, true)
	g.nodes[0].extDep = 2
	g.nodes[1].live = false
	child := g.nodes[2].opts[0]
	child.kind, child.bases = rgDelta, []int32{1}
	g.nodes[3].live = false // no external or internal consumers, never counted
	e := newRGEval(g, g.currentSel())
	st := e.state("pin-count", false)
	wantMeta := g.nodes[0].opts[0].meta + g.nodes[1].opts[0].meta + child.meta
	if st.MetaBytes != wantMeta || st.Required != 4 || st.Deltas != 1 || e.req[0] != 1 || e.req[1] != 1 || e.req[3] != 0 {
		t.Fatal("pin essential controls wrong", st, e.req)
	}
	t.Logf("MA62PINS required=%d req=%v cdc=%d pins=%d meta=%d", st.Required, e.req, st.CDC, st.Pins, st.MetaBytes)
	if os.Getenv("MA62_EXPECT_PIN_FIX") == "1" && (st.Pins != 2 || st.CDC != 1) {
		t.Fatalf("modeled pin accounting mislabels CDC: %+v", st)
	}
}

var ma62EvalSink *rgEval
var ma62StateSink OptimizeState

func BenchmarkMA62Scope(b *testing.B) {
	for _, n := range []int{128, 2048, 8192} {
		g := ma62Graph(n, false)
		for _, alg := range []string{"local", "global"} {
			b.Run(fmt.Sprintf("%s/%d", alg, n), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					ma62EvalSink, _ = g.solve(alg, 0)
				}
			})
		}
	}
}
func BenchmarkMA62Report(b *testing.B) {
	for _, n := range []int{64, 1024, 4096} {
		_, e := ma62ReportGraph(n)
		for _, whole := range []bool{false, true} {
			b.Run(fmt.Sprintf("whole-%t/%d", whole, n), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					ma62StateSink = e.state("benchmark", whole)
				}
			})
		}
	}
}
