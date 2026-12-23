package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// TestDF152SharedPrices: whatever the moves, a selection's bytes are the record files, what each kept component adds by itself and every
// phrase of the kept ones once; a component alone costs its price; without shared phrases nothing changes.
func TestDF152SharedPrices(t *testing.T) {
	for seed := range uint64(60) {
		r := rand.New(rand.NewPCG(seed, 152))
		g := &rgGraph{pol: OptimizePolicy{MigrationWeight: 0.1}, block: 4096}
		nc, np := 20+r.IntN(30), 1+r.IntN(40)
		h := &rgShare{own: make([]int64, nc), phrases: make([][]int32, nc), cost: make([]int32, np)}
		for p := range h.cost {
			h.cost[p] = int32(1 + r.IntN(500))
		}
		for c := range nc {
			g.cphys = append(g.cphys, 0)
			h.own[c] = int64(r.IntN(3000))
			g.cphys[c] = h.own[c]
			for p := range int32(np) {
				if r.IntN(6) == 0 {
					h.phrases[c] = append(h.phrases[c], p)
					g.cphys[c] += int64(h.cost[p])
				}
			}
			g.ext = append(g.ext, int32(max(0, r.IntN(12)-10)))
		}
		if seed%4 > 0 {
			g.share = h
		}
		for v := range int32(12) {
			nd := &rgNode{size: 1 << 20, live: v%5 != 4}
			for k := range 1 + r.IntN(4) {
				o := &rgOpt{kind: rgCDC, chunky: true, meta: 100}
				if k > 0 && v > 0 {
					o = &rgOpt{kind: rgDelta, meta: 200, bases: []int32{int32(r.IntN(int(v)))}}
				}
				for c := range int32(nc) {
					if r.IntN(8) == 0 {
						o.comps = append(o.comps, c)
					}
				}
				nd.opts = append(nd.opts, o)
			}
			g.nodes = append(g.nodes, nd)
		}
		e := newRGEval(g, make([]int32, len(g.nodes)))
		check := func() {
			t.Helper()
			want, held := e.meta, map[int32]bool{}
			for c, n := range e.ref {
				if n == 0 {
					continue
				}
				if g.share == nil {
					want += g.cphys[c]
					continue
				}
				want += h.own[c]
				for _, p := range h.phrases[c] {
					held[p] = true
				}
			}
			for p := range held {
				want += int64(h.cost[p])
			}
			if fresh := newRGEval(g, slices.Clone(e.sel)); e.bytes != want || fresh.bytes != want {
				t.Fatalf("seed %d: %d bytes kept up to date, %d counted afresh, want %d", seed, e.bytes, fresh.bytes, want)
			}
		}
		check()
		for range 200 {
			v := int32(r.IntN(len(g.nodes)))
			o := int32(r.IntN(len(g.nodes[v].opts)))
			before := e.bytes
			old := e.sel[v]
			e.set(v, o)
			if r.IntN(2) == 0 { // a trial taken back leaves no trace
				if e.set(v, old); e.bytes != before {
					t.Fatalf("seed %d: a move and its undoing went from %d to %d bytes", seed, before, e.bytes)
				}
			}
			check()
		}
	}
}

// df152Batch stores recs as chunks and returns them as a batch.
func df152Batch(t *testing.T, s *Store, recs [][]byte) (batch []compactCandidate) {
	t.Helper()
	for i, b := range recs {
		sum := sha256.Sum256(b)
		_, err := s.casWrite(b)
		mustOK(t, err)
		batch = append(batch, compactCandidate{sum: sum, size: int64(len(recs[i]))})
	}
	return
}

// TestDF152RelatedRecords: records that repeat one another are found in any mixture, in order and at any worker count; small families and
// unrelated records stay together, and nothing is lost or doubled.
func TestDF152RelatedRecords(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	r := rand.New(rand.NewPCG(1, 152))
	of := map[[32]byte]int{}
	var recs [][]byte
	add := func(f int, b []byte) { of[sha256.Sum256(b)] = f; recs = append(recs, b) }
	notice := b5Text(49, 300)            // under a hundredth of a record: what everything has in common makes no family
	for f, n := range []int{45, 40, 8} { // about 1.8, 1.6 and 0.3 MB
		for _, b := range df132Values(df137Schemas(uint64(50+f), n)) {
			add(f, append(slices.Clone(notice), b...))
		}
	}
	for range 40 {
		b := make([]byte, 10<<10)
		for i := range b {
			b[i] = byte(r.Uint32())
		}
		add(3, b)
	}
	r.Shuffle(len(recs), func(i, j int) { recs[i], recs[j] = recs[j], recs[i] })
	batch := df152Batch(t, s, recs)
	at := map[[32]byte]int{}
	for i, c := range batch {
		at[c.sum] = i
	}
	var first [][]compactCandidate
	for _, workers := range []int{1, 4} {
		steps := 0
		gs, err := s.relatedRecords(batch, packEncoding{Compress: true, fanout: func(int) int { return workers }, checkpoint: func() error { steps++; return nil }})
		mustOK(t, err)
		if steps == 0 {
			t.Fatal("the pass cannot pause it")
		}
		if first == nil {
			first = gs
		} else if !slices.EqualFunc(first, gs, func(a, b []compactCandidate) bool { return slices.Equal(a, b) }) {
			t.Fatal("the families depend on the number of workers")
		}
	}
	n := 0
	seen := map[int]bool{}
	for k, g := range first {
		n += len(g)
		if !slices.IsSortedFunc(g, func(a, b compactCandidate) int { return at[a.sum] - at[b.sum] }) {
			t.Fatalf("group %d is out of order", k)
		}
		fs := map[int]int{}
		for _, c := range g {
			fs[of[c.sum]]++
		}
		if k == 0 {
			if fs[2] != 8 || fs[3] != 40 || len(fs) != 2 {
				t.Fatalf("the rest holds %v", fs)
			}
			continue
		}
		if len(fs) != 1 {
			t.Fatalf("group %d mixes families: %v", k, fs)
		}
		for f := range fs {
			seen[f] = true
		}
	}
	if n != len(batch) || len(first) != 3 || !seen[0] || !seen[1] {
		t.Fatalf("%d groups hold %d of %d records", len(first), n, len(batch))
	}
	stop := fmt.Errorf("stop")
	if _, err := s.relatedRecords(batch, packEncoding{checkpoint: func() error { return stop }}); err != stop {
		t.Fatalf("a cancelled pass went on: %v", err)
	}
	if gs, err := s.relatedRecords(first[1], packEncoding{}); err != nil || len(gs) != 1 {
		t.Fatalf("one family was split into %d", len(gs))
	}
}

// TestDF152RepeatLimits: the packs a pass may take go to those that repeat the fresh ones, whatever their size.
func TestDF152RepeatLimits(t *testing.T) {
	seg := func(from, n int) map[uint64]float64 {
		m := map[uint64]float64{}
		for i := range n {
			m[uint64(from+i)] = 10
		}
		return m
	}
	costs := []map[uint64]float64{seg(0, 300), seg(5000, 20), seg(6000, 20), seg(7000, 20), seg(0, 400)} // the last, largest one holds the fresh one
	dead, size := make([]int64, 5), []int64{3000, 200, 200, 200, 4000}
	fixed := []bool{true, false, false, false, false}
	lim := &repeatLimits{packs: 1, room: 1 << 20, bytes: 1 << 20, content: []int64{3000, 200, 200, 200, 4000}}
	if in, gain := repeatGroup(costs, dead, size, fixed, lim); !slices.Equal(in, []bool{true, false, false, false, true}) || gain[4] != 3000 {
		t.Fatalf("took %v, gains %v", in, gain)
	}
	for _, l := range []repeatLimits{{packs: 0, room: 1 << 20, bytes: 1 << 20}, {packs: 9, room: 3999, bytes: 1 << 20}, {packs: 9, room: 1 << 20, bytes: 3999}} {
		l.content = lim.content
		if in, _ := repeatGroup(costs, dead, size, fixed, &l); in[4] {
			t.Fatalf("limits %+v were not kept", l)
		}
	}
}

// TestDF152SketchCounts: a sketch accounts for what its pack holds, also where records repeat themselves; counting a window once a record
// left four fifths of such packs out, and they were never found worth joining.
func TestDF152SketchCounts(t *testing.T) {
	g1CDCSpecific(t, "layout")
	objs := map[string][]byte{}
	for i := range 60 {
		var b []byte
		block := b5Text(uint64(900+i), 6<<10)
		for k := range 6 {
			b = append(fmt.Appendf(b, "%d %d\n", i, k), block...)
		}
		objs[fmt.Sprintf("schemas/%03d.yaml", i)] = b
	}
	s, err := OpenStore(df132Store(t, objs))
	mustOK(t, err)
	defer s.Close()
	rr, err := s.reachabilityScan(false, nil)
	mustOK(t, err)
	st := s.packSnap()
	var size, counted float64
	for _, u := range packUsagesForState(st, rr.liveSet()) {
		k, err := st.sketch(u, 1)
		mustOK(t, err)
		size += float64(u.Size)
		for _, g := range k.segs {
			counted += float64(g.cost)
		}
	}
	if counted < size*0.7 || counted > size*1.3 {
		t.Fatalf("sketches count %.0f of %.0f bytes", counted, size)
	}
}

// TestDF152FamilyPacks: a served store whose segments mix two growing families ends with a pack for each, smaller than one for both;
// passes come to rest, also after a restart, and what is deleted goes without the other family's pack being written again.
func TestDF152FamilyPacks(t *testing.T) {
	g1CDCSpecific(t, "layout")
	opt := df72TestOpts()
	opt.TargetBytes = defaultPackTargetBytes
	run := func(t *testing.T, related bool) (total int64) {
		defer func(v bool) { relatedPacks = v }(relatedPacks)
		relatedPacks = related
		dir := t.TempDir()
		s := b4OpenMaint(t, dir)
		mustOK(t, s.CreateBucket("b"))
		want := map[string][]byte{}
		settle := func() {
			t.Helper()
			for range 12 {
				if rep := df85Pass(t, s, opt); rep.foundNothing() {
					return
				}
			}
			t.Fatal("passes did not settle")
		}
		type pack struct {
			size int64
			fam  map[byte]int
		}
		packs := func() (out map[string]pack) {
			out = map[string]pack{}
			fam := map[[32]byte]byte{}
			mustOK(t, s.eachLiveManifest(nil, func(lm liveMan) error {
				for _, c := range lm.man.Chunks {
					sum, _ := decodeHexSHA256(c.SHA256)
					fam[sum] = lm.key[0]
				}
				return nil
			}))
			st := s.packSnap()
			for i, p := range st.packs {
				if p.open || st.gone != nil && st.isGone(uint32(i)) {
					continue
				}
				x := pack{p.size, map[byte]int{}}
				_, es, err := loadPackFile(p.path)
				mustOK(t, err)
				for _, e := range es {
					if f, ok := fam[e.sha]; ok {
						x.fam[f]++
					}
				}
				out[p.id] = x
			}
			return
		}
		a, b := df137Schemas(70, 60), df137Schemas(71, 60)
		for rel := range 2 {
			for i, k := range df132Keys(a) {
				if i%2 == rel {
					df85Put(t, s, want, "a/"+k, a[k])
					df85Put(t, s, want, "b/"+k, b[k])
				}
			}
			s.sealSegments()
			settle()
		}
		before := packs()
		for id, p := range before {
			if total += p.size; related && len(p.fam) > 1 {
				t.Fatalf("pack %s mixes the families: %v", id, p.fam)
			}
		}
		if !related {
			mustOK(t, s.Close())
			return
		}
		mustOK(t, s.Close())
		b4Verify(t, dir, want)
		s = b4OpenMaint(t, dir)
		settle()
		if after := packs(); len(after) != len(before) {
			t.Fatalf("a settled store went from %d packs to %d after a restart", len(before), len(after))
		}
		for k := range want {
			if strings.HasPrefix(k, "b/") {
				mustOK(t, s.DeleteObject("b", k))
				delete(want, k)
			}
		}
		s.maintPruneHistory(0)
		settle()
		kept := 0
		for id, p := range packs() {
			if _, ok := before[id]; ok && p.fam['a'] > 0 {
				kept++
			}
			if p.fam['b'] > 0 {
				t.Fatal("deleted content is still packed")
			}
		}
		if kept == 0 {
			t.Fatal("deleting one family rewrote the other")
		}
		mustOK(t, s.Close())
		b4Verify(t, dir, want)
		return
	}
	apart, mixed := run(t, true), run(t, false)
	if apart >= mixed {
		t.Fatalf("%d bytes in family packs, %d in mixed ones", apart, mixed)
	}
	t.Logf("%d bytes in family packs, %d in mixed ones", apart, mixed)
}

// df152Pool is n documents of about 12 KB put together from one pool of blocks: one or two of them cover little of another, all
// the others together nearly everything.
func df152Pool(seed uint64, n int) map[string][]byte {
	r := rand.New(rand.NewPCG(seed, 152))
	pool := make([][]byte, 48)
	for i := range pool {
		pool[i] = b5Text(seed*977+uint64(i), 1000)
	}
	objs := map[string][]byte{}
	for i := range n {
		var b []byte
		for _, k := range r.Perm(len(pool))[:12] {
			b = append(b, pool[k]...)
			b = fmt.Appendf(b, "%x\n", r.Uint64())
		}
		objs[fmt.Sprintf("pool/%03d", i)] = b
	}
	return objs
}

// TestDF152ArchivePlan: a plan for size keeps near copies whole where their pack shares them, instead of a delta for each. It takes
// less when packed, comes to rest, survives the loss of members and reads back exactly; a plan with a read price does not change.
func TestDF152ArchivePlan(t *testing.T) {
	g1CDCSpecific(t, "layout")
	plan := func(alone bool, profile string) (l *authLab, pol OptimizePolicy, rep OptimizeReport) {
		l = newAuthLab(t)
		for k, b := range df152Pool(80, 120) {
			l.put(k, b)
		}
		pol = defaultServeOptimizePolicy()
		pol.Profile, pol.noPackShare = profile, alone
		rep, err := l.s.AuthorityOptimize(context.Background(), pol)
		mustOK(t, err)
		if rep.Failed != 0 {
			t.Fatalf("%+v", rep)
		}
		return
	}
	packed := func(l *authLab) (n int64) {
		l.s.sealSegments()
		mustOK(t, l.s.Close())
		_, err := gcCollect(l.dir, true)
		mustOK(t, err)
		_, err = compactStore(l.dir, authCompactOpts())
		mustOK(t, err)
		df132Repack(t, l.dir, "")
		l.open()
		_, _, n = l.s.packTotals()
		return
	}
	shared, pol, with := plan(false, "archive")
	single, _, without := plan(true, "archive")
	if with.Planned.SharedBytes == 0 || without.Planned.SharedBytes != 0 {
		t.Fatalf("shared bytes: %d priced, %d in the control", with.Planned.SharedBytes, without.Planned.SharedBytes)
	}
	if with.Planned.Deltas >= without.Planned.Deltas {
		t.Fatalf("%d deltas with shared prices, %d without", with.Planned.Deltas, without.Planned.Deltas)
	}
	a, b := packed(shared), packed(single)
	t.Logf("deltas %d and %d; packs %d and %d bytes; predicted %d and %d", with.Planned.Deltas, without.Planned.Deltas, a, b, with.Planned.Bytes, without.Planned.Bytes)
	if a*5 > b*4 {
		t.Fatalf("%d bytes packed, %d with every component priced alone", a, b)
	}
	if rep := shared.optimize(pol); rep.Applied != 0 || len(rep.Changes) != 0 {
		t.Fatalf("a second plan changed %d contents", len(rep.Changes))
	}
	r := rand.New(rand.NewPCG(3, 152))
	for k := range shared.want {
		if r.IntN(2) == 0 {
			mustOK(t, shared.s.DeleteObject("b", k))
			delete(shared.want, k)
		}
	}
	shared.s.maintPruneHistory(0)
	if rep := shared.optimize(pol); rep.Failed != 0 {
		t.Fatalf("%+v", rep)
	}
	for k, want := range shared.want {
		man := shared.man(k)
		if got := repReadAll(t, shared.s, man, byteRange{0, man.TotalLength - 1}); !bytes.Equal(got, want) {
			t.Fatalf("%s reads back changed", k)
		}
	}
	if vr, err := shared.s.Verify(true); err != nil || !vr.OK() {
		t.Fatalf("verify: %v %+v", err, vr.Issues)
	}
	// Versions that do not compress: no pack will ever share them, so nothing is priced as shared and the delta is taken.
	raw := newAuthLab(t)
	v := genRandomBytes(152, 256<<10)
	raw.put("raw/0", v)
	raw.put("raw/1", append(slices.Clone(v), genRandomBytes(153, 3<<10)...))
	if rep := raw.optimize(pol); rep.Planned.SharedBytes != 0 || rep.CDCOnly.SharedBytes != 0 || rep.Planned.Deltas != 1 {
		t.Fatalf("raw versions: %d bytes priced as shared, %d deltas", rep.CDCOnly.SharedBytes, rep.Planned.Deltas)
	}
	_, _, x := plan(false, "mixed")
	_, _, y := plan(true, "mixed")
	if p, q := x.Planned, y.Planned; p.Bytes != q.Bytes || p.Deltas != q.Deltas || p.CDC != q.CDC || p.WriteBytes != q.WriteBytes || p.SharedBytes != 0 {
		t.Fatalf("a plan with a read price changed: %+v, %+v", x.Planned, y.Planned)
	}
}
