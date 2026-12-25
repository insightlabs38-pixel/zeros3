package main

import (
	"cmp"
	"math"
	"math/bits"
	mrand "math/rand/v2"
	"slices"
	"testing"
)

// DF95: the read model's touch set is dense and generation-stamped and its table searches are written out. The
// reference below is the read model as it was before DF95 (map-based set, slices.BinarySearchFunc), kept
// verbatim apart from recursing into itself; the tests require bit-identical sparse, whole and per-read prices.

type df95RefTouch struct {
	m               map[int32]uint64
	own             map[int32]bool
	replay          *float64
	whole           bool
	structuredRange bool
	dicts           map[[3]int64]bool
}

func df95NewRef() df95RefTouch {
	return df95RefTouch{m: map[int32]uint64{}, own: map[int32]bool{}, replay: new(float64), dicts: map[[3]int64]bool{}}
}

func (t df95RefTouch) mark(c int32, m uint64, depth int) {
	t.m[c] |= m
	if depth == 0 {
		t.own[c] = true
	}
}

func df95RefTouchRead(g *rgGraph, e *rgEval, v int32, a, b int64, t df95RefTouch, depth int) {
	if a >= b || depth > authHardDepth+1 {
		return
	}
	o := e.opt(v)
	if depth == 0 {
		t.structuredRange = b-a <= authStructuredRangeMax && (a > 0 || b < g.nodes[v].size)
	}
	_, touched := t.m[-1-v]
	if o.kind != rgCDC && !o.pin() {
		t.mark(-1-v, 0, depth)
	}
	if depth > 0 && o.structured && !t.structuredRange {
		if !touched {
			for _, p := range o.comps {
				t.mark(p, ^uint64(0), depth)
			}
			*t.replay += g.model.Copy * float64(g.nodes[v].size)
		}
		return
	}
	for _, p := range o.hdr {
		t.mark(p, ^uint64(0), depth)
	}
	if o.splice && len(o.segs) > 0 {
		df95RefSplice(g, e, v, o, a, b, t, depth)
		return
	}
	if o.replay != rgReplayNone {
		*t.replay += g.replayUS(o, a, b, t.whole)
	}
	if o.canon && len(o.bases) == 1 {
		size := max(g.nodes[v].size, 1)
		if o.replay == rgReplayExe {
			df95RefTouchRead(g, e, o.bases[0], max(0, a-exeLookBack), min(o.plain, b+exeBlock/2), t, depth+1)
			df95RefTouchRead(g, e, o.bases[0], size, o.plain, t, depth+1)
			return
		}
		pa, pb := a*o.plain/size, (b*o.plain+size-1)/size
		pa = max(0, pa-rgReplayCost[o.replay].Warm)
		pb = min(o.plain, pb+64<<10)
		if a == 0 && b >= size {
			pa, pb = 0, o.plain
		}
		df95RefTouchRead(g, e, o.bases[0], pa, pb, t, depth+1)
		return
	}
	k, _ := slices.BinarySearchFunc(o.units, a, func(u rgUnit, x int64) int { return cmp.Compare(u.tend, x+1) })
	for ; k < len(o.units) && o.units[k].tpos < b; k++ {
		u := o.units[k]
		if len(o.compiledCPU) > 0 {
			*t.replay += o.compiledCPU[k]
		}
		for p := u.p0; p < u.p1; p++ {
			if o.chunky && g.model.Block > 0 && g.clen[o.pieces[p]] > g.model.Block {
				lo, hi := max(a, u.tpos)-u.tpos, min(b, u.tend)-u.tpos
				blk := g.model.Block
				var m uint64
				for x := lo / blk; x <= (hi-1)/blk && x < 63; x++ {
					m |= 1 << x
				}
				if (hi-1)/blk >= 63 {
					m = ^uint64(0)
				}
				t.mark(o.pieces[p], m, depth)
			} else {
				t.mark(o.pieces[p], ^uint64(0), depth)
			}
		}
	}
	copies := o.copies
	if o.copies32 != nil {
		copies = make([]rgCopy, o.copyCount())
		for i := range copies {
			copies[i] = o.copyAt(i)
		}
	}
	c, _ := slices.BinarySearchFunc(copies, a, func(x rgCopy, y int64) int { return cmp.Compare(x.tpos+x.n, y+1) })
	for ; c < len(copies) && copies[c].tpos < b; c++ {
		cp := copies[c]
		lo, hi := max(a, cp.tpos), min(b, cp.tpos+cp.n)
		df95RefTouchRead(g, e, o.bases[cp.base], cp.off+lo-cp.tpos, cp.off+hi-cp.tpos, t, depth+1)
	}
	dk, _ := slices.BinarySearchFunc(o.dicts, a, func(x rgCopy, y int64) int { return cmp.Compare(x.tpos+x.n, y+1) })
	for k := dk; k < len(o.dicts) && o.dicts[k].tpos < b; k++ {
		if d := o.dicts[k]; a < d.tpos+d.n {
			key := [3]int64{int64(o.bases[d.base]), d.off, o.dictN[k]}
			if t.dicts[key] {
				continue
			}
			t.dicts[key] = true
			df95RefTouchRead(g, e, o.bases[d.base], d.off, d.off+o.dictN[k], t, depth+1)
		}
	}
}

func df95RefSplice(g *rgGraph, e *rgEval, v int32, o *rgOpt, a, b int64, t df95RefTouch, depth int) {
	if t.whole && a == 0 && b >= g.nodes[v].size {
		*t.replay += rgReplayCost[rgReplaySplice].Whole * float64(o.plain)
		df95RefTouchRead(g, e, o.bases[0], 0, o.plain, t, depth+1)
		return
	}
	k, _ := slices.BinarySearchFunc(o.segs, a, func(s rgSeg, x int64) int { return cmp.Compare(s.out+s.outLen, x+1) })
	for ; k < len(o.segs) && o.segs[k].out < b; k++ {
		sg := &o.segs[k]
		lo, hi := max(a, sg.out)-sg.out, min(b, sg.out+sg.outLen)-sg.out
		switch sg.kind {
		case splCopy:
			df95RefTouchRead(g, e, o.bases[0], sg.plain+lo, sg.plain+hi, t, depth+1)
		case splPage:
			per := 0.004
			switch int(sg.codec) {
			case repPQCodecZstd:
				per = 0.012
			case repPQCodecBrotli:
				per = 0.05
			}
			*t.replay += 80 + per*float64(sg.plainLen+sg.outLen)
			df95RefTouchRead(g, e, o.bases[0], sg.plain, sg.plain+sg.plainLen, t, depth+1)
		case splRep:
			c := rgReplayCost[sg.codec]
			*t.replay += c.Fixed + c.Byte*float64(hi-lo)
			pa, pb := lo*sg.plainLen/sg.outLen, (hi*sg.plainLen+sg.outLen-1)/sg.outLen
			df95RefTouchRead(g, e, o.bases[0], sg.plain+max(0, pa-c.Warm), sg.plain+min(sg.plainLen, pb+64<<10), t, depth+1)
		}
	}
}

func df95RefFeatures(g *rgGraph, t df95RefTouch) (f rgFeatures) {
	for c, m := range t.m {
		if c < 0 {
			f.nodes++
			continue
		}
		k := 1
		if t.own[c] {
			k = 0
		}
		n := g.clen[c]
		if m != ^uint64(0) && g.model.Block > 0 {
			n = min(n, int64(bits.OnesCount64(m))*g.model.Block)
			f.rec[k]++
		}
		f.rec[k]++
		if g.craw[c] {
			f.raw[k] += n
		} else {
			f.infl[k] += n
		}
	}
	return
}

func df95RefCost(g *rgGraph, t df95RefTouch) float64 {
	f := df95RefFeatures(g, t)
	md := g.model
	return md.Fixed + float64(f.nodes)*md.Node + float64(f.rec[0])*md.Rec + float64(f.infl[0])*md.Byte + float64(f.raw[0])*md.RawByte +
		float64(f.rec[1])*md.RecB + float64(f.infl[1])*md.ByteB + float64(f.raw[1])*md.RawByte + *t.replay
}

func df95RefSparse(g *rgGraph, e *rgEval, v int32) float64 {
	nd := g.nodes[v]
	if !nd.live || nd.size == 0 {
		return 0
	}
	var c4, c64 float64
	for k, p := range rgProbes(nd.size) {
		t := df95NewRef()
		df95RefTouchRead(g, e, v, p[0], p[1], t, 0)
		us := df95RefCost(g, t)
		us += float64(p[1]-p[0]) * g.model.Copy * float64(1+max(e.depth(v), 0))
		if k < 8 {
			c4 += us / 8
		} else {
			c64 += us / 4
		}
	}
	return (c4 + c64) / 2
}

func df95RefWhole(g *rgGraph, e *rgEval, v int32) float64 {
	nd := g.nodes[v]
	if !nd.live || nd.size == 0 {
		return 0
	}
	t := df95NewRef()
	t.whole = true
	df95RefTouchRead(g, e, v, 0, nd.size, t, 0)
	var recs, dec, raw, infl int64
	var prog [rgProgLZRC + 1]int64
	for c := range t.m {
		if c >= 0 {
			recs++
			if k := g.cprog[c]; k != 0 {
				prog[k] += g.clen[c]
			} else if g.craw[c] {
				raw += g.clen[c]
			} else {
				infl += g.clen[c]
			}
			if !g.craw[c] {
				dec += g.clen[c]
			}
		}
	}
	if w := g.model.Whole; *t.replay == 0 { // DF129
		return g.model.Fixed + float64(recs)*w.Rec + float64(nd.size)*w.Out + float64(raw)*w.Raw + float64(infl)*w.Infl +
			float64(prog[rgProgDeflate])*w.Prog + float64(prog[rgProgLZRC])*w.LZRC
	}
	return g.model.Fixed + float64(recs)*g.model.WRec + float64(dec)*g.model.WByte + float64(nd.size)*g.model.WCopy*float64(max(e.depth(v), 0)) + *t.replay
}

// df95RandGraph builds a random representation graph: every node has a CDC option tiling it with pieces and
// several derived options (deltas over random bases, cycles included, with header pieces, primed dictionary
// frames, restartable chunky pieces, codec replay, structured materialization, compiled unit CPU, canonical
// wrappers and splice tables). Components are shared across options and nodes.
func df95RandGraph(r *mrand.Rand) (*rgGraph, []int32) {
	n := 2 + r.IntN(7)
	nc := 4 + r.IntN(40)
	g := &rgGraph{pol: OptimizePolicy{}.norm(), model: rgDefaultModel, block: 4096}
	if r.IntN(2) == 0 {
		g.model.Block = int64(1 << (10 + r.IntN(6)))
	}
	for range nc {
		l := int64(1 + r.IntN(200<<10))
		g.clen = append(g.clen, l)
		g.cphys = append(g.cphys, l/2+1)
		g.craw = append(g.craw, r.IntN(3) == 0)
		g.cprog = append(g.cprog, byte(l%3))
		g.ext = append(g.ext, 0)
	}
	sizes := make([]int64, n)
	for i := range n {
		sizes[i] = int64(r.IntN(400 << 10))
		if r.IntN(8) == 0 {
			sizes[i] = int64(r.IntN(64))
		}
	}
	units := func(o *rgOpt, size int64, lit bool) {
		var pos int64
		for pos < size {
			n := min(size-pos, int64(1+r.IntN(80<<10)))
			if lit && r.IntN(2) == 0 {
				pos += n
				continue
			}
			p0 := int32(len(o.pieces))
			for range 1 + r.IntN(3) {
				c := int32(r.IntN(nc))
				o.pieces = append(o.pieces, c)
				if !slices.Contains(o.comps, c) {
					o.comps = append(o.comps, c)
				}
			}
			o.units = append(o.units, rgUnit{tpos: pos, tend: pos + n, p0: p0, p1: int32(len(o.pieces))})
			pos += n
		}
	}
	for i := range n {
		nd := &rgNode{size: sizes[i], live: r.IntN(5) != 0}
		cdc := &rgOpt{kind: rgCDC, chunky: true}
		units(cdc, sizes[i], false)
		nd.opts = append(nd.opts, cdc)
		for range r.IntN(5) {
			o := &rgOpt{kind: rgDelta, chunky: r.IntN(3) == 0}
			nb := 1 + r.IntN(2)
			for range nb {
				o.bases = append(o.bases, int32(r.IntN(n)))
			}
			units(o, sizes[i], true)
			if r.IntN(3) == 0 {
				o.hdr = append(o.hdr, int32(r.IntN(nc)))
			}
			var pos int64
			for pos < sizes[i] {
				l := min(sizes[i]-pos, int64(1+r.IntN(30<<10)))
				if r.IntN(3) != 0 {
					s := int32(r.IntN(nb))
					bs := sizes[o.bases[s]]
					if bs > 0 {
						l = min(l, bs)
						o.copies = append(o.copies, rgCopy{tpos: pos, n: l, off: r.Int64N(bs - l + 1), base: s})
					}
				}
				pos += l + int64(r.IntN(4<<10))
			}
			if r.IntN(4) == 0 && sizes[i] > 0 {
				var pos int64
				for pos < sizes[i] {
					l := min(sizes[i]-pos, int64(1+r.IntN(60<<10)))
					s := int32(r.IntN(nb))
					if bs := sizes[o.bases[s]]; bs > 0 {
						dn := r.Int64N(min(bs, 32<<10) + 1)
						o.dicts = append(o.dicts, rgCopy{tpos: pos, n: l, off: r.Int64N(bs - dn + 1), base: s})
						o.dictN = append(o.dictN, dn)
					}
					pos += l
				}
			}
			switch r.IntN(9) {
			case 0:
				o.replay = byte(1 + r.IntN(5))
				o.rfix = float64(r.IntN(500))
			case 1:
				o.structured = true
			case 2:
				for range o.units {
					o.compiledCPU = append(o.compiledCPU, r.Float64()*300)
				}
			case 3:
				o.canon, o.bases = true, o.bases[:1]
				o.replay = byte(1 + r.IntN(5))
				o.plain = sizes[o.bases[0]]
				o.copies, o.dicts, o.dictN = nil, nil, nil
			case 4:
				o.kind, o.splice, o.bases = rgRep, true, o.bases[:1]
				o.plain = sizes[o.bases[0]]
				o.copies, o.dicts, o.dictN = nil, nil, nil
				var out int64
				for out < sizes[i] && o.plain > 0 {
					l := min(sizes[i]-out, int64(1+r.IntN(50<<10)))
					pl := min(o.plain, int64(1+r.IntN(50<<10)))
					sg := rgSeg{out: out, outLen: l, plain: r.Int64N(o.plain - pl + 1), plainLen: pl, kind: byte([]int{splCopy, splPage, splRep}[r.IntN(3)])}
					if sg.kind == splCopy {
						sg.plainLen = min(pl, l)
					}
					if sg.kind == splRep {
						sg.codec = byte(1 + r.IntN(4))
					}
					o.segs = append(o.segs, sg)
					out += l
				}
			}
			nd.opts = append(nd.opts, o)
		}
		g.nodes = append(g.nodes, nd)
	}
	sel := make([]int32, n)
	for i, nd := range g.nodes {
		sel[i] = int32(r.IntN(len(nd.opts)))
	}
	return g, sel
}

func TestDF95ReadModelExact(t *testing.T) {
	r := mrand.New(mrand.NewPCG(95, 1))
	priced := 0
	for it := range 1500 {
		g, sel := df95RandGraph(r)
		e := newRGEval(g, sel)
		for round := range 3 {
			if round > 0 { // move a few contents and price again: the stamps carry over between reads
				for range 1 + r.IntN(3) {
					v := int32(r.IntN(len(g.nodes)))
					e.set(v, int32(r.IntN(len(g.nodes[v].opts))))
				}
			}
			for v := range int32(len(g.nodes)) {
				want, wantW := df95RefSparse(g, e, v), df95RefWhole(g, e, v)
				got, gotW := g.sparseCost(e, v), g.wholeCost(e, v)
				if math.Float64bits(got) != math.Float64bits(want) || math.Float64bits(gotW) != math.Float64bits(wantW) {
					t.Fatalf("graph %d round %d node %d: sparse %v want %v, whole %v want %v", it, round, v, got, want, gotW, wantW)
				}
				if g.nodes[v].size > 0 {
					a := r.Int64N(g.nodes[v].size)
					b := a + 1 + r.Int64N(g.nodes[v].size-a)
					ref := df95NewRef()
					df95RefTouchRead(g, e, v, a, b, ref, 0)
					st := g.readStats(e, v, a, b)
					if st.f != df95RefFeatures(g, ref) {
						t.Fatalf("graph %d node %d [%d,%d): features %+v want %+v", it, v, a, b, st.f, df95RefFeatures(g, ref))
					}
				}
				priced++
			}
		}
	}
	t.Logf("%d reads priced", priced)
}

// TestDF95TouchStamps covers the generation wrap: a stale stamp must never read as a member.
func TestDF95TouchStamps(t *testing.T) {
	ts := newRGTouch()
	ts.mark(3, 1, 0)
	ts.mark(-1-2, 0, 1)
	if !ts.has(3) || !ts.has(-3) || ts.has(4) || ts.nodes != 1 || len(ts.keys) != 1 {
		t.Fatal("membership")
	}
	ts.gen = math.MaxUint32
	ts.stamp[3], ts.nstamp[2] = ts.gen, ts.gen
	ts.reset() // wraps to 0: arrays cleared, generation restarts at 1
	if ts.gen != 1 || ts.has(3) || ts.has(-3) || len(ts.keys) != 0 || ts.nodes != 0 {
		t.Fatalf("wrap: gen %d", ts.gen)
	}
	ts.mark(3, 2, 1)
	ts.mark(3, 4, 1)
	if ts.mask[3] != 6 || ts.ownStamp[3] == ts.gen {
		t.Fatalf("mask %d", ts.mask[3])
	}
}

func TestDF95FirstSearch(t *testing.T) {
	r := mrand.New(mrand.NewPCG(95, 2))
	for range 2000 {
		var us []rgUnit
		var cs []rgCopy
		var pos int64
		for range r.IntN(20) {
			l := int64(1 + r.IntN(100))
			us = append(us, rgUnit{tpos: pos, tend: pos + l})
			cs = append(cs, rgCopy{tpos: pos, n: l})
			pos += l + int64(r.IntN(3))
		}
		for range 20 {
			a := r.Int64N(pos+5) - 2
			wu, _ := slices.BinarySearchFunc(us, a, func(u rgUnit, x int64) int { return cmp.Compare(u.tend, x+1) })
			wc, _ := slices.BinarySearchFunc(cs, a, func(c rgCopy, x int64) int { return cmp.Compare(c.tpos+c.n, x+1) })
			if rgFirstUnit(us, a) != wu || rgFirstCopy(cs, a) != wc {
				t.Fatalf("a=%d", a)
			}
		}
	}
}
