package main

import (
	"context"
	"math"
	"math/rand/v2"
	"os"
	"testing"
	"time"
)

// df129Graph is one base and three contents that can each be a delta of it: program bytes prog[i] of a size-byte content.
func df129Graph(size int64, prog []int64) *rgGraph {
	g := &rgGraph{pol: OptimizePolicy{}.norm(), model: rgDefaultModel, block: 4096, cid: map[[32]byte]int32{}}
	comp := func(n int64, program byte) int32 {
		id := int32(len(g.clen))
		g.clen, g.cphys, g.craw, g.ext = append(g.clen, n), append(g.cphys, n/2), append(g.craw, false), append(g.ext, 0)
		g.cprog, g.cpend = append(g.cprog, program), append(g.cpend, 0)
		return id
	}
	cdc := func() *rgOpt {
		o := &rgOpt{kind: rgCDC, chunky: true, cur: true}
		for p := int64(0); p < size; p += 64 << 10 {
			k := int32(len(o.pieces))
			c := comp(64<<10, 0)
			o.pieces, o.comps = append(o.pieces, c), append(o.comps, c)
			o.units = append(o.units, rgUnit{p, p + 64<<10, k, k + 1})
		}
		return o
	}
	g.nodes = append(g.nodes, &rgNode{size: size, live: true, opts: []*rgOpt{cdc()}})
	for _, n := range prog {
		c := comp(n, rgProgDeflate)
		d := &rgOpt{kind: rgDelta, bases: []int32{0}, pieces: []int32{c}, comps: []int32{c}, units: []rgUnit{{0, size, 0, 1}},
			copies: []rgCopy{{tpos: 0, n: size, off: 0, base: 0}}, write: n}
		g.nodes = append(g.nodes, &rgNode{size: size, live: true, opts: []*rgOpt{cdc(), d}})
	}
	return g
}

// TestDF129WholeReadPrice: a delta's whole read is priced by the program it decodes, not by the size of the object alone:
// a small program costs little over plain content, a large one much more, and depth without work costs nothing extra.
func TestDF129WholeReadPrice(t *testing.T) {
	const size = 8 << 20
	g := df129Graph(size, []int64{size / 100, size / 4})
	e := newRGEval(g, []int32{0, 1, 1})
	plain, small, large := g.wholeCost(e, 0), g.wholeCost(e, 1), g.wholeCost(e, 2)
	if small > 1.5*plain || large < 2*plain {
		t.Fatalf("plain %.0f µs, 1%% program %.0f, 25%% program %.0f", plain, small, large)
	}
	w := g.model.Whole
	if want := plain + w.Rec + float64(size/4)*w.Prog; math.Abs(large-want) > 1 {
		t.Fatalf("25%% program priced %.1f µs, want %.1f", large, want)
	}
	// The same program in LZRC decodes about three times slower.
	g.cprog[g.nodes[2].opts[1].comps[0]] = rgProgLZRC
	if got, want := g.wholeCost(e, 2), large+float64(size/4)*(w.LZRC-w.Prog); math.Abs(got-want) > 1 || w.LZRC < 2*w.Prog {
		t.Fatalf("25%% LZRC program priced %.1f µs, want %.1f", got, want)
	}
	// A codec replay keeps the terms its cost was fitted beside.
	o := g.nodes[1].opts[1]
	o.replay = rgReplayZN7
	m := g.model
	want := m.Fixed + float64(len(g.nodes[0].opts[0].comps)+1)*m.WRec + float64(size+size/100)*m.WByte + size*m.WCopy + rgReplayCost[rgReplayZN7].Whole*size
	if got := g.wholeCost(e, 1); math.Abs(got-want) > 1 {
		t.Fatalf("a replayed option is priced %.1f µs, want %.1f", got, want)
	}
}

// TestDF129WeakLinks: under the serving policy a version that shares most of its content becomes a delta, and one whose
// program is most of its own compressed size becomes a second root, though the delta is smaller.
func TestDF129WeakLinks(t *testing.T) {
	const size = 8 << 20
	g := df129Graph(size, []int64{size / 50, size * 9 / 10})
	g.pol = defaultServeOptimizePolicy().norm()
	g.pol.ReadWeight = 0
	for i := range g.nodes {
		g.nodes[i].sha[0] = byte(i + 1)
	}
	g.partition()
	e, _ := g.solve("global", 0)
	if e.sel[1] != 1 || e.sel[2] != 0 {
		t.Fatalf("selected %v, want the strong delta and the weak link's own root", e.sel)
	}
}

// TestDF129PendingWrites: content that is stored raw but compresses is charged the write that compresses it while a
// selection keeps it, exactly once however many contents share it, and moves undo it; incompressible, compressed and
// absent content is not.
func TestDF129PendingWrites(t *testing.T) {
	g := df129Graph(256<<10, []int64{4 << 10, 4 << 10})
	for i := range g.cpend {
		if g.cprog[i] == 0 {
			g.cpend[i] = 100
		}
	}
	g.nodes[2].opts[0] = g.nodes[1].opts[0] // the same chunks
	fresh := func(sel []int32) int64 { return newRGEval(g, sel).writes }
	if a, b, c := fresh([]int32{0, 1, 1}), fresh([]int32{0, 0, 1}), fresh([]int32{0, 0, 0}); a != 400+8<<10 || b != 800+4<<10 || c != 800 {
		t.Fatalf("writes %d, %d, %d", a, b, c)
	}
	e := newRGEval(g, []int32{0, 0, 0})
	r := rand.New(rand.NewPCG(129, 1))
	for range 200 {
		v := int32(1 + r.IntN(2))
		e.set(v, int32(r.IntN(2)))
		if want := fresh(e.sel); e.writes != want {
			t.Fatalf("%v: %d written, want %d", e.sel, e.writes, want)
		}
	}

	g1CDCSpecific(t, "layout") // packs of plain chunks
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	defer func() { s.Close() }()
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{"text": b5Text(1291, 2<<20), "random": genRandomBytes(1292, 2<<20)}
	for k, b := range want {
		df85Put(t, s, want, k, b)
	}
	s.sealSegments()
	pend := func() map[string]int64 {
		m := map[string]int64{}
		g, err := s.rgBuild(context.Background(), OptimizePolicy{noPlanCache: true}.norm())
		mustOK(t, err)
		defer g.close()
		for _, nd := range g.nodes {
			for _, c := range nd.opts[0].comps {
				m[nd.obj.key] += g.pend(c)
			}
		}
		return m
	}
	if m := pend(); m["text"] == 0 || m["text"] > 3*(2<<20)/4 || m["random"] != 0 {
		t.Fatalf("fresh content: pending %v", m)
	}
	opt := defaultMaintOptions()
	for range 4 {
		_, err := s.maintainOnline(context.Background(), opt)
		mustOK(t, err)
	}
	if m := pend(); m["text"] != 0 || m["random"] != 0 {
		t.Fatalf("after maintenance: pending %v", m)
	}
	b4Check(t, s, want)
}

// TestDF129Lifecycle: histories that arrive, retire oldest first and are read back through slices, passes and a reopen:
// exact, converged (a further whole slice changes nothing), and without a retired version kept as a base.
func TestDF129Lifecycle(t *testing.T) {
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	defer func() { s.Close() }()
	mustOK(t, s.CreateBucket("b"))
	now := time.Now()
	q := newOptSched(defaultServeOptimizePolicy(), time.Minute, time.Hour, 0)
	q.now = func() time.Time { return now }
	r := &maintRunner{s: s, opt: defaultMaintOptions(), keepLast: -1, kick: make(chan struct{}, 1), done: make(chan struct{}), sched: q}
	q.attach(s)
	defer func() { s.optQ.Store(nil) }()
	settle := func() (changed int) {
		for range 20 {
			now = now.Add(2 * time.Hour)
			if !r.optimizeDue(t.Context()) {
				r.passWith(t.Context(), true)
				if now = now.Add(2 * time.Hour); !r.optimizeDue(t.Context()) {
					return changed
				}
			}
			l := q.status().Last
			changed += l.Applied + l.Retired
		}
		t.Fatal("the scheduler does not converge")
		return
	}
	want := map[string][]byte{}
	v := b5Text(1293, 600<<10)
	for i := range 7 {
		k := string(rune('a' + i))
		df85Put(t, s, want, "rel/"+k, v)
		v = b5Mutate(v, uint64(i), 20)
		if i == 3 { // a break in the history: little in common with what came before
			copy(v[len(v)/4:], b5Text(1294, len(v)*3/4))
		}
		if i >= 3 {
			old := "rel/" + string(rune('a'+i-3))
			mustOK(t, s.DeleteObject("b", old))
			delete(want, old)
			s.maintPruneHistory(0)
		}
		settle()
		b4Check(t, s, want)
	}
	q.sweepDue()
	if n := settle(); n != 0 {
		t.Fatalf("a converged store changed %d records", n)
	}
	live := map[[32]byte]bool{}
	mustOK(t, s.eachLiveManifest(nil, func(lm liveMan) error {
		sha, err := decodeHexSHA256(lm.man.ObjectSHA256)
		live[sha] = true
		return err
	}))
	files, err := s.authFiles()
	mustOK(t, err)
	deltas := 0
	for _, f := range files {
		rec, err := s.authLoad(f)
		mustOK(t, err)
		if rec == nil || !live[f] {
			continue
		}
		for _, b := range rec.Bases {
			deltas++
			if !live[b.SHA] {
				t.Errorf("%x is still a delta of a retired version", f[:4])
			}
		}
	}
	if deltas == 0 {
		t.Error("no version became a delta")
	}
	s.optQ.Store(nil)
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
	s = b4OpenMaint(t, dir)
	b4Check(t, s, want)
}

// TestDF129KeptProgramCodec: a kept record's programs are priced by the codec that publication chose, and the plan
// cache's copy of its layout agrees with a fresh parse.
func TestDF129KeptProgramCodec(t *testing.T) {
	kinds := func(g *rgGraph) (n [3]int) {
		for _, k := range g.cprog {
			n[k]++
		}
		return
	}
	for _, c := range []struct {
		whole float64
		codec byte
	}{{1e-6, rgProgLZRC}, {4, rgProgDeflate}} { // decode time is free, or dear
		l := newAuthLab(t)
		older, v1, v2 := df16History(32, 1<<20)
		l.put("h/a", older)
		l.put("h/b", v1)
		l.put("h/c", v2)
		l.reclaim()
		p := OptimizePolicy{Profile: "archive", WholeWeight: c.whole, AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", MaxDepth: 2, MaxBases: 2, MinSaving: .05, noStaticFrames: true}}
		rep := l.optimize(p)
		if rep.Failed != 0 {
			t.Fatalf("%+v", rep.Changes)
		}
		l.reclaim()
		want := byte(0)
		files, err := l.s.authFiles()
		mustOK(t, err)
		for _, f := range files {
			r, err := l.s.authLoad(f)
			mustOK(t, err)
			if r == nil || r.Form != authFormDelta {
				continue
			}
			blob, err := l.s.authRecordBlob(r)
			mustOK(t, err)
			h, _, err := xdParseHeader(blob)
			mustOK(t, err)
			for _, fr := range h.frames {
				if fr.mode&xdModeLZRC != 0 {
					want = rgProgLZRC
				} else {
					want = max(want, rgProgDeflate)
				}
			}
		}
		if want != c.codec {
			t.Fatalf("whole weight %g published program codec %d, want %d", c.whole, want, c.codec)
		}
		var seen [3][3]int
		for i := range seen { // without a cache, filling it, reading it
			pol := OptimizePolicy{noPlanCache: i == 0}.norm()
			g, err := l.s.rgBuild(t.Context(), pol)
			mustOK(t, err)
			seen[i] = kinds(g)
			if g.pc != nil {
				g.pc.finish(false)
				if i == 2 && g.pc.st.LayoutHits == 0 {
					t.Error("the layout was not read back")
				}
			}
			g.close()
		}
		if seen[0] != seen[1] || seen[0] != seen[2] || seen[0][want] == 0 {
			t.Fatalf("whole weight %g: published codec %d, pieces by codec %v", c.whole, want, seen)
		}
	}
}

// TestDF129KeptPinIsStable: a pin that serves dependents is not replaced by the same pin: once a plan is published and its
// garbage collected, no profile plans anything more (the kept pin was charged a record the CDC option was not).
func TestDF129KeptPinIsStable(t *testing.T) {
	dfPackDeflate(t) // the hot budget admits these links by a narrow margin, at DEFLATE prices
	for _, prof := range []string{"mixed", "hot"} {
		l := newAuthLab(t)
		v := b5Text(81, 384<<10)
		for i := range 5 {
			l.put("doc", v)
			v = b5Mutate(v, uint64(100+i), 10)
		}
		l.reclaim()
		linked := false
		for pass := range 4 {
			p := OptimizePolicy{Profile: prof, AuthPolicy: AuthPolicy{Order: "newest", Apply: true, noStaticFrames: true}}
			if prof == "hot" {
				p.WholeBudget = 10
			}
			rep := l.optimize(p)
			for _, c := range rep.Changes {
				linked = linked || len(c.Bases) > 0
				if pass >= 2 || c.From == "keep-pin" && pass > 0 {
					t.Errorf("%s pass %d still plans %s: %s to %s", prof, pass, c.SHA[:8], c.From, c.To)
				}
			}
			l.reclaim()
		}
		if !linked && os.Getenv("ZEROS3_G1_RETIRE_ALL") == "" {
			t.Errorf("%s: no delta was planned", prof)
		}
		l.exact(prof)
	}
}
