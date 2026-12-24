package main

// DF155: what passes know about sealed packs is kept (packLedger), groups are chosen by what packs share, and held space
// pays for its own removal (maintRealize).

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// df155Clock lets a test move the maintenance clock.
func df155Clock(t *testing.T) func(time.Duration) {
	now := time.Now()
	old := maintNow
	maintNow = func() time.Time { return now }
	t.Cleanup(func() { maintNow = old })
	return func(d time.Duration) { now = now.Add(d) }
}

// df155Numbers is float data of many magnitudes with noise below: a numeric record saves about a seventh of it, too little for archiveMinBenefit.
func df155Numbers(seed uint64, n int) []byte {
	r := rand.New(rand.NewPCG(seed, 155))
	b := make([]byte, 0, 4*n)
	for range n {
		b = binary.LittleEndian.AppendUint32(b, math.Float32bits(float32(math.Exp2(16*r.Float64()))))
	}
	return b
}

// df155Archives is n opaque objects that take part of their content from a pool of opaque members, as wheels and jars of
// several releases do; no byte coder finds anything in one of them.
func df155Archives(seed uint64, n int) map[string][]byte {
	r := rand.New(rand.NewPCG(seed, 156))
	pool := make([][]byte, 24)
	for i := range pool {
		pool[i] = genRandomBytes(int64(seed)*1000+int64(i), 6<<10+r.IntN(6<<10))
	}
	objs := map[string][]byte{}
	for i := range n {
		b := genRandomBytes(int64(seed)*7000+int64(i), 40<<10)
		for range 2 {
			b = append(b, pool[r.IntN(len(pool))]...)
			b = append(b, genRandomBytes(r.Int64(), 200)...)
		}
		objs[fmt.Sprintf("a%d/%03d", seed, i)] = b
	}
	return objs
}

func df155Store(t *testing.T) (string, *Store, map[string][]byte) {
	t.Helper()
	g1CDCSpecific(t, "layout")
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	mustOK(t, s.CreateBucket("b"))
	return dir, s, map[string][]byte{}
}

func df155Put(t *testing.T, s *Store, want, objs map[string][]byte) {
	t.Helper()
	for _, k := range df132Keys(objs) {
		df85Put(t, s, want, k, objs[k])
	}
	s.sealSegments()
}

func df155Opts() MaintOptions {
	o := df72TestOpts()
	o.TargetBytes = defaultPackTargetBytes
	return o
}

func df155Size(s *Store) (n int64) {
	st := s.packSnap()
	for i, p := range st.packs {
		if !p.open && !st.isGone(uint32(i)) {
			n += p.size
		}
	}
	return
}

func df155Pass(t *testing.T, s *Store) MaintReport {
	t.Helper()
	rep, err := s.maintainOnline(context.Background(), df155Opts())
	mustOK(t, err)
	return rep
}

// TestDF155RentPaysForNumbers: a pack that would shrink by less than a quarter is left alone until the space it holds has paid for the
// rewrite, the pass names that time and the idle gate wakes for it, a restart keeps the account, and the result settles.
func TestDF155RentPaysForNumbers(t *testing.T) {
	move := df155Clock(t)
	dir, s, want := df155Store(t)
	objs := map[string][]byte{}
	for i := range 12 {
		objs[fmt.Sprintf("n%02d", i)] = df155Numbers(uint64(i), 48<<10)
	}
	df155Put(t, s, want, objs)
	size := df155Size(s)
	rep := df155Pass(t, s)
	if rep.PacksWritten != 0 || rep.RawDeclined == 0 || rep.RentDue == nil || !rep.foundNothing() {
		t.Fatalf("a new pack: %+v", rep)
	}
	k := s.maintIdleAt.Load()
	if due := rep.RentDue.Sub(maintNow()); due > sketchAfter+time.Second || k == nil || k.due.IsZero() || k.due.After(*rep.RentDue) {
		t.Fatalf("first look due in %v, the idle gate wakes at %+v", due, k)
	}
	move(sketchAfter + time.Second)
	if rep = df155Pass(t, s); rep.PacksWritten != 0 || rep.SketchBytes == 0 || rep.SketchBytes > size || !rep.foundNothing() {
		t.Fatalf("first look: %+v", rep)
	}
	due := rep.RentDue.Sub(maintNow())
	// The rent of a gain g is paid after realizeDays/g: 8 to 32 days for a quarter to a sixteenth.
	if days := due.Hours() / 24; days < realizeDays*4-4 || days > realizeDays/realizeMin-4 {
		t.Fatalf("due in %.1f more days", days)
	}
	move(due - time.Hour)
	mustOK(t, s.Close())
	s = b4OpenMaint(t, dir)
	if rep = df155Pass(t, s); rep.PacksWritten != 0 || rep.RawProbeBytes+rep.SketchBytes != 0 {
		t.Fatalf("before it is due: %+v", rep)
	}
	at := *rep.RentDue
	if d := at.Sub(maintNow()); d <= 0 || d > 2*time.Hour {
		t.Fatalf("a restart moved the due time: %v left of an hour", d)
	}
	move(2 * time.Hour)
	rep = df155Pass(t, s)
	if rep.RentPaid != 1 || rep.PacksWritten == 0 {
		t.Fatalf("due and not rewritten: %+v", rep)
	}
	freed := size - df155Size(s)
	if float64(freed) < realizeMin*float64(size) || freed*2 < rep.RentGain || freed > 2*rep.RentGain {
		t.Fatalf("freed %d of %d, expected %d", freed, size, rep.RentGain)
	}
	for range 3 {
		move(400 * 24 * time.Hour)
		if rep = df155Pass(t, s); !rep.foundNothing() || rep.SketchBytes != 0 {
			t.Fatalf("does not settle: %+v", rep)
		}
	}
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}

// TestDF155ArchivesThatRepeat: compressed files that repeat one another are found by their sketch although no coder finds
// anything in one of them, within a pack and across packs; random data of the same shape is read once and never rewritten.
func TestDF155ArchivesThatRepeat(t *testing.T) {
	for _, same := range []bool{true, false} {
		t.Run(fmt.Sprintf("repeats=%v", same), func(t *testing.T) {
			move := df155Clock(t)
			dir, s, want := df155Store(t)
			var raw, sketched int64
			paid, written := 0, 0
			for rel := range 2 {
				objs := df155Archives(1, 60)
				for i, k := range df132Keys(objs) {
					if i%2 != rel {
						delete(objs, k)
					} else if !same {
						objs[k] = genRandomBytes(int64(9000+i), len(objs[k]))
					}
				}
				df155Put(t, s, want, objs)
			}
			raw = df155Size(s)
			for range 40 {
				rep := df155Pass(t, s)
				paid, written, sketched = paid+rep.RentPaid, written+rep.PacksWritten, sketched+rep.SketchBytes
				move(24 * time.Hour)
			}
			if sketched == 0 || sketched > raw {
				t.Fatalf("%d bytes read for sketches of %d", sketched, raw)
			}
			if size := df155Size(s); same && (paid == 0 || size*10 > raw*9) || !same && (written != 0 || size != raw) {
				t.Fatalf("%d packs paid, %d written, %d to %d bytes", paid, written, raw, size)
			}
			if rep := df155Pass(t, s); !rep.foundNothing() {
				t.Fatalf("does not settle: %+v", rep)
			}
			mustOK(t, s.Close())
			b4Verify(t, dir, want)
		})
	}
}

// TestDF155DeadShare: a pack a fifth dead is under MaxLivePercent's bar for good; its dead bytes pay for the rewrite from the day a pass
// sees them, not from the day the pack was written.
func TestDF155DeadShare(t *testing.T) {
	move := df155Clock(t)
	dir, s, want := df155Store(t)
	objs := map[string][]byte{}
	for i := range 30 {
		objs[fmt.Sprintf("r%02d", i)] = genRandomBytes(int64(i), 40<<10)
	}
	df155Put(t, s, want, objs)
	df155Pass(t, s)
	move(300 * 24 * time.Hour)
	for i := range 6 {
		k := fmt.Sprintf("r%02d", 5*i)
		mustOK(t, s.DeleteObject("b", k))
		delete(want, k)
	}
	b4Prune(t, s)
	size := df155Size(s)
	rep := df155Pass(t, s)
	if rep.PacksWritten != 0 || rep.RentDue == nil {
		t.Fatalf("rewritten at once: %+v", rep)
	}
	// DF168: they are trimmed off, at the price of a copy.
	if d, w := rep.RentDue.Sub(maintNow()).Hours()/24, 5*(trimDays+0.8*trimContentDays); d < 0.8*w || d > 1.2*w {
		t.Fatalf("a fifth dead is due in %.1f days", d)
	}
	move(rep.RentDue.Sub(maintNow()) + time.Minute)
	if rep = df155Pass(t, s); rep.RentPaid != 1 || df155Size(s)*100 > size*85 {
		t.Fatalf("not reclaimed: %+v", rep)
	}
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}

// TestDF155ReadsKeepRaw: what requests read of a raw pack counts against coding it.
func TestDF155ReadsKeepRaw(t *testing.T) {
	move := df155Clock(t)
	dir, s, want := df155Store(t)
	df155Put(t, s, want, map[string][]byte{"n": df155Numbers(3, 256<<10)})
	df155Pass(t, s)
	st := s.packSnap()
	i := slices.IndexFunc(st.packs, func(p packInfo) bool { return !p.open })
	h := st.packs[i].heat
	h.Store(0)
	s.purgeReadCaches()
	_, got, err := s.GetObject("b", "n")
	mustOK(t, err)
	if !bytes.Equal(got, want["n"]) || h.Load() < int64(len(got)) || h.Load() > 2*int64(len(got)) {
		t.Fatalf("a read of %d bytes counted %d", len(got), h.Load())
	}
	before := h.Load()
	df155Pass(t, s)
	if _, err := s.Verify(true); err != nil || h.Load() != before {
		t.Fatalf("maintenance counted as reads: %d (%v)", h.Load()-before, err)
	}
	for _, busy := range []bool{true, false} {
		if h.Store(0); busy { // read whole twenty times a day
			h.Store(20 * 120 * st.packs[i].size)
		}
		s.maintFacts.key = 0
		move(60 * 24 * time.Hour)
		if rep := df155Pass(t, s); (rep.RentPaid == 0) != busy {
			if busy || rep.RentDue == nil {
				t.Fatalf("busy %v: %+v", busy, rep)
			}
			for days := 0; rep.RentPaid == 0; days += 4 { // the pack's reads are looked at again now and then
				if days > 40 {
					t.Fatalf("no longer read, and kept raw: %+v", rep)
				}
				move(sketchAfter + time.Second)
				rep = df155Pass(t, s)
			}
		}
	}
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}

// TestDF155OptOut: a store that keeps raw packs raw by policy pays no rent.
func TestDF155OptOut(t *testing.T) {
	move := df155Clock(t)
	_, s, want := df155Store(t)
	defer s.Close()
	df155Put(t, s, want, map[string][]byte{"n": df155Numbers(4, 128<<10)})
	opt := df155Opts()
	opt.RecompressRaw = false
	for range 3 {
		rep, err := s.maintainOnline(context.Background(), opt)
		mustOK(t, err)
		if rep.PacksWritten != 0 || rep.RentDue != nil || rep.RentPaid != 0 {
			t.Fatalf("%+v", rep)
		}
		move(100 * 24 * time.Hour)
	}
}

// TestDF155SketchFollowsRewrite: the pack a carry writes gets its sketch from the packs it replaces and the bytes staged, equal to
// the one a read of it gives; a raw result is never tried again.
func TestDF155SketchFollowsRewrite(t *testing.T) {
	df155Clock(t)
	dir, s, want := df155Store(t)
	df155Put(t, s, want, df137Schemas(31, 60))
	rep := df155Pass(t, s)
	if rep.PacksWritten == 0 || rep.SketchBytes != 0 {
		t.Fatalf("%+v", rep)
	}
	check := func() {
		t.Helper()
		st, n := s.packSnap(), 0
		for i, p := range st.packs {
			if p.open || st.isGone(uint32(i)) {
				continue
			}
			f := s.maintFacts.m[p.id]
			if f == nil || !f.known || len(f.segs) == 0 {
				t.Fatalf("pack %s has no sketch", p.id[:8])
			}
			got, err := st.sketch(packUsage{idx: int32(i), tier: p.tier, ID: p.id}, 1, f.shift)
			mustOK(t, err)
			if !slices.EqualFunc(got, f.segs, func(a, b sketchSeg) bool {
				return a.h == b.h && a.rec == b.rec && math.Abs(float64(a.cost-b.cost)) <= 1e-3*float64(b.cost)
			}) {
				t.Fatalf("pack %s: %d segments followed, %d read", p.id[:8], len(f.segs), len(got))
			}
			n++
		}
		if n == 0 {
			t.Fatal("no pack")
		}
	}
	check()
	df155Put(t, s, want, df137Schemas(31, 80)) // joined with the pack above, whose sketch it takes
	for range 3 {
		rep = df155Pass(t, s)
	}
	check()
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}

// TestDF155TriedOnce: a sample that promised too much costs one rewrite, not one a pass.
func TestDF155TriedOnce(t *testing.T) {
	move := df155Clock(t)
	dir, s, want := df155Store(t)
	df155Put(t, s, want, map[string][]byte{"r": genRandomBytes(5, 900<<10)})
	df155Pass(t, s)
	for _, f := range s.maintFacts.m {
		f.saving = 0.9
	}
	s.maintFacts.key = 0
	wrote := 0
	for range 6 {
		wrote += df155Pass(t, s).PacksWritten
		move(90 * 24 * time.Hour)
	}
	if wrote != 1 {
		t.Fatalf("%d packs written", wrote)
	}
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}

func df155Ledger(seed uint64, packs, segs int) *packLedger {
	r := rand.New(rand.NewPCG(seed, 157))
	l := &packLedger{m: map[string]*packFact{}, dirty: map[string]bool{}, saved: maintNow()}
	for i := range packs {
		id := fmt.Sprintf("%064x", r.Uint64())
		f := l.of(id)
		f.blocks, f.saving, f.tried, f.born = 1, r.Float32(), i%3 == 0, uint32(i/5)
		f.rent, f.gain, f.at = r.Float64()*1e9, r.Float64()*1e6, time.Unix(1e9+int64(i), 0)
		f.trimRent, f.trimGain, f.content = r.Float64()*1e9, r.Float64()*1e6, r.Uint64()>>30
		var g []sketchSeg
		for k := range segs {
			g = append(g, sketchSeg{r.Uint64() >> (64 - sketchBits), int32(k / 3), float32(k/3) + 0.5})
		}
		if i%4 > 0 {
			l.setSegs(id, g, 0)
		}
		l.dirty[id] = true
	}
	return l
}

func df155Same(a, b *packLedger, all bool) bool {
	n := 0
	for id, f := range b.m {
		g := a.m[id]
		if g == nil || g.saving != f.saving || g.tried != f.tried || g.known != f.known || g.born != f.born || g.blocks != f.blocks || !slices.Equal(g.segs, f.segs) || g.rent != f.rent || g.gain != f.gain || g.trimRent != f.trimRent || g.trimGain != f.trimGain || g.content != f.content || !g.at.Equal(f.at) {
			return false
		}
		n++
	}
	return !all || n == len(a.m)
}

// TestDF155LedgerFile: facts survive the file, updates are appended and garbage is bounded; a cut or damaged file yields only facts that were
// written; a complete optimizer pass leaves the file alone.
func TestDF155LedgerFile(t *testing.T) {
	move := df155Clock(t)
	root := t.TempDir()
	path := filepath.Join(root, rgPlanCacheDir, packFactsFile)
	load := func() *packLedger {
		l := &packLedger{m: map[string]*packFact{}, dirty: map[string]bool{}}
		l.load(path)
		return l
	}
	l := df155Ledger(1, 40, 60)
	l.save(root)
	if got := load(); !df155Same(l, got, true) || got.segs != l.segs {
		t.Fatal("facts differ after a reload")
	}
	fi, err := os.Stat(path)
	mustOK(t, err)
	least := fi.Size()
	for i := range 300 {
		if i%10 == 0 {
			move(25 * time.Hour)
		}
		for id, f := range l.m {
			if f.gain++; i%7 == 0 && l.m[id].tried {
				l.dirty[id] = true
			}
		}
		l.save(root)
		if fi, err = os.Stat(path); err != nil || fi.Size() > 4*least+64<<10 {
			t.Fatalf("the file grew to %d from %d (%v)", fi.Size(), least, err)
		}
	}
	move(25 * time.Hour)
	l.save(root)
	if !df155Same(l, load(), true) {
		t.Fatal("facts differ after updates")
	}
	c := &rgPlanCache{dir: filepath.Dir(path), budget: 1, start: time.Now().Add(time.Hour), used: map[string]bool{}}
	c.finish(true)
	whole, err := os.ReadFile(path)
	mustOK(t, err)
	os.Remove(path)
	l.file = 0 // written anew, so that no fact has an older state in the file
	l.dirty[slices.Sorted(func(y func(string) bool) {
		for id := range l.m {
			y(id)
		}
	})[0]] = true
	l.save(root)
	if whole, err = os.ReadFile(path); err != nil {
		t.Fatal(err)
	}
	r := rand.New(rand.NewPCG(3, 155))
	for i := range 400 {
		b := bytes.Clone(whole)
		if i%2 == 0 {
			b = b[:r.IntN(len(b))]
		} else {
			b[r.IntN(len(b))] ^= 1 << r.IntN(8)
		}
		mustOK(t, os.WriteFile(path, b, 0o600))
		got := load()
		if !df155Same(l, got, false) {
			t.Fatalf("round %d: a damaged file gave a wrong fact", i)
		}
		if i%40 == 0 { // the next save repairs it
			for id := range got.m {
				got.dirty[id] = true
			}
			got.saved = maintNow()
			if got.save(root); len(got.m) > 0 && !df155Same(got, load(), true) {
				t.Fatal("not repaired")
			}
		}
	}
}

// FuzzDF155Ledger parses frames whose checksum holds: the counts kept agree with what was read and nothing larger than the file is allocated.
func FuzzDF155Ledger(f *testing.F) {
	l := df155Ledger(2, 3, 4)
	for id, x := range l.m {
		f.Add(l.frame(id, x, true)[8:], l.frame(id, x, false)[8:])
	}
	f.Fuzz(func(t *testing.T, a, b []byte) {
		file := []byte(packFactsMagic)
		for _, p := range [][]byte{a, b, a} {
			file = binary.LittleEndian.AppendUint32(file, uint32(len(p)))
			file = binary.LittleEndian.AppendUint32(file, crc32.Checksum(p, castagnoliTable))
			file = append(file, p...)
		}
		l := &packLedger{m: map[string]*packFact{}, dirty: map[string]bool{}}
		l.read(file)
		n := 0
		for id, x := range l.m {
			n += len(x.segs)
			l.frame(id, x, true)
		}
		if n != l.segs || 5*n > len(file) {
			t.Fatalf("%d segments, %d counted, from %d bytes", n, l.segs, len(file))
		}
	})
}

// TestDF155SketchBound: a store keeps at most sketchTotal segments; the thinned ones still estimate what packs share.
func TestDF155SketchBound(t *testing.T) {
	r := rand.New(rand.NewPCG(4, 155))
	l := &packLedger{m: map[string]*packFact{}, dirty: map[string]bool{}}
	const n = sketchTotal / 8
	common := make([]sketchSeg, n)
	for i := range common {
		common[i] = sketchSeg{r.Uint64() >> (64 - sketchBits), 0, 100}
	}
	for i := range 20 {
		g := slices.Clone(common)
		for k := range n / 2 {
			g[k].h = r.Uint64() >> (64 - sketchBits)
		}
		l.setSegs(fmt.Sprint(i), g, 0)
		sum := 0
		for _, f := range l.m {
			sum += len(f.segs)
		}
		if l.segs != sum || sum > sketchTotal {
			t.Fatalf("%d segments kept, %d counted", sum, l.segs)
		}
	}
	a, b := &realizeCand{f: l.m["3"], joint: true}, &realizeCand{f: l.m["19"], joint: true}
	a.u.CompressedRecs, b.u.CompressedRecs = 1, 1
	for _, c := range []*realizeCand{a, b} {
		c.price(nil, nil)
		c.cost = map[uint64]float64{}
		for _, g := range c.segs {
			c.cost[g.h] += float64(g.cost)
		}
	}
	shareRepeats([]*realizeCand{a, b}, []bool{true, true})
	if got, want := a.share+b.share, float64(n/2*100); l.shift == 0 || got < 0.9*want || got > 1.1*want {
		t.Fatalf("shift %d: %.0f shared, %.0f in truth", l.shift, got, want)
	}
}

// TestDF155SimilarPacks: the pair that repeats is found among many smaller packs that do not, a pack joins for what it adds, and packs of one
// rewrite do not bring each other in.
func TestDF155SimilarPacks(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 155))
	mk := func(size int64, hs ...uint64) *realizeCand {
		c := &realizeCand{u: packUsage{Size: size, LiveLogicalBytes: size}, joint: true, f: &packFact{}}
		for _, h := range hs {
			c.segs = append(c.segs, sketchSeg{h: h, cost: 1000})
		}
		for range int(size)/1000 - len(hs) {
			c.segs = append(c.segs, sketchSeg{h: r.Uint64(), cost: 1000})
		}
		return c
	}
	hs := make([]uint64, 40)
	for i := range hs {
		hs[i] = uint64(i + 1)
	}
	var cs []*realizeCand
	for range 200 {
		cs = append(cs, mk(20_000))
	}
	a, b, c := mk(100_000, hs...), mk(100_000, hs...), mk(100_000, hs[:20]...)
	cs = append(cs, a, b, c)
	if g := similarPacks(cs, 1<<20); len(g) != 3 || !slices.Contains(g[:2], a) || !slices.Contains(g[:2], b) || g[2] != c {
		t.Fatalf("%d packs", len(g))
	}
	if g := similarPacks(cs, 150_000); len(g) != 0 {
		t.Fatalf("%d packs in half the room", len(g))
	}
	c.fixed = true
	if g := similarPacks(cs, 1<<20); len(g) != 3 || g[0] != c {
		t.Fatal("a pack that is rewritten anyway does not lead")
	}
	c.fixed = false
	a.f.born, b.f.born = 7, 7 // one rewrite left them apart: only c brings them together, and what they share counts for one of them
	if g := similarPacks(cs, 1<<20); len(g) != 3 || g[0] != c && g[1] != c {
		t.Fatalf("siblings lead: %d packs", len(g))
	}
	c.f.born = 7
	if g := similarPacks(cs, 1<<20); len(g) != 0 {
		t.Fatalf("%d siblings", len(g))
	}
	for _, x := range []*realizeCand{a, b, c} {
		x.cost = map[uint64]float64{}
		for _, g := range x.segs {
			x.cost[g.h] += float64(g.cost)
		}
	}
	c.f.born = 8
	apartSiblings([]*realizeCand{a, b, c})
	for _, h := range hs {
		if _, x := a.cost[h]; x == (func() bool { _, y := b.cost[h]; return y })() {
			t.Fatal("a shared window of two siblings is not one's")
		}
	}
	if len(c.cost) != 100 {
		t.Fatal("another rewrite's pack lost windows")
	}
}

// BenchmarkDF155SimilarPacks is the choice of a group at the bound of sketchTotal: 3000 packs, a tenth of whose segments a neighbour holds.
func BenchmarkDF155SimilarPacks(b *testing.B) {
	r := rand.New(rand.NewPCG(6, 155))
	var cs []*realizeCand
	for i := range 3000 {
		c := &realizeCand{u: packUsage{Size: 20 << 20, LiveLogicalBytes: 30 << 20}, f: &packFact{}, joint: true}
		for k := range sketchTotal / 3000 {
			h := r.Uint64()
			if k%10 == 0 {
				h = uint64(i/2*1000 + k)
			}
			c.segs = append(c.segs, sketchSeg{h: h, cost: 60000})
		}
		cs = append(cs, c)
	}
	b.ReportAllocs()
	for b.Loop() {
		if g := similarPacks(cs, 64<<20); len(g) != 2 {
			b.Fatal(len(g))
		}
	}
}
