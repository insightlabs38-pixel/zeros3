package main

import (
	"bytes"
	"container/list"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// df194Collection is n objects of a family whose shared blocks fill several pages; the blocks resemble one another in part.
func df194Collection(seed uint64, n int) map[string][]byte {
	r := rand.New(rand.NewPCG(seed, 194))
	common := make([][]byte, 60)
	for i := range common {
		common[i] = b5Text(seed*31+uint64(i), 300+r.IntN(500))
	}
	blocks := make([][]byte, 90)
	for i := range blocks {
		for len(blocks[i]) < 4500 {
			blocks[i] = append(append(blocks[i], common[r.IntN(len(common))]...), b5Text(r.Uint64(), 300+r.IntN(500))...)
		}
	}
	objs := map[string][]byte{}
	for i := range n {
		var b []byte
		for range 2 + r.IntN(5) {
			b = append(append(b, b5Text(r.Uint64(), 80+r.IntN(600))...), blocks[r.IntN(len(blocks))]...)
		}
		objs[fmt.Sprintf("schemas/%03d.yaml", i)] = b
	}
	return objs
}

// df194Pages are an anchor and pages that use it in different ways.
func df194Pages() (anchor []byte, pages map[string][]byte) {
	r := rand.New(rand.NewPCG(194, 1))
	anchor = b5Text(194, refPage2Size)
	mix := func(n int) (b []byte) {
		for len(b) < n {
			if at := r.IntN(len(anchor) - 900); r.IntN(3) > 0 {
				b = append(b, anchor[at:at+1+r.IntN(900)]...)
			} else {
				b = append(b, b5Text(r.Uint64(), 1+r.IntN(200))...)
			}
		}
		return b[:n]
	}
	noise := mix(refPage2Size)
	x := b5Text(88, 3000)
	alike := bytes.Repeat(slices.Concat(x, b5Text(89, refUnitSize-2*len(x)), x), 5) // each unit repeats its beginning, where the last one did
	copy(noise[2*refUnitSize:], genRandomBytes(5, refUnitSize))                     // a unit that stays raw
	return anchor, map[string][]byte{
		"mixed": mix(refPage2Size), "short": mix(3*refUnitSize + 77), "one byte": {7}, "tiny": mix(40), "a unit": mix(refUnitSize),
		"the anchor": slices.Clone(anchor), "its end, then its beginning": slices.Concat(anchor[len(anchor)-3000:], anchor[:5000], anchor[len(anchor)-7:]),
		"one value": bytes.Repeat([]byte{'x'}, 50000), "short periods": append(bytes.Repeat([]byte("ab"), 9000), bytes.Repeat([]byte("abcdefghijk"), 3000)...),
		"other text": b5Text(77, refPage2Size), "random": genRandomBytes(1, refPage2Size), "raw unit": noise, "units alike": alike,
	}
}

// TestDF194Units: pages come back whole and unit by unit, the same bytes for the same input, and never longer than they are.
func TestDF194Units(t *testing.T) {
	whole, pages := df194Pages()
	for _, n := range []int{1, 5, refPageUnits} { // units of the anchor
		df194Units(t, whole[:n*refUnitSize], pages)
	}
}

func df194Units(t *testing.T, anchor []byte, pages map[string][]byte) {
	get := func() ([]byte, error) { return anchor, nil }
	for name, p := range pages {
		z := refUnitsBlock(anchor, p)
		if len(z) > len(p) || !bytes.Equal(z, refUnitsBlock(anchor, p)) {
			t.Fatalf("%s: %d bytes for %d, or not twice the same", name, len(z), len(p))
		}
		b, err := decodeRefRecord(packCodecRefUnits, z, uint32(len(p)), refPageSum(p), get)
		if err != nil || !bytes.Equal(b, p) {
			t.Fatalf("%s: %v", name, err)
		}
		if len(z) == len(p) {
			if name != "random" && len(p) > 100 {
				t.Errorf("%s stays raw", name)
			}
			continue
		}
		for u := 0; u*refUnitSize < len(p); u++ {
			want := p[u*refUnitSize : min((u+1)*refUnitSize, len(p))]
			got := genRandomBytes(3, len(want)+32) // a used buffer with a guard
			guard := slices.Clone(got[len(want):])
			if err := decodeRefUnits(z, len(p), anchor, 1<<u, func(k int) []byte {
				if k != u {
					t.Fatalf("%s: unit %d decoded for %d", name, k, u)
				}
				return got[:len(want):len(want)]
			}); err != nil || !bytes.Equal(got[:len(want)], want) || !bytes.Equal(got[len(want):], guard) {
				t.Fatalf("%s unit %d: %v", name, u, err)
			}
		}
	}
	if m, z := pages["mixed"], refUnitsBlock(anchor, pages["mixed"]); len(anchor) == refPage2Size && len(z)*10 > len(refBlock(m))*9 {
		t.Errorf("against the anchor %d bytes, alone %d", len(z), len(refBlock(m)))
	}
}

// TestDF194UnitDamage: a damaged, cut or longer page, another anchor and a missing one are refused; nothing wrong comes out.
func TestDF194UnitDamage(t *testing.T) {
	anchor, pages := df194Pages()
	r := rand.New(rand.NewPCG(194, 2))
	other := b5Text(195, refPage2Size)
	for _, name := range []string{"mixed", "raw unit", "short", "short periods"} {
		p := pages[name]
		z := refUnitsBlock(anchor, p)
		try := func(what string, z, a []byte) {
			out := make([]byte, len(p))
			err := decodeRefUnits(z, len(p), a, ^uint64(0), func(u int) []byte { return out[u*refUnitSize : min((u+1)*refUnitSize, len(p))] })
			if err == nil && !bytes.Equal(out, p) {
				t.Fatalf("%s, %s: wrong bytes accepted", name, what)
			}
			if err == nil && what != "bit" { // a flipped bit may be one of padding
				t.Fatalf("%s, %s: accepted", name, what)
			}
		}
		for range 3000 {
			d := slices.Clone(z)
			d[r.IntN(len(d))] ^= 1 << r.IntN(8)
			try("bit", d, anchor)
		}
		for range 200 {
			try("cut", z[:r.IntN(len(z))], anchor)
		}
		try("longer", append(slices.Clone(z), 0), anchor)
		try("cut anchor", z, anchor[:refPage2Size-1])
		try("no anchor", z, nil)
		if name != "short periods" { // which needs none
			try("other anchor", z, other)
		}
	}
	if _, err := decodeRefRecord(packCodecRefUnits, refUnitsBlock(anchor, pages["mixed"]), refPage2Size, refPageSum(pages["mixed"]), nil); err == nil {
		t.Fatal("units without an anchor were read")
	}
}

// FuzzDF194Units: no page makes the decoder read or write outside its buffers.
func FuzzDF194Units(f *testing.F) {
	anchor, pages := df194Pages()
	for _, n := range []string{"mixed", "short", "raw unit", "one value", "tiny"} {
		f.Add(refUnitsBlock(anchor, pages[n]), uint32(len(pages[n])), ^uint64(0))
	}
	f.Fuzz(func(t *testing.T, z []byte, n uint32, want uint64) {
		if n == 0 || n > refPage2Size {
			return
		}
		guard := bytes.Repeat([]byte{0xa5}, int(n)+64)
		_ = decodeRefUnits(z, int(n), anchor, want, func(u int) []byte {
			hi := min((u+1)*refUnitSize, int(n))
			return guard[u*refUnitSize : hi : hi]
		})
		for _, b := range guard[n:] {
			if b != 0xa5 {
				t.Fatal("wrote past the page")
			}
		}
	})
}

// TestDF194Layout: units follow one full page and nothing else; the layout check and the readers' page table agree.
func TestDF194Layout(t *testing.T) {
	const P, U, C, R, S = packCodecRefPage2, packCodecRefUnits, packCodecRefCtx, packCodecRel2, packCodecStatic
	for _, c := range []struct {
		codecs []byte
		parts  int // 0: refused
	}{
		{[]byte{P, U, U, C, R, S}, 1}, {[]byte{P, U, R}, 1}, {[]byte{P, U, R, P, P, R, P, U, C, R}, 3},
		{[]byte{U, R}, 0}, {[]byte{P, P, U, R}, 0}, {[]byte{P, U, P, R}, 0}, {[]byte{P, U, S}, 0}, {[]byte{P, U, R, U, R}, 0}, {[]byte{P, C, U, R}, 0},
		{[]byte{packCodecRefPage, U, R}, 0}, {[]byte{P, U, packCodecRel}, 0}, {append(append([]byte{P}, bytes.Repeat([]byte{U}, refMaxPages2)...), R), 0},
		{append(append([]byte{P}, bytes.Repeat([]byte{U}, refMaxPages2-1)...), R), 1},
	} {
		var l refLayout
		var err error
		var es []packEntry
		for i, x := range c.codecs {
			es = append(es, packEntry{codec: x, logical: refPage2Size, stored: 9, off: uint64(i * 100)})
			if err == nil {
				err = l.add(&es[i])
			}
		}
		if err == nil {
			err = l.finish()
		}
		if (err == nil) != (c.parts > 0) || err == nil && l.parts+1 != c.parts {
			t.Errorf("%v: %v, %d parts", c.codecs, err, l.parts+1)
		}
		if err != nil {
			continue
		}
		root, last := fileRefs(bytes.NewReader(nil), es), -1
		for i, e := range es {
			if e.codec == P && (i == 0 || !isRefRecord(es[i-1].codec)) {
				last = i
			}
			if e.codec == R && root.at(e.off).pages[0].off != es[last].off {
				t.Errorf("%v: record %d belongs to another reference", c.codecs, i)
			}
		}
	}
	for n, ok := range map[uint32]bool{100: false, refUnitSize: true, refUnitSize + 1: false, 3 * refUnitSize: true, refPage2Size: true} {
		var l refLayout
		if l.add(&packEntry{codec: P, logical: n}) != nil || (l.add(&packEntry{codec: U, logical: 100}) == nil) != ok {
			t.Errorf("an anchor of %d bytes: want %v", n, ok)
		}
	}
	var l refLayout // a short page of units is the last
	if l.add(&packEntry{codec: P, logical: refUnitSize}) != nil || l.add(&packEntry{codec: U, logical: refUnitSize}) != nil || l.add(&packEntry{codec: U, logical: 9}) == nil {
		t.Error("a page after a short one was accepted")
	}
}

// df194Pack returns the store's pack with an anchored reference.
func df194Pack(t *testing.T, dir string) (string, []packEntry) {
	t.Helper()
	p, es := df132Pack(t, dir)
	if p == "" || es[0].codec != packCodecRefPage2 || es[1].codec != packCodecRefUnits {
		t.Fatalf("no anchored reference (%v)", df137Codecs(es))
	}
	return p, es
}

// TestDF194Lifecycle: maintenance builds an anchored reference behind its fence; a small read keeps the anchor and a few units, not the pages; the
// store survives rewriting, deletion, a pack of the older form beside it, transfer, tiers and a remote body.
func TestDF194Lifecycle(t *testing.T) {
	g1CDCSpecific(t, "layout")
	objs := df194Collection(1, 120)
	func() {
		defer func(v bool) { packAnchorOn = v }(packAnchorOn)
		packAnchorOn = false
		dir := df132Store(t, objs)
		_, es := df132Pack(t, dir)
		if c := df137Codecs(es); c[packCodecRefPage2] < refAnchorPages || c[packCodecRefUnits] != 0 {
			t.Fatalf("older form: %v", c)
		}
		df132Check(t, dir, objs)
		packAnchorOn = true
		df132Repack(t, dir, "")
		_, err := gcCollect(dir, true)
		mustOK(t, err)
		df194Pack(t, dir)
		df132Check(t, dir, objs)
	}()
	dir := df132Store(t, objs)
	_, es := df194Pack(t, dir)
	s, err := OpenStore(dir)
	mustOK(t, err)
	if !slices.Contains(s.formatSnapshot().Features, packRef3Feature) {
		t.Fatal("published without its fence")
	}
	var all int64
	for _, e := range es {
		if isRefRecord(e.codec) {
			all += int64(e.logical)
		}
	}
	var held int64
	for _, k := range df132Keys(objs)[:20] {
		df132Reset()
		if _, got, err := s.GetObject("b", k); err != nil || !bytes.Equal(got, objs[k]) {
			t.Fatalf("%s: %v", k, err)
		}
		held += refPageCache.n - int64(es[0].logical)
	}
	if held <= 0 || held/20 > all/4 {
		t.Fatalf("a read keeps %d bytes beside the anchor, of a reference of %d", held/20, all)
	}
	for i, k := range df132Keys(objs) {
		if i%2 == 0 {
			mustOK(t, s.DeleteObject("b", k))
			delete(objs, k)
		}
	}
	res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: new(int)})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&res))
	mustOK(t, s.Close())
	df132Repack(t, dir, "")
	_, err = gcCollect(dir, true)
	mustOK(t, err)
	df132Check(t, dir, objs)

	r := newDF22Remote(t)
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	objs = df194Collection(2, 110)
	dir = df132Store(t, objs)
	df194Pack(t, dir)
	s, err = OpenStore(dir)
	mustOK(t, err)
	entries, err := s.captureSnapshotEntries("b", "")
	mustOK(t, err)
	snap := newUUIDv7()
	mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snap, CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}))
	mustOK(t, s.Close())
	out, dst := filepath.Join(t.TempDir(), "b.zs3b"), filepath.Join(t.TempDir(), "dst")
	_, err = exportBundleFile(dir, snap, out, true)
	mustOK(t, err)
	_, err = importBundleFile(dst, out)
	mustOK(t, err)
	_, err = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	mustOK(t, err)
	df194Pack(t, dir)
	s = df23Offload(t, dir, r, "")
	defer s.Close()
	df132Reset()
	b5CheckAll(t, s, objs)
}

// TestDF194Damage: damage of a unit, of its digest, of the page's codes and of the anchor is found by verify, makes unreadable only
// records that use it, and never gives wrong bytes; an intact copy of the file reads again.
func TestDF194Damage(t *testing.T) {
	g1CDCSpecific(t, "layout")
	objs := df194Collection(3, 120)
	dir := df132Store(t, objs)
	p, es := df194Pack(t, dir)
	good, err := os.ReadFile(p)
	mustOK(t, err)
	mustOK(t, os.Chmod(p, 0o644))
	u := es[2]
	x := refUnitDecoder{}
	rest, ok := x.cols.parse(good[u.off:][:u.stored])
	if !ok {
		t.Fatal("codes")
	}
	table := int(u.stored) - len(rest)
	units := (int(u.logical) + refUnitSize - 1) / refUnitSize
	first := int(binary.LittleEndian.Uint16(rest)) &^ refUnitRaw
	for name, c := range map[string]struct {
		at        uint64
		few, most int // unreadable of all objects, in percent
	}{
		"unit": {u.off + uint64(table+units*refUnitEntry+first/2), 0, 45}, "digest": {u.off + uint64(table) + 5, 0, 45},
		"codes": {u.off + 3, 0, 95}, "anchor": {es[0].off + uint64(es[0].stored/2), 50, 100},
	} {
		bad := slices.Clone(good)
		bad[c.at] ^= 0x10
		mustOK(t, os.WriteFile(p, bad, 0o644))
		df132Reset()
		s, err := OpenStore(dir)
		mustOK(t, err)
		lost := 0
		for k, want := range objs {
			if _, got, err := s.GetObject("b", k); err != nil {
				lost++
			} else if !bytes.Equal(got, want) {
				t.Fatalf("%s: %s has wrong bytes", name, k)
			}
		}
		vr, err := s.Verify(true)
		if err == nil && vr.OK() {
			t.Errorf("%s: verify found nothing", name)
		}
		mustOK(t, s.Close())
		if lost*100 <= c.few*len(objs) || lost*100 > c.most*len(objs) {
			t.Errorf("%s: %d of %d objects unreadable", name, lost, len(objs))
		}
	}
	mustOK(t, os.WriteFile(p, good, 0o644))
	df132Check(t, dir, objs)
}

// TestDF194PoorUnits: a record copies from the anchor what others would send it to a unit for, and nothing from a unit that supplies little.
func TestDF194PoorUnits(t *testing.T) {
	common := b5Text(1, refPage2Size)
	rest := b5Text(2, 3*refPage2Size)
	var twice []byte // held by the anchor and by units
	for i := range 20 {
		copy(rest[i*2000+500:][:1000], common[i*3000:])
		twice = append(append(twice, common[i*3000:][:1000]...), b5Text(uint64(100+i), 50)...)
	}
	r := newAnchoredRefEnc(slices.Concat(common, rest), len(common))
	var w relCoder
	used := func(d []byte) (m map[int]int) {
		m = map[int]int{}
		w.parse(r, d)
		at := 0
		for _, c := range w.c {
			at += c.lit
			if !bytes.Equal(r.data[c.off:c.off+c.n], d[at:at+c.n]) {
				t.Fatal("a copy of other bytes")
			}
			at += c.n
			for o := c.off; o < c.off+c.n; o++ {
				m[o/refUnitSize]++
			}
		}
		return
	}
	fromAnchor, all := 0, 0
	for u, n := range used(twice) {
		if all += n; r.free(u) {
			fromAnchor += n
		}
	}
	if all < 19000 || fromAnchor < all*2/3 {
		t.Errorf("%d of %d bytes from the anchor, which has them all", fromAnchor, all)
	}
	m := used(slices.Concat(rest[60000:64000], b5Text(5, 300), rest[90000:90000+refPageFloor-100], b5Text(6, 200)))
	for u, n := range m {
		if !r.free(u) && n < refPageFloor {
			t.Errorf("%d bytes from unit %d", n, u)
		}
	}
	if m[refPageUnits+60000/refUnitSize] == 0 {
		t.Errorf("a rich unit was left out: %v", m)
	}
}

// TestDF194Joined: a pack of several parts, with and without anchors, gives every record of each part its own reference, in readers and in checks.
func TestDF194Joined(t *testing.T) {
	l := newAuthLab(t)
	skip := func(_ compactCandidate, err error) error { return err }
	var doomed []packUsage
	entries, paths, want := map[int32][]packEntry{}, map[int32]string{}, map[[32]byte][]byte{}
	var batch []compactCandidate
	seen := map[[32]byte]bool{}
	for i, objs := range []map[string][]byte{df194Collection(11, 90), df132Collection(12, 40), df194Collection(13, 90)} {
		b, read := df35Batch(df132Values(objs))
		p, es, err := l.s.stagePack(tierHot, b, read, skip, newPackCompressor())
		mustOK(t, err)
		if es[1].codec == packCodecRefUnits != (i != 1) {
			t.Fatalf("part %d: %v", i, df137Codecs(es))
		}
		info, err := l.s.publishPack(tierHot, p, es)
		mustOK(t, err)
		if p = info.path; !joinable(p, seen) {
			t.Fatalf("part %d cannot be joined", i)
		}
		doomed = append(doomed, packUsage{idx: int32(i)})
		entries[int32(i)], paths[int32(i)] = es, p
		for _, c := range b {
			d, err := read(c.sum)
			mustOK(t, err)
			want[c.sum] = bytes.Clone(d)
		}
		batch = append(batch, b...)
	}
	staged, es, err := l.s.stageJoined(tierHot, doomed, entries, paths, batch, skip, 0, packEncoding{}, new([32]byte))
	mustOK(t, err)
	info, err := l.s.publishPack(tierHot, staged, es)
	mustOK(t, err)
	mustOK(t, checkPackRecords(info.path))
	st := l.s.packSnap()
	for range 2 { // from the pack, then from the page cache
		df33ResetDicts()
		n := 0
		for sum, d := range want {
			var locs [4]packLoc
			for _, loc := range st.appendLocs(locs[:0], sum) {
				if got, err := st.readPackedT(sum, loc, nil, nil); err != nil || !bytes.Equal(got, d) {
					t.Fatalf("record %x: %v", sum[:6], err)
				}
				n++
			}
		}
		if n != 2*len(want) {
			t.Fatalf("%d copies of %d records", n, len(want))
		}
	}
}

// TestDF194PageCache: a page's units are found one by one; a page that is short a second time is wanted whole while there is room and by the
// unit when there is none; what is kept is counted once and leaves with its page.
func TestDF194PageCache(t *testing.T) {
	r := &packRefs{}
	for i := range 4 {
		e := packEntry{codec: packCodecRefUnits, logical: refPage2Size}
		if i == 0 {
			e = packEntry{codec: packCodecRefPage2, logical: 3 * refUnitSize}
		}
		if !r.add(e) {
			t.Fatal("page refused")
		}
	}
	c := &refPages{m: map[refPageKey]*list.Element{}}
	unit := func(p, k int) int { return 3 + (p-1)*refPageUnits + k }
	ask := func(us ...int) ([]refMiss, [][]byte) {
		got := make([][]byte, unit(4, 0))
		return c.getUnits(r, "p", 10, got, us), got
	}
	if ms, _ := ask(1, unit(1, 0), unit(1, 5), unit(3, 7)); !slices.Equal(ms, []refMiss{{0, 2, 2}, {1, 1 | 1<<5, 1 | 1<<5}, {3, 1 << 7, 1 << 7}}) {
		t.Fatalf("an empty cache: %+v", ms)
	}
	c.put(refPageKey{"p", 10}, make([]byte, 3*refUnitSize))
	five := bytes.Repeat([]byte{5}, refUnitSize)
	for range 2 {
		c.putUnits(refPageKey{"p", 11}, &[refPageUnits][]byte{5: five})
	}
	if c.n != 4*refUnitSize {
		t.Fatalf("%d bytes counted", c.n)
	}
	ms, got := ask(1, unit(1, 5), unit(1, 6))
	if !slices.Equal(ms, []refMiss{{1, 1 << 6, 1<<refPageUnits - 1}}) || len(got[1]) != refUnitSize || !bytes.Equal(got[unit(1, 5)], five) {
		t.Fatalf("with room: %+v", ms)
	}
	full := refPageBudget() - refPage2Size + 1
	c.n += full
	if ms, _ = ask(unit(1, 6)); !slices.Equal(ms, []refMiss{{1, 1 << 6, 1 << 6}}) {
		t.Fatalf("without room: %+v", ms)
	}
	c.n -= full
	for i := range 40 {
		c.put(refPageKey{"q", i}, make([]byte, refPageBudget()/8))
	}
	if ms, _ = ask(unit(1, 5)); len(ms) != 1 || c.n > refPageBudget() || len(c.m) != c.lru.Len() || c.n != int64(len(c.m))*refPageBudget()/8 {
		t.Fatalf("after eviction: %+v, %d bytes in %d pages", ms, c.n, len(c.m))
	}
}
