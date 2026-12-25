package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// planEveryFamily lets slices of the scheduler plan deltas for families their pack already holds, for tests of what follows such a plan.
func planEveryFamily(t testing.TB) {
	defer func(v bool) { t.Cleanup(func() { packHeldOn = v }) }(packHeldOn)
	packHeldOn = false
}

// df195Rewritten returns n versions of one text, of which each replaces a third by text of its own: a pack finds little to share.
func df195Rewritten(seed uint64, n, size int) (vs [][]byte) {
	base := b5Text(seed, size)
	for i := range n {
		v := slices.Clone(base)
		for j := i % 3; j*4096+4096 <= len(v); j += 3 {
			copy(v[j*4096:], b5Text(seed*1000+uint64(i*1000+j), 4096))
		}
		vs = append(vs, v)
	}
	return
}

// records returns how many of the keys with a prefix have a record that is not a pin.
func (l *df171Lab) records(prefix string) (n int) {
	l.t.Helper()
	for k := range l.want {
		if strings.HasPrefix(k, prefix) {
			if r := df195Record(l.t, l.s, k); r != nil && r.Form != authFormPin {
				n++
			}
		}
	}
	return
}

func df195Record(t *testing.T, s *Store, key string) *authRecord {
	t.Helper()
	_, m := repManifestOf(t, s, "b", key)
	sha, err := decodeHexSHA256(m.ObjectSHA256)
	mustOK(t, err)
	r, err := s.authLoad(sha)
	mustOK(t, err)
	return r
}

// TestDF195PackHeld: slices of the scheduler leave a family of near copies to its pack and still plan deltas where contents repeat
// little, where a family outgrows a pack, and where a content has a record already. Every byte is compared.
func TestDF195PackHeld(t *testing.T) {
	g1CDCSpecific(t, "layout")
	near, far := jhHistory(195, 7, 120<<10), df195Rewritten(195, 6, 240<<10)
	fill := func(l *df171Lab, n int) {
		for i, v := range near[:n] {
			l.put(fmt.Sprintf("near/%d", i), v)
		}
		l.s.sealSegments()
	}

	l := newDF171(t, defaultServeOptimizePolicy())
	fill(l, 6)
	for i, v := range far {
		l.put(fmt.Sprintf("far/%d", i), v)
	}
	l.settle()
	if n := l.records("near/"); n != 0 {
		t.Fatalf("%d near copies became records", n)
	}
	if n := l.records("far/"); n == 0 {
		t.Fatal("no delta for contents that repeat little")
	}
	forms := l.forms()
	l.put("near/6", near[6])
	l.settle()
	if last := l.q.st.Last; last.PackHeld != 7 || last.Changes != 0 {
		t.Fatalf("after one more version: %+v", last)
	}
	for k, f := range forms {
		if l.forms()[k] != f {
			t.Fatalf("%s changed its form", k)
		}
	}
	l.reopen(true)
	l.check()

	// An explicit pass plans the same family; what it stored stays when slices go on, and only the fresh version is left to the pack.
	pol := defaultServeOptimizePolicy()
	rep, err := l.s.AuthorityOptimize(t.Context(), pol)
	mustOK(t, err)
	made := l.records("near/")
	if rep.PackHeld != 0 || rep.Failed != 0 || made == 0 {
		t.Fatalf("explicit pass: %d held, %d failed, %d records", rep.PackHeld, rep.Failed, made)
	}
	l.put("near/7", append(slices.Clone(near[6]), "a line more\n"...))
	l.settle()
	if n, held := l.records("near/"), l.q.st.Last.PackHeld; n < made || held == 0 || held > 8-made { // what has a record is planned as before
		t.Fatalf("%d records, %d before; %+v", n, made, l.q.st.Last)
	}
	l.check()

	// Versions of a large content add little for their size, but each enough for a delta.
	b := newDF171(t, defaultServeOptimizePolicy())
	text := b5Text(1951, 3<<20)
	for i := range 4 {
		text = slices.Clone(text)
		copy(text[(i+1)*512<<10:], b5Text(uint64(1960+i), 96<<10)) // 3%
		b.put(fmt.Sprintf("large/%d", i), text)
	}
	b.settle()
	if n := b.records("large/"); n == 0 {
		t.Fatal("no delta between versions of a large content")
	}
	b.check()

	// A family above what one pack holds is planned, and so is any family without references in packs.
	for name, set := range map[string]func(){
		"room":    func() { packHeldRoom = 200 << 10 },
		"no refs": func() { packRefOn = false },
	} {
		room, refs := packHeldRoom, packRefOn
		set()
		m := newDF171(t, defaultServeOptimizePolicy())
		fill(m, 6)
		m.settle()
		n := m.records("near/")
		packHeldRoom, packRefOn = room, refs
		if n == 0 {
			t.Fatalf("%s: no delta", name)
		}
		m.check()
	}
}

// TestDF195Waits: a record that nothing needs any more stands on a content the plan moves deeper (TestDF152ArchivePlan met it for one
// set of deletions in forty). The change waits, names the record, and is published once maintenance has collected it.
func TestDF195Waits(t *testing.T) {
	g1CDCSpecific(t, "layout")
	l := newAuthLab(t)
	for k, b := range df152Pool(80, 120) {
		l.put(k, b)
	}
	pol := defaultServeOptimizePolicy()
	pol.Profile = "archive"
	l.optimize(pol)
	l.s.sealSegments()
	mustOK(t, l.s.Close())
	_, err := gcCollect(l.dir, true)
	mustOK(t, err)
	_, err = compactStore(l.dir, authCompactOpts())
	mustOK(t, err)
	df132Repack(t, l.dir, "")
	l.open()
	l.optimize(pol)
	r := rand.New(rand.NewPCG(46, 152)) // one of three such sets among 120; here the change still pays after collection
	keys := make([]string, 0, len(l.want))
	for k := range l.want {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		if r.IntN(2) == 0 {
			mustOK(t, l.s.DeleteObject("b", k))
			delete(l.want, k)
		}
	}
	l.s.maintPruneHistory(0)
	rep := l.optimize(pol)
	if rep.Failed != 0 || rep.Waiting == 0 || len(rep.Blocked) == 0 {
		t.Fatalf("failed %d, waiting %d, blocked %+v", rep.Failed, rep.Waiting, rep.Blocked)
	}
	b := rep.Blocked[len(rep.Blocked)-1]
	if len(b.Keys) != rep.Waiting || len(b.shas) == 0 || len(b.scopes) == 0 {
		t.Fatalf("%+v", b)
	}
	before := df195Record(t, l.s, b.Keys[0])
	l.exact("while a change waits")
	l.reclaim()
	for _, sha := range b.shas {
		if r, err := l.s.authLoad(sha); err != nil || r != nil {
			t.Fatalf("the record is still there: %v, %v", r, err)
		}
	}
	rep = l.optimize(pol)
	if after := df195Record(t, l.s, b.Keys[0]); rep.Failed != 0 || rep.Waiting != 0 || after == nil || before != nil && after.Gen <= before.Gen {
		t.Fatalf("after collection: failed %d, waiting %d, record %+v", rep.Failed, rep.Waiting, after)
	}
	l.exact("after the change")
	if vr, err := l.s.Verify(true); err != nil || !vr.OK() {
		t.Fatalf("verify: %v %+v", err, vr.Issues)
	}
}

// TestDF195OpaqueLoosePacked: loose files that do not compress enter a pack once they have rested as long as an opaque pack does before
// it is looked at, and not in smaller lots than a family's pack.
func TestDF195OpaqueLoosePacked(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts loose chunk files
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{}
	df85Put(t, s, want, "seed", df72Text(1, 2<<10))
	s.sealSegments()
	defer func(a bool, b int64) { smallObjectSegments, directPackMinBytes = a, b }(smallObjectSegments, directPackMinBytes)
	smallObjectSegments, directPackMinBytes = false, 0
	put := func(from, to int) {
		for i := from; i < to; i++ {
			df85Put(t, s, want, fmt.Sprintf("k%03d", i), genRandomBytes(int64(1950+i), 32<<10)) // fills its blocks: no slack to win
		}
	}
	pass := func(age time.Duration) MaintReport {
		t.Helper()
		at := time.Now().Add(-age)
		for sum := range df101LooseFiles(t, dir) {
			mustOK(t, os.Chtimes(s.chunkPath(sum), at, at))
		}
		return df85Pass(t, s, df72TestOpts())
	}
	put(0, 12)
	pass(1000 * time.Hour) // samples them
	if rep := pass(1000 * time.Hour); rep.LoosePacked != 0 {
		t.Fatalf("%d files of 384 KiB in all packed", rep.LoosePacked)
	}
	put(12, 48)
	pass(sketchAfter - time.Hour)
	if rep := pass(sketchAfter - time.Hour); rep.LoosePacked != 0 || rep.LooseDue == nil || time.Until(*rep.LooseDue) > time.Hour {
		t.Fatalf("an hour early: %d packed, due %v", rep.LoosePacked, rep.LooseDue)
	}
	n := df101LiveLoose(t, s, dir)
	maintPackOpaqueOn = false
	rep := pass(sketchAfter + time.Hour)
	maintPackOpaqueOn = true
	if rep.LoosePacked != 0 {
		t.Fatalf("the control packed %d", rep.LoosePacked)
	}
	if rep = pass(sketchAfter + time.Hour); n < 48 || rep.LoosePacked < n-1 { // (one may be a tail with slack, which waits for its rent)
		t.Fatalf("%d of %d files packed", rep.LoosePacked, n)
	}
	if n = df101LiveLoose(t, s, dir); n > 1 {
		t.Fatalf("%d live files still loose", n)
	}
	b4Check(t, s, want)
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}
