package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
)

func ma57Graph(n int, survivor bool) (*rgGraph, []int32) {
	g := &rgGraph{block: 4096, model: rgDefaultModel}
	g.model.Block = 4096
	g.cphys = make([]int64, 2*n)
	g.clen = make([]int64, 2*n)
	g.cprice = make([]int64, 2*n)
	g.ext = make([]int32, 2*n)
	g.craw = make([]bool, 2*n)
	g.cpacked = make([]bool, 2*n)
	g.layoutOrder = make([]int32, 2*n)
	if survivor {
		g.pol.SurvivorWeight = 1
		g.survives = make([]bool, n)
	}
	g.pol.ReadWeight, g.pol.WholeWeight = 2, 1
	for i := range 2 * n {
		g.cphys[i] = int64(4096 + (i%7)*4096)
		g.clen[i] = int64(3072 + (i%11)*197)
		g.cprice[i] = int64(2700 + i%500)
		g.craw[i] = i%5 == 0
		g.cpacked[i] = i%3 == 0
		if i%23 == 1 {
			g.ext[i] = 1
		}
		g.layoutOrder[i] = int32(2*n - 1 - i)
	}
	g.nodes = make([]*rgNode, n)
	for i := range n {
		size := int64(21000 + (i%19)*4130)
		one := int32(i)
		other := int32(i + n)
		orig := &rgOpt{kind: rgCDC, comps: []int32{one}, pieces: []int32{one}, units: []rgUnit{{tend: size, p1: 1}}, cur: true, meta: 4096, chunky: true}
		alt := &rgOpt{kind: rgDelta, comps: []int32{other}, pieces: []int32{other}, units: []rgUnit{{tpos: size / 2, tend: size, p1: 1}}, meta: 512 + int64(i%4)*128, write: 8192 + int64(i%9)*721}
		if i > 0 {
			alt.bases = []int32{int32(i / 4)}
			alt.copies = []rgCopy{{n: 4096}}
			if i >= 4 && i/4 != i-1 && i%5 == 1 {
				alt.bases = append(alt.bases, int32(i-1))
				alt.copies = append(alt.copies, rgCopy{tpos: 8192, n: 4096, base: 1})
			}
		}
		nd := &rgNode{live: i%7 != 1, size: size, opts: []*rgOpt{orig, alt}, cdcRead: 1e9, cdcWhole: 1e9}
		if i%29 == 1 {
			nd.extDep = 2
		}
		g.nodes[i] = nd
		if survivor {
			g.survives[i] = nd.live && i%9 == 1
		}
	}
	return g, make([]int32, n)
}

func ma57OracleInvalid(e *rgEval, v int32) []int32 {
	var list []int32
	seen := make([]bool, len(e.sel))
	var visit func(int32)
	visit = func(x int32) {
		if seen[x] {
			return
		}
		seen[x] = true
		list = append(list, x)
		us := e.users[x]
		for i := len(us) - 1; i >= 0; i-- {
			visit(us[i])
		}
	}
	visit(v)
	return list
}

func TestMA57InvalidateExact(t *testing.T) {
	h := sha256.New()
	q := rand.New(rand.NewPCG(57, 71))
	for _, n := range []int{1, 7, 33, 131, 997} {
		g, sel := ma57Graph(n, false)
		e := newRGEval(g, sel)
		for trial := 0; trial < 12; trial++ {
			e.dirty = e.dirty[:0]
			for i := range e.users {
				e.users[i] = e.users[i][:0]
				if n > 1 {
					for j := q.IntN(6); j > 0; j-- {
						e.users[i] = append(e.users[i], int32(q.IntN(n)))
					}
				}
				e.queued[i] = false
				e.depOK[i] = true
				e.rcOK[i] = true
				e.rc[i] = float64(i%257)*0.034 + 0.09
				e.wh[i] = float64(i%331)*0.084 + 0.37
			}
			e.rsum, e.wsum = 4999.24, 79085.48
			v := int32(q.IntN(n))
			expect := ma57OracleInvalid(e, v)
			wantR, wantW := e.rsum, e.wsum
			for _, x := range expect {
				wantR -= e.weight(x) * e.rc[x]
				wantW -= e.weight(x) * e.wh[x]
			}
			e.invalidate(v)
			if !slices.Equal(e.dirty, expect) || math.Float64bits(wantR) != math.Float64bits(e.rsum) || math.Float64bits(wantW) != math.Float64bits(e.wsum) {
				t.Fatalf("invalidation order or totals changed for n=%d root=%d", n, v)
			}
			for _, x := range expect {
				if e.rcOK[x] || e.depOK[x] || !e.queued[x] {
					t.Fatal("visited flags differ")
				}
			}
			// A depth probe may populate a node before its old dirty queue drains.
			for _, x := range expect {
				e.depOK[x] = true
			}
			e.invalidate(v)
			if !slices.Equal(e.dirty, expect) {
				t.Fatal("queued membership changed")
			}
			for _, x := range expect {
				if e.depOK[x] {
					t.Fatal("already-queued depth reused incorrectly")
				}
			}
			fmt.Fprintf(h, "%d %d %v %x %x\n", n, v, expect, math.Float64bits(e.rsum), math.Float64bits(e.wsum))
		}
	}
	t.Logf("MA57INVALID graphs=60 receipt=%x", h.Sum(nil))
}

func TestMA57StateExact(t *testing.T) {
	h := sha256.New()
	for _, n := range []int{13, 47, 128} {
		for _, surv := range []bool{false, true} {
			g, sel := ma57Graph(n, surv)
			g.pol.JointPlacement = true
			e := newRGEval(g, sel)
			q := rand.New(rand.NewPCG(uint64(n+57), 29))
			for step := 0; step < 180; step++ {
				v, o := int32(q.IntN(n)), int32(q.IntN(2))
				e.set(v, o)
				layout, rewrite := e.projectedPackBytes()
				for x := range e.sel {
					e.readCost(int32(x))
				}
				fresh := newRGEval(g, e.sel)
				fl, fw := fresh.projectedPackBytes()
				if e.bytes != fresh.bytes || e.meta != fresh.meta || e.writes != fresh.writes || !slices.Equal(e.ref, fresh.ref) || !slices.Equal(e.req, fresh.req) || layout != fl || rewrite != fw {
					t.Fatalf("incremental accounting diverged at n=%d step=%d", n, step)
				}
				if surv && (e.surv.bytes != fresh.surv.bytes || e.surv.meta != fresh.surv.meta || !slices.Equal(e.surv.ref, fresh.surv.ref)) {
					t.Fatalf("survivor accounting diverged at n=%d step=%d", n, step)
				}
				past := int64(0)
				if surv {
					past = e.surv.bytes
				}
				fmt.Fprintf(h, "%d %t %d %d %d %d %d %d %d %x %x\n", n, surv, step, e.bytes, e.meta, e.writes, layout, rewrite, past, math.Float64bits(e.readSum()), math.Float64bits(e.wsum))
			}
		}
	}
	t.Logf("MA57STATE moves=1080 receipt=%x", h.Sum(nil))
}

func TestMA57ProbeExact(t *testing.T) {
	h := sha256.New()
	for _, size := range []int64{0, 1, 4095, 4096, 4097, 8191, 16384, 65535, 65536, 65537, 1 << 20, 1 << 37, 1 << 52} {
		p := rgProbes(size)
		if len(p) != 12 {
			t.Fatal("probe count")
		}
		i := 0
		for _, c := range []struct {
			n int
			l int64
		}{{8, 4096}, {4, 65536}} {
			for j := 0; j < c.n; j++ {
				l := min(c.l, size)
				start := int64(2*j+1) * (size - l) / int64(2*c.n)
				if p[i] != [2]int64{start, start + l} {
					t.Fatalf("probe %d %d %v", size, i, p[i])
				}
				fmt.Fprintf(h, "%d %d %d:%d\n", size, i, p[i][0], p[i][1])
				i++
			}
		}
	}
	t.Logf("MA57PROBE sizes=13 receipt=%x", h.Sum(nil))
}

func TestMA57NativePlan(t *testing.T) {
	for _, shape := range []string{"plain", "survivor", "placement"} {
		t.Run(shape, func(t *testing.T) {
			l := df24Lab(t)
			p := df24Policy(OptimizePolicy{Profile: "mixed"})
			if shape == "survivor" {
				p.SurvivorKeep, p.SurvivorWeight = 1, 1
			}
			if shape == "placement" {
				p.JointPlacement = true
			}
			plan := func() OptimizeReport { a, e := l.s.AuthorityOptimize(t.Context(), p); mustOK(t, e); return a }
			o := plan()
			l.close()
			l.open()
			w := plan()
			canon := func(a OptimizeReport) []byte {
				b, e := json.Marshal([]any{a.Planned, a.Changes})
				mustOK(t, e)
				return b
			}
			if !bytes.Equal(canon(o), canon(w)) {
				t.Fatal("warm/cold plan mismatch")
			}
			if w.Reuse == nil {
				t.Fatal("missing native warm statistics")
			}
			t.Logf("MA57PLAN shape=%s changes=%d warm=%d plan=%x", shape, len(w.Changes), w.Reuse.ReadHits, sha256.Sum256(canon(w)))
		})
	}
}

var ma57EvalSink *rgEval
var ma57FloatSink float64

func BenchmarkMA57Build(b *testing.B) {
	for _, n := range []int{1024, 65536} {
		for _, surv := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/%t", n, surv), func(b *testing.B) {
				g, sel := ma57Graph(n, surv)
				b.ReportAllocs()
				for b.Loop() {
					ma57EvalSink = newRGEval(g, sel)
				}
			})
		}
	}
}
func BenchmarkMA57Invalidate(b *testing.B) {
	for _, s := range []struct {
		name   string
		n, fan int
	}{{"leaf", 65536, 0}, {"few", 8192, 7}, {"wide", 8192, 1024}, {"very-wide", 16384, 12000}, {"chain", 2048, 0}} {
		b.Run(s.name, func(b *testing.B) {
			g, sel := ma57Graph(s.n, false)
			e := newRGEval(g, sel)
			if s.fan > 0 {
				for i := 1; i <= s.fan; i++ {
					e.users[0] = append(e.users[0], int32(i))
				}
			}
			if s.name == "chain" {
				for i := 1; i < 2048; i++ {
					e.users[i-1] = append(e.users[i-1], int32(i))
				}
			}
			b.ReportAllocs()
			for b.Loop() {
				e.invalidate(0)
			}
		})
	}
}
func ma57Wide(n int) (*rgGraph, *rgEval) {
	g, _ := ma57Graph(n, false)
	g.nodes = g.nodes[:1]
	o := g.nodes[0].opts[0]
	size := int64(n * 4096)
	g.nodes[0].size = size
	o.comps, o.pieces, o.units = nil, nil, nil
	for i := range n {
		o.pieces = append(o.pieces, int32(i))
		o.comps = append(o.comps, int32(i))
		o.units = append(o.units, rgUnit{tpos: int64(i * 4096), tend: int64((i + 1) * 4096), p0: int32(i), p1: int32(i + 1)})
	}
	return g, newRGEval(g, []int32{0})
}
func BenchmarkMA57Read(b *testing.B) {
	for _, n := range []int{12, 96, 1024} {
		for _, how := range []string{"sparse", "whole"} {
			b.Run(fmt.Sprintf("%d/%s", n, how), func(b *testing.B) {
				g, e := ma57Wide(n)
				b.ReportAllocs()
				for b.Loop() {
					if how == "whole" {
						ma57FloatSink = g.wholeCost(e, 0)
					} else {
						ma57FloatSink = g.sparseCost(e, 0)
					}
				}
			})
		}
	}
}

func BenchmarkMA57Native(b *testing.B) {
	path := os.Getenv("MA57_NATIVE_STORE")
	if path == "" {
		b.Skip("set a genuine saved native store fixture")
	}
	s, e := OpenStore(path)
	if e != nil {
		b.Fatal(e)
	}
	defer s.Close()
	p := df24Policy(OptimizePolicy{Profile: "mixed", SurvivorKeep: 1, SurvivorWeight: 1})
	p.MaxBases, p.MaxDepth = 2, 2
	before, e := s.AuthorityOptimize(b.Context(), p)
	if e != nil {
		b.Fatal(e)
	}
	b.ReportAllocs()
	for b.Loop() {
		r, e := s.AuthorityOptimize(b.Context(), p)
		if e != nil || r.Reuse == nil || r.Planned.Objective != before.Planned.Objective {
			b.Fatalf("native benchmark plan mismatch: %v", e)
		}
	}
}
