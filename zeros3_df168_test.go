package main

// DF168: a pack whose dead records are all there is to remove is trimmed, its live records copied as they are (maintTrimOn, trimGain).

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type df168Lab struct {
	dir  string
	s    *Store
	want map[string][]byte
	move func(time.Duration)
}

// newDF168Lab holds one settled pack with a reference.
func newDF168Lab(t *testing.T) *df168Lab {
	t.Helper()
	useProductionLayout(t)
	move := df155Clock(t)
	dir, s, want := df155Store(t)
	df155Put(t, s, want, df137Schemas(168, 120))
	for df155Pass(t, s).PacksWritten > 0 {
	}
	l := &df168Lab{dir, s, want, move}
	if ps := l.packs(); len(ps) != 1 || ps[0].dicts == 0 {
		t.Fatalf("%d packs, want one with a reference", len(ps))
	}
	return l
}

func (l *df168Lab) packs() (ps []packInfo) {
	st := l.s.packSnap()
	for i, p := range st.packs {
		if !p.open && !st.isGone(uint32(i)) {
			ps = append(ps, p)
		}
	}
	return
}

// drop deletes the keys whose place in order pick accepts.
func (l *df168Lab) drop(t *testing.T, pick func(i int) bool) {
	t.Helper()
	for i, k := range df132Keys(l.want) {
		if pick(i) {
			mustOK(t, l.s.DeleteObject("b", k))
			delete(l.want, k)
		}
	}
	b4Prune(t, l.s)
}

// stored returns the stored bytes of every record of a pack.
func df168Stored(t *testing.T, p packInfo) map[[32]byte][]byte {
	t.Helper()
	_, es, err := loadPackFile(p.path)
	mustOK(t, err)
	b, m := df141Read(t, p.path), map[[32]byte][]byte{}
	for _, e := range es {
		m[e.sha] = b[e.off : e.off+uint64(e.stored)]
	}
	return m
}

// due moves to the time the pass names and runs one.
func (l *df168Lab) due(t *testing.T, rep MaintReport) MaintReport {
	t.Helper()
	if rep.RentDue == nil {
		t.Fatalf("nothing is due: %+v", rep)
	}
	l.move(rep.RentDue.Sub(maintNow()) + time.Minute)
	return df155Pass(t, l.s)
}

// TestDF168Trim: dead records leave a pack at the price of a copy and not before; what lives moves unchanged, in the same layout; what was known of the
// pack stays known, across a restart too; the part of the reference that serves nobody is paid by itself and goes with a rewrite.
func TestDF168Trim(t *testing.T) {
	l := newDF168Lab(t)
	p := l.packs()[0]
	before, features := df168Stored(t, p), slices.Clone(l.s.formatSnapshot().Features)
	fact := *l.s.maintFacts.m[p.id]
	l.drop(t, func(i int) bool { return i%5 < 2 })
	rep := df155Pass(t, l.s)
	if rep.PacksWritten != 0 || rep.RentDue == nil {
		t.Fatalf("two fifths dead was rewritten at once: %+v", rep)
	}
	l.move(rep.RentDue.Sub(maintNow()) / 2)
	if rep = df155Pass(t, l.s); rep.PacksWritten != 0 {
		t.Fatalf("trimmed at half the price: %+v", rep)
	}
	l.move(24 * time.Hour / 50)
	l.s.maintFacts.saved = time.Time{} // the daily save of rents
	df155Pass(t, l.s)
	mustOK(t, l.s.Close())
	l.s = b4OpenMaint(t, l.dir)
	if rep = l.due(t, df155Pass(t, l.s)); rep.Trimmed != 1 || rep.PacksWritten != 1 || rep.PacksRetired != 1 {
		t.Fatalf("not trimmed: %+v", rep)
	}
	q := l.packs()
	if len(q) != 1 || q[0].size >= p.size || !slices.Equal(features, l.s.formatSnapshot().Features) {
		t.Fatalf("packs %d, features %v", len(q), l.s.formatSnapshot().Features)
	}
	after := df168Stored(t, q[0])
	for sum, b := range after {
		if !bytes.Equal(b, before[sum]) {
			t.Fatalf("record %x was coded again", sum[:6])
		}
	}
	if q[0].dicts != p.dicts || len(after) >= len(before) {
		t.Fatalf("%d of %d records, reference %d of %d", len(after), len(before), q[0].dicts, p.dicts)
	}
	f := l.s.maintFacts.m[q[0].id]
	if f == nil || f.content != uint64(p.logical-p.dictBytes) || f.born != fact.born || f.known != fact.known || f.tried != fact.tried {
		t.Fatalf("facts are lost: %+v, had %+v", f, fact)
	}
	b4Check(t, l.s, l.want)

	// The reference still holds what the dead records used. That pays for coding the pack again, once; here the old reference proves the better one.
	wrote := 0
	for i := range 60 {
		l.move(5 * 24 * time.Hour)
		if i == 30 { // another pack, so that all are weighed again
			df155Put(t, l.s, l.want, map[string][]byte{"z": genRandomBytes(1, 300<<10)})
		}
		if rep = df155Pass(t, l.s); rep.Trimmed > 0 {
			t.Fatalf("trimmed again: %+v", rep)
		}
		wrote += rep.PacksWritten
	}
	if r := l.packs(); wrote != 1 || len(r) != 2 || r[0].id != q[0].id && r[1].id != q[0].id {
		t.Fatalf("%d packs written, %d left of %d bytes, was %d", wrote, len(r), r[0].size, q[0].size)
	}
	if !rep.foundNothing() {
		t.Fatalf("does not settle: %+v", rep)
	}
	mustOK(t, l.s.Close())
	b4Verify(t, l.dir, l.want)
}

// TestDF168AtOnce: under MaxLivePercent a pack goes at once: opaque records are copied, records whose reference mostly served the dead are coded again.
func TestDF168AtOnce(t *testing.T) {
	l := newDF168Lab(t)
	objs := map[string][]byte{}
	for i := range 40 {
		objs[fmt.Sprintf("z%02d", i)] = genRandomBytes(int64(i), 40<<10)
	}
	df155Put(t, l.s, l.want, objs)
	for range 8 { // the pack is sampled
		l.move(24 * time.Hour)
		df155Pass(t, l.s)
	}
	n := len(l.packs())
	l.drop(t, func(i int) bool { return l.want[df132Keys(l.want)[0]] != nil && i >= 120 && i%8 != 0 })
	rep := df155Pass(t, l.s)
	if rep.Trimmed != 1 || rep.PacksWritten != 1 || len(l.packs()) != n {
		t.Fatalf("opaque: %+v", rep)
	}
	p := l.packs()[slices.IndexFunc(l.packs(), func(p packInfo) bool { return p.dicts > 0 })]
	l.drop(t, func(i int) bool { return i < 120 && i%8 != 0 })
	if rep = df155Pass(t, l.s); rep.Trimmed != 0 || rep.PacksWritten == 0 || slices.ContainsFunc(l.packs(), func(q packInfo) bool { return q.id == p.id }) {
		t.Fatalf("reference: %+v", rep)
	}
	mustOK(t, l.s.Close())
	b4Verify(t, l.dir, l.want)
}

// TestDF168DeadDoNotJoin: packs that repeat a little of one another are not written together because some of their records died; each is trimmed.
func TestDF168DeadDoNotJoin(t *testing.T) {
	move := df155Clock(t)
	dir, s, want := df155Store(t)
	l := &df168Lab{dir, s, want, move}
	a, b := map[string][]byte{}, map[string][]byte{}
	for i := range 30 {
		a[fmt.Sprintf("a%02d", i)] = genRandomBytes(int64(i), 40<<10)
		x := genRandomBytes(int64(100+i), 40<<10)
		if i%10 == 0 { // the content of a record of the other pack, not the record
			x = slices.Concat(x[:9<<10], a[fmt.Sprintf("a%02d", i)][:30<<10], x[:1<<10])
		}
		b[fmt.Sprintf("b%02d", i)] = x
	}
	df155Put(t, s, want, a)
	df155Pass(t, s)
	df155Put(t, s, want, b)
	for range 6 { // both are sampled and sketched
		if rep := df155Pass(t, s); rep.PacksWritten > 0 {
			t.Fatalf("written together for a tenth: %+v", rep)
		}
		move(24 * time.Hour)
	}
	if n := len(l.packs()); n != 2 {
		t.Fatalf("%d packs", n)
	}
	l.drop(t, func(i int) bool { return i%10 > 6 }) // three tenths of each
	trimmed := 0
	for range 10 {
		rep := df155Pass(t, s)
		if trimmed += rep.Trimmed; rep.RepeatMerged > 0 || rep.PacksWritten != rep.Trimmed {
			t.Fatalf("coded again: %+v", rep)
		}
		move(12 * time.Hour)
	}
	if trimmed != 2 || len(l.packs()) != 2 {
		t.Fatalf("%d trimmed, %d packs", trimmed, len(l.packs()))
	}
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}

// TestDF168Carry: a trimmed pack, one coded again, a record both hold and records that change their tier in one carry.
func TestDF168Carry(t *testing.T) {
	l := newDF168Lab(t)
	objs := map[string][]byte{}
	for i := range 20 {
		objs[fmt.Sprintf("z%02d", i)] = genRandomBytes(int64(i), 40<<10)
	}
	df155Put(t, l.s, l.want, objs)
	l.drop(t, func(i int) bool { return i%5 == 0 })
	rr, err := l.s.reachabilityScan(false, nil)
	mustOK(t, err)
	live := rr.liveSet()
	st := l.s.packSnap()
	var doomed []packUsage
	cold := map[[32]byte]bool{}
	var warmed [32]byte
	stored := map[[32]byte][]byte{}
	for _, u := range packUsagesForState(st, live) {
		p := st.packs[u.idx]
		if p.open {
			continue
		}
		if u.trim = p.dicts > 0; u.trim {
			stored = df168Stored(t, p)
			_, es, err := loadPackFile(p.path)
			mustOK(t, err)
			for _, e := range es {
				if live.has(e.sha) && !isPackDict(e.codec) {
					warmed = e.sha
				}
			}
			cold[warmed] = true
		}
		doomed = append(doomed, u)
	}
	if len(doomed) != 2 {
		t.Fatalf("%d packs", len(doomed))
	}
	dest := func(sum [32]byte) tier {
		if cold[sum] {
			return tierWarm
		}
		return tierHot
	}
	var res RepackResult
	mustOK(t, l.s.replacePacksToLive(doomed, live, dest, defaultPackTargetBytes, packEncoding{Compress: true}, &res))
	trims, seen := 0, map[[32]byte]int{}
	for _, p := range l.packs() {
		_, es, err := loadPackFile(p.path)
		mustOK(t, err)
		same := p.tier == tierHot
		for _, e := range es {
			if seen[e.sha]++; !isPackDict(e.codec) && (p.tier == tierWarm) != (e.sha == warmed) {
				t.Fatalf("record %x is in tier %v", e.sha[:6], p.tier)
			}
			same = same && bytes.Equal(df168Stored(t, p)[e.sha], stored[e.sha])
		}
		if trims += b2i(same); same && p.dicts == 0 {
			t.Fatal("the reference was left behind")
		}
	}
	for sum, n := range seen {
		if n != 1 {
			t.Fatalf("record %x is held %d times", sum[:6], n)
		}
	}
	if trims != 1 {
		t.Fatalf("%d packs were copied", trims)
	}
	b4Check(t, l.s, l.want)
	mustOK(t, l.s.Close())
	b4Verify(t, l.dir, l.want)
}

// TestDF168Damage: a pack with a live record that does not decode is neither trimmed nor removed.
func TestDF168Damage(t *testing.T) {
	l := newDF168Lab(t)
	p := l.packs()[0]
	l.drop(t, func(i int) bool { return i%4 == 1 })
	rr, err := l.s.reachabilityScan(false, nil)
	mustOK(t, err)
	live := rr.liveSet()
	_, es, err := loadPackFile(p.path)
	mustOK(t, err)
	e := es[slices.IndexFunc(es, func(e packEntry) bool { return e.codec == packCodecRel2 && live.has(e.sha) })]
	good := df141Read(t, p.path)
	at := int(e.off) + int(e.stored)/2
	df141Overwrite(t, p.path, int64(at), []byte{^good[at]})
	l.s.purgeReadCaches()
	for range 20 {
		rep, err := l.s.maintainOnline(context.Background(), df155Opts())
		if err != nil || rep.PacksWritten != 0 || rep.PacksRetired != 0 {
			t.Fatalf("%v: %+v", err, rep)
		}
		l.move(24 * time.Hour)
	}
	if len(l.s.quar.list()) == 0 {
		t.Fatal("no trim was tried")
	}
	df141Overwrite(t, p.path, int64(at), good[at:at+1])
	l.s.purgeReadCaches()
	trimmed := 0
	for range 20 {
		trimmed += df155Pass(t, l.s).Trimmed
		l.move(24 * time.Hour)
	}
	if trimmed == 0 {
		t.Fatal("not trimmed after the repair")
	}
	mustOK(t, l.s.Close())
	b4Verify(t, l.dir, l.want)
}

// TestDF168Cuts: a copy of the store taken at any cut of a trim opens, holds everything and finishes the work.
func TestDF168Cuts(t *testing.T) {
	l := newDF168Lab(t)
	l.drop(t, func(i int) bool { return i%4 == 1 })
	rep := df155Pass(t, l.s)
	base, points := t.TempDir(), []string{hookPackValidated, hookPackBeforePublish, hookPackAfterRename, hookMaintCarried, hookMaintDrained, hookMaintRetired}
	taken := map[string]bool{}
	testHook = func(p string) {
		if slices.Contains(points, p) && !taken[p] {
			taken[p] = true
			if out, err := exec.Command("cp", "-a", l.dir, filepath.Join(base, p)).CombinedOutput(); err != nil {
				t.Errorf("%v: %s", err, out)
			}
		}
	}
	defer func() { testHook = nil }()
	rep = l.due(t, rep)
	testHook = nil
	if rep.Trimmed != 1 {
		t.Fatalf("%+v", rep)
	}
	mustOK(t, l.s.Close())
	for _, p := range points {
		if !taken[p] {
			t.Fatalf("%s was not passed", p)
		}
		dir := filepath.Join(base, p)
		b4Verify(t, dir, l.want)
		c := &df168Lab{dir: dir, s: b4OpenMaint(t, dir)}
		for range 60 {
			df155Pass(t, c.s)
			l.move(5 * 24 * time.Hour)
		}
		if n := len(c.packs()); n != 1 {
			t.Fatalf("%s: %d packs", p, n)
		}
		mustOK(t, c.s.Close())
		b4Verify(t, dir, l.want)
	}
}

// TestDF168OldLedger: the ledger an engine before DF168 wrote is read, without the new facts, and written anew.
func TestDF168OldLedger(t *testing.T) {
	df155Clock(t)
	l := df155Ledger(1, 12, 9)
	for _, f := range l.m {
		f.trimRent, f.trimGain, f.content = 0, 0, 0
	}
	root := t.TempDir()
	old := []byte(packFactsOld)
	for id, f := range l.m {
		// A frame without three fields that are zero, each one byte: two after the gain, one before the segments.
		x := *f
		x.segs = nil
		b := l.frame(id, &x, true)[8:]
		b = b[:len(b)-1]
		w := rgPW{}
		w.bool(true)
		w.str(id)
		w.u(math.Float64bits(f.rent))
		w.u(math.Float64bits(f.gain))
		if !bytes.HasPrefix(b, w.b) {
			t.Fatal("frame layout")
		}
		b = slices.Concat(w.b, b[len(w.b)+2:])
		old = append(old, df168Frame(b)...)
	}
	path := filepath.Join(root, rgPlanCacheDir, packFactsFile)
	mustOK(t, os.MkdirAll(filepath.Dir(path), 0o755))
	mustOK(t, os.WriteFile(path, old, 0o600))
	for round := range 2 {
		got := &packLedger{m: map[string]*packFact{}, dirty: map[string]bool{}}
		got.load(path)
		if len(got.m) != len(l.m) {
			t.Fatalf("round %d: %d of %d packs", round, len(got.m), len(l.m))
		}
		for id, f := range l.m {
			g := got.m[id]
			if g.rent != f.rent || g.gain != f.gain || g.born != f.born || g.tried != f.tried || g.saving != f.saving || g.at.Unix() != f.at.Unix() || g.trimRent != 0 || g.content != 0 {
				t.Fatalf("round %d: %+v, want %+v", round, g, f)
			}
			got.dirty[id] = true
		}
		got.save(root)
		if b := df141Read(t, path); string(b[:4]) != packFactsMagic {
			t.Fatal("the old file was kept")
		}
	}
}

func df168Frame(b []byte) []byte {
	h := binary.LittleEndian.AppendUint32(nil, uint32(len(b)))
	return append(binary.LittleEndian.AppendUint32(h, crc32.Checksum(b, castagnoliTable)), b...)
}

// TestDF168OfflineRepack: an offline repack codes every record as it is asked to, also where online maintenance would keep a copy.
func TestDF168OfflineRepack(t *testing.T) {
	for _, compress := range []bool{false, true} {
		l := newDF168Lab(t)
		l.drop(t, func(i int) bool { return i%5 < 2 })
		mustOK(t, l.s.Close())
		res, err := repackStore(l.dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: compress})
		mustOK(t, err)
		if res.PacksWritten == 0 || compress != (res.CompressedRecords > 0) || !compress && res.RawRecords == 0 {
			t.Fatalf("compress %v: %+v", compress, res)
		}
		ps, err := filepath.Glob(filepath.Join(l.dir, "packs", "*.pack"))
		mustOK(t, err)
		for _, p := range ps {
			if len(filepath.Base(p)) != 64+len(packFileSuffix) {
				t.Fatalf("pack %q", p)
			}
		}
		b4Verify(t, l.dir, l.want)
	}
}
