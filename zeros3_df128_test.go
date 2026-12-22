package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func df128Apply(t *testing.T, ops []dwDcoreOp, bases [][]byte) (out []byte) {
	t.Helper()
	for i, o := range ops {
		if o.TPos != int64(len(out)) || o.N < 1 {
			t.Fatalf("op %d at %d, want %d (%d bytes)", i, o.TPos, len(out), o.N)
		}
		if o.Base < 0 {
			out = append(out, o.Lit...)
		} else {
			out = append(out, bases[o.Base][o.Off:o.Off+o.N]...)
		}
	}
	return out
}

// TestDF128SteppedMatch: programs of the stepped index rebuild the target for every mix of base sizes, edits,
// repeats and degenerate inputs, over new and recycled tables.
func TestDF128SteppedMatch(t *testing.T) {
	r := rand.New(rand.NewPCG(128, 1))
	text := b5Text(1281, 300<<10)
	rnd := genRandomBytes(1282, 200<<10)
	runs := bytes.Repeat([]byte{7}, 90<<10)
	period := bytes.Repeat([]byte("0123456789abcdefg"), 4000)
	cases := []struct {
		name  string
		bases [][]byte
		t     []byte
	}{
		{"equal", [][]byte{text}, text}, {"edits", [][]byte{text}, b5Mutate(text, 5, 60)}, {"unrelated", [][]byte{rnd}, text},
		{"runs", [][]byte{runs}, append(slices.Clone(runs[:70001]), rnd[:99]...)}, {"period", [][]byte{period}, period[5:60000]},
		{"two", [][]byte{text[:150<<10], text[140<<10:]}, b5Mutate(text, 6, 40)}, {"tiny base", [][]byte{text[:15], {}, text[:16], text[:47]}, text[:4096]},
		{"tiny target", [][]byte{text}, text[100:115]}, {"empty", [][]byte{text}, nil}, {"no base", [][]byte{{}}, text[:100]},
		{"end of base", [][]byte{text[:1000]}, append(slices.Clone(text[900:1000]), text[:400]...)},
	}
	for i := range 40 { // spliced from both sources at random places
		var b []byte
		for range 1 + r.IntN(60) {
			src := [][]byte{text, rnd, runs, period}[r.IntN(4)]
			at := r.IntN(len(src))
			b = append(b, src[at:min(len(src), at+r.IntN(3000))]...)
		}
		cases = append(cases, struct {
			name  string
			bases [][]byte
			t     []byte
		}{fmt.Sprint("splice ", i), [][]byte{text, rnd}, b})
	}
	var buf []uint64
	for _, c := range cases {
		for _, step := range []int{1, 3, 16} {
			p := dwDcoreLocalParams([]int{32})
			p.Step = step
			x, err := dwDcoreBuildIndex(c.bases, p)
			mustOK(t, err)
			y, err := dwDcoreBuildIndexInto(c.bases, p, &buf)
			mustOK(t, err)
			for _, loc := range []int{32, 256} {
				ops := x.MatchLocal(c.t, loc)
				if got := df128Apply(t, ops, c.bases); !bytes.Equal(got, c.t) {
					t.Fatalf("%s step %d loc %d: not exact", c.name, step, loc)
				}
				if !slices.EqualFunc(ops, y.MatchLocal(c.t, loc), func(a, b dwDcoreOp) bool {
					return a.TPos == b.TPos && a.N == b.N && a.Base == b.Base && a.Off == b.Off
				}) {
					t.Fatalf("%s step %d: a recycled table matches differently", c.name, step)
				}
			}
			buf = y.table
		}
	}
	for _, p := range []dwDcoreParams{{Window: 8, MinCopy: 12, MaxAnchors: 1 << 20, Slots: 4, MaxProbe: 16, Step: 16}, {Window: 16, MinCopy: 12, MaxAnchors: 1 << 20, Slots: 4, MaxProbe: 16, Step: -1}} {
		if _, err := dwDcoreBuildIndex([][]byte{text}, p); err == nil {
			t.Fatalf("accepted %+v", p)
		}
	}
}

// TestDF128SteppedRecall: the stepped index finds every planted base run that a locality-32 program may take (33 bytes
// and more: a far match must exceed the slack), wherever it starts, up to the anchor bound (16 MiB); above it the step doubles and runs of its length are found.
func TestDF128SteppedRecall(t *testing.T) {
	for _, c := range []struct {
		size, run, step int
	}{{1 << 20, 33, 16}, {10 << 20, 33, 16}, {17 << 20, 47, 32}} {
		base := genRandomBytes(int64(c.size), c.size)
		x, err := dwDcoreBuildIndex([][]byte{base}, dwDcoreLocalParams([]int{32}))
		mustOK(t, err)
		if x.step != c.step {
			t.Fatalf("%d bytes: step %d", c.size, x.step)
		}
		if got, want := int64(len(x.table)+len(x.bloom))*8, dwDcoreTableBytes(int64(c.size), x.p); got != want {
			t.Fatalf("%d bytes: %d allocated, %d charged", c.size, got, want)
		}
		r := rand.New(rand.NewPCG(128, uint64(c.size)))
		noise := genRandomBytes(99, 1<<20)
		var tg []byte
		for k := range 1000 {
			at := r.IntN(c.size - 100)
			tg = append(append(tg, noise[k*50:k*50+20+k%30]...), base[at:at+c.run]...)
		}
		ops := x.MatchLocal(tg, 32)
		var copied int64
		for _, o := range ops {
			if o.Base >= 0 {
				copied += o.N
			}
		}
		if got := df128Apply(t, ops, [][]byte{base}); !bytes.Equal(got, tg) {
			t.Fatal("not exact")
		}
		if want := int64(1000 * c.run); copied < want { // (a run may also grow by a lucky neighbour)
			t.Fatalf("%d bytes: copied %d of %d planted bytes", c.size, copied, want)
		}
	}
	// Repeats that differ only beyond the window: the entry's side checks must pass every match of 33 bytes, whichever
	// side of its indexed window the other 17 lie on, and at both ends of base and target.
	word := genRandomBytes(77, 16)
	var base []byte
	for k := range 400 {
		base = append(append(base, genRandomBytes(int64(5000+k), 48)...), word...) // every word at a multiple of 16
	}
	p := dwDcoreLocalParams([]int{32})
	p.Slots, p.MaxProbe = 16, 64
	x, err := dwDcoreBuildIndex([][]byte{base[:16*64]}, p) // 16 repeats: none dropped
	mustOK(t, err)
	for k := range 16 {
		for before := 0; before <= 17; before++ {
			at := k*64 + 48 - before
			run := base[at:min(at+33, 16*64)]
			if len(run) < 33 {
				continue
			}
			for _, pad := range []int{0, 1, 9} {
				tg := append(append(genRandomBytes(9, pad), run...), genRandomBytes(10, pad)...)
				ops := x.MatchLocal(tg, 32)
				if !slices.ContainsFunc(ops, func(o dwDcoreOp) bool { return o.Base == 0 && o.N >= 33 }) {
					t.Fatalf("repeat %d with %d bytes before the window, pad %d: not found in %+v", k, before, pad, ops)
				}
				if !bytes.Equal(df128Apply(t, ops, [][]byte{base}), tg) {
					t.Fatal("not exact")
				}
			}
		}
	}
	if p := dwDcoreLocalParams([]int{0, 32}); p != dwDcoreDefaultParams() {
		t.Fatalf("a program without slack got %+v", p)
	}
	if dwDcoreLocalParams([]int{30}).Step != 0 || dwDcoreLocalParams([]int{256, 31}).Step == 0 || dwDcoreLocalParams(nil).Step != 0 {
		t.Fatal("the step does not follow the shortest taken match")
	}
}

// TestDF128SteppedWindowed: the windowed encoder over an in-memory base uses the same matcher; its envelope does not
// depend on the workers, decodes exactly, and a streamed base is refused by the index and never offered one.
func TestDF128SteppedWindowed(t *testing.T) {
	base := append(b5Text(1288, 3<<20), genRandomBytes(1289, 2<<20)...)
	tg := append(b5Mutate(base, 7, 90), base[1<<20:1<<20+70001]...)
	p := dwDcoreDefaultWParams()
	p.Window, p.Segment, p.Locality, p.Anchor.MaxAnchors = 1<<20, 128<<10, 32, 1<<20
	var want []byte
	for _, workers := range []int{1, 2, 4} {
		p.Workers, p.Anchor.Step = workers, dwDcoreStep
		x, err := dwDcoreBuildWIndex(dwDcore_mem(base), int64(len(base)), p.Anchor, workers, nil)
		mustOK(t, err)
		if x.SHA != sha256.Sum256(base) || x.stepped.bases != nil {
			t.Fatal("wrong digest, or the index keeps the base alive")
		}
		if got := int64(len(x.stepped.table)+len(x.stepped.bloom)) * 8; got != dwDcoreWIndexBytes(int64(len(base)), p.Anchor) {
			t.Fatalf("%d bytes allocated, %d charged", got, dwDcoreWIndexBytes(int64(len(base)), p.Anchor))
		}
		w := &rgBlob{}
		_, err = dwDcoreWEncode(w, dwDcore_mem(tg), int64(len(tg)), dwDcore_mem(base), int64(len(base)), x, p)
		mustOK(t, err)
		if want == nil {
			want = w.b
		} else if !bytes.Equal(w.b, want) {
			t.Fatalf("%d workers: another envelope", workers)
		}
		if _, err := dwDcoreWEncode(&rgBlob{}, dwDcore_mem(tg), int64(len(tg)), bytes.NewReader(base), int64(len(base)), x, p); err == nil {
			t.Fatal("a streamed base was matched through a stepped index")
		}
	}
	if _, err := dwDcoreBuildWIndex(bytes.NewReader(base), int64(len(base)), p.Anchor, 1, nil); err == nil {
		t.Fatal("a stepped index of a streamed base")
	}
	if len(want) > len(tg)/8 {
		t.Fatalf("envelope of %d bytes", len(want))
	}
	defer func(m, w int64) { rgMemSource, authWindowMin = m, w }(rgMemSource, authWindowMin)
	authWindowMin = 256 << 10
	for _, mem := range []int64{rgMemSource, 1 << 10} { // held in memory, then streamed
		rgMemSource = mem
		g := &rgGraph{pol: OptimizePolicy{}.norm()}
		if step := g.wparams(1 << 20).Anchor.Step; (step > 0) != (mem > 1<<20) {
			t.Fatalf("sources up to %d bytes in memory: step %d", mem, step)
		}
		l := newAuthLab(t)
		l.put("w", base[2<<20:4<<20])
		l.put("w", b5Mutate(base[2<<20:4<<20], 8, 30))
		l.reclaim()
		rep := df24Optimize(t, l, OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true}})
		if rep.Failed != 0 || rep.Applied == 0 || rep.Planned.Deltas < 1 { // (retire-all holds the other version as a delta too)
			t.Fatalf("applied %d, failed %d, %d deltas", rep.Applied, rep.Failed, rep.Planned.Deltas)
		}
		l.exact("windowed")
	}
}

// TestDF128ResumedDiagonal: after an edit the old alignment is kept although a far copy of the next bytes exists.
func TestDF128ResumedDiagonal(t *testing.T) {
	rec := func(i, v int) []byte {
		return fmt.Appendf(nil, "{\"id\":%06d,\"value\":%03d,\"flags\":[\"stable\",\"deprecated\"]},\n", i, v)
	}
	var base, tg []byte
	for i := range 4000 {
		base = append(base, rec(i, i%7)...)
		tg = append(tg, rec(i, i%7+i/9%2)...)
	}
	x, err := dwDcoreBuildIndex([][]byte{base}, dwDcoreLocalParams([]int{32}))
	mustOK(t, err)
	ops := x.MatchLocal(tg, 32)
	if !bytes.Equal(df128Apply(t, ops, [][]byte{base}), tg) {
		t.Fatal("not exact")
	}
	off := 0
	for _, o := range ops {
		if o.Base >= 0 && o.Off != o.TPos {
			off++
		}
	}
	if off > len(ops)/50 {
		t.Fatalf("%d of %d operations left the diagonal", off, len(ops))
	}
}

// df128Ext is every component's outside references by content, wherever the graph counts them.
func df128Ext(g *rgGraph) map[[32]byte]int32 {
	m := maps.Clone(g.extOnly)
	if m == nil {
		m = map[[32]byte]int32{}
	}
	for id, n := range g.ext {
		if n > 0 {
			m[g.csha[id]] = n
		}
	}
	return m
}

// TestDF128OutsideComponents: a scoped online slice sees the options, prices and outside references a full
// report pass over the same scope sees, but does not read or price what only the outside names.
func TestDF128OutsideComponents(t *testing.T) {
	l := newAuthLab(t)
	v := b5Text(1283, 400<<10)
	l.put("in/a", v)
	l.put("in/a", b5Mutate(v, 3, 9))
	shared := genRandomBytes(1284, 700<<10)
	l.put("in/shared", append(slices.Clone(shared), b5Text(1285, 50<<10)...))
	l.put("out/shared", append(slices.Clone(shared), b5Text(1286, 50<<10)...))
	l.put("out/alone", genRandomBytes(1287, 900<<10))
	l.reclaim()
	graph := func(lean bool) *rgGraph {
		l.close()
		l.open() // forget chunk prices
		return df24Graph(t, l.s, df24NoCache(OptimizePolicy{lean: lean, scopes: []optScope{{"b", "in/"}}}))
	}
	full := graph(false)
	priced := len(l.s.prices.cur)
	slice := graph(true)
	if df24Sig(full) != df24Sig(slice) {
		t.Fatal("the slice's options differ")
	}
	if a, b := df128Ext(full), df128Ext(slice); !maps.Equal(a, b) {
		t.Fatalf("outside references differ: %d and %d components", len(a), len(b))
	}
	if n := len(l.s.prices.cur); n >= priced || len(slice.extOnly) == 0 {
		t.Fatalf("the slice priced %d chunks, the full pass %d; %d left unpriced", n, priced, len(slice.extOnly))
	}
	full.close()
	slice.close()
	scope := []optScope{{"b", "in/"}}
	a := df24Optimize(t, l, OptimizePolicy{scopes: scope})
	b := df24Optimize(t, l, OptimizePolicy{scopes: scope, lean: true, AuthPolicy: AuthPolicy{Apply: true}})
	if len(a.Changes) != len(b.Changes) || b.Failed != 0 {
		t.Fatalf("planned %d changes, the slice %d (%d failed)", len(a.Changes), len(b.Changes), b.Failed)
	}
	for i := range a.Changes {
		if a.Changes[i].SHA != b.Changes[i].SHA || a.Changes[i].To != b.Changes[i].To {
			t.Fatalf("change %d: %+v and %+v", i, a.Changes[i], b.Changes[i])
		}
	}
	l.exact("slice")
}

// TestDF128KeptPrices: a restarted process takes raw chunk prices from the plan cache, plans what a pass without
// a cache plans, and treats a damaged or foreign list as missing.
func TestDF128KeptPrices(t *testing.T) {
	l := newAuthLab(t)
	for i := range 3 {
		l.put(fmt.Sprintf("media/%d", i), genRandomBytes(int64(1290+i), 500<<10))
	}
	l.put("doc", b5Text(1295, 300<<10))
	l.put("doc", b5Mutate(b5Text(1295, 300<<10), 4, 9))
	l.reclaim()
	pass := func(what string, p OptimizePolicy) (*rgGraph, PlanReuse) {
		l.close()
		l.open()
		g := df24Graph(t, l.s, p)
		if g.pc == nil {
			return g, PlanReuse{}
		}
		g.pc.finish(true) // a complete pass drops what it did not use
		return g, g.pc.st
	}
	ref, _ := pass("no cache", df24NoCache(OptimizePolicy{}))
	want := df24Sig(ref)
	for i, what := range []string{"cold", "warm", "again"} {
		g, st := pass(what, OptimizePolicy{})
		if df24Sig(g) != want {
			t.Fatalf("%s: options differ", what)
		}
		if (i == 0) != (st.PriceMisses > 0) || (i > 0) != (st.PriceHits > 0) || st.Corrupt != 0 {
			t.Fatalf("%s: %+v", what, st)
		}
	}
	// a second pass of one process needs no list, but keeps it live
	g := df24Graph(t, l.s, OptimizePolicy{})
	g.pc.finish(true)
	if g.pc.st.PriceHits+g.pc.st.PriceMisses != 0 {
		t.Fatalf("a warm process read prices: %+v", g.pc.st)
	}
	if g, st := pass("kept", OptimizePolicy{}); st.PriceMisses != 0 || df24Sig(g) != want {
		t.Fatalf("lists were dropped: %+v", st)
	}
	// damaged segments and lists of another shape
	segs, _ := filepath.Glob(filepath.Join(l.dir, rgPlanCacheDir, "B*"))
	for _, p := range segs {
		mustOK(t, os.Truncate(p, 50))
	}
	if g, st := pass("damaged", OptimizePolicy{}); st.PriceMisses == 0 || df24Sig(g) != want {
		t.Fatalf("damaged: %+v", st)
	}
	l.exact("prices")
}

// TestDF128ForeignPriceList: a list of another shape, or with impossible values, prices nothing wrongly.
func TestDF128ForeignPriceList(t *testing.T) {
	g1CDCSpecific(t, "raw chunks and their prices")
	l := newAuthLab(t)
	l.put("media/0", genRandomBytes(1290, 500<<10))
	l.reclaim()
	ps, err := chunkPieces(l.man("media/0"))
	mustOK(t, err)
	for _, raw := range [][]byte{{1, 1}, {byte(len(ps))}, append([]byte{byte(len(ps))}, bytes.Repeat([]byte{0xff, 0xff, 0xff, 0xff, 1}, len(ps))...)} {
		l.close()
		l.open()
		g, err := l.s.rgBuild(context.Background(), df24Policy(OptimizePolicy{}).norm())
		mustOK(t, err)
		l.s.prices.cur, l.s.prices.old = nil, nil
		id := []byte("list of another shape")
		g.pc.put('H', g.pc.key('H', id), raw)
		g.keepPrices(id, ps)
		for _, p := range ps {
			b, err := l.s.casRead(p.SHA)
			mustOK(t, err)
			if v, ok := l.s.prices.get(p.SHA); ok && v != packPriceLen(b) {
				t.Fatalf("list %x: price %d, want %d", raw[:1], v, packPriceLen(b))
			}
		}
		g.close()
	}
}
