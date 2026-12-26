package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"sync"
	"testing"
	"time"
)

func TestAstraOutputCredit(t *testing.T) {
	c := newWinCache(winDefaultBytes)
	tag := [32]byte{201}
	f := xdFrame{tpos: 4097, span: 4 << 20, mode: xdModeDeflate}
	key := servedPartKey(tag, f.tpos)
	orig := genRandomBytes(872, int(f.span))
	pr := &xdProg{tpos: f.tpos, span: f.span, rel: []uint32{0}, tag: []uint16{0}, ref: []uint32{0}, data: bytes.Clone(orig)}
	makeOut := func() *servedOutput { return &servedOutput{c: c, tag: tag, born: cacheNow()} }
	start := authLongHeld.Load()
	a := makeOut()
	a.offer(f, pr)
	a.finish(false)
	if c.touched(key) {
		t.Fatal("failed sighting")
	}
	a.offer(f, pr)
	a.finish(true)
	if !c.touched(key) || c.st.spanKept.Load() != 0 {
		t.Fatal("first sighting")
	}
	c.collecting.Store(c.budget)
	a.offer(f, pr)
	if a.held != 0 {
		t.Fatal("overdraft")
	}
	c.collecting.Store(0)
	authLongHeld.Store(authLongBudget)
	a.offer(f, pr)
	authLongHeld.Store(start)
	if a.held != 0 || c.collecting.Load() != 0 {
		t.Fatal("held overdraft")
	}
	a.offer(f, pr)
	if a.held < f.span {
		t.Fatal("missing reservation")
	}
	a.finish(false)
	if !c.touched(key) || c.st.spanKept.Load() != 0 || authLongHeld.Load() != start {
		t.Fatal("abort")
	}
	var group sync.WaitGroup
	out := make([]*servedOutput, 8)
	for i := range out {
		out[i] = makeOut()
		group.Add(1)
		go func() { defer group.Done(); out[i].offer(f, pr) }()
	}
	group.Wait()
	if h := c.collecting.Load(); h != f.span+64*spanOverhead || authLongHeld.Load() != start+h {
		t.Fatal(h, authLongHeld.Load())
	}
	for _, b := range out {
		b.finish(true)
	}
	clear(pr.data)
	dst := make([]byte, f.span-12)
	e := authLongExt{f.tpos + 7, dst}
	if !a.hit(f, e) || !bytes.Equal(orig[7:len(orig)-5], dst) {
		t.Fatal("aliased, clipped or missing")
	}
	if c.shard(spanKey(tag, 1)).ents[spanKey(tag, 1)] != nil || c.shard(spanKey(tag, 1025)).ents[spanKey(tag, 1025)] != nil {
		t.Fatal("partial edge as span")
	}
	if p, _ := c.checkedSpan(spanKey(tag, 2), false); !bytes.Equal(orig[4095:8191], p) {
		t.Fatal("wrong aligned bytes")
	}
	sh := c.shard(key)
	ent := sh.ents[key].Value.(*winEnt)
	b := makeOut()
	b.c = c.purged(map[[32]byte]struct{}{tag: {}})
	if b.hit(f, e) {
		t.Fatal("retired")
	}
	b.c = c.purged(nil)
	if !b.hit(f, e) {
		t.Fatal("lost live fragments")
	}
	var cursor spanCursor
	first := int64(servedPart / spanSize)
	for i := first; i < 2*first; i++ {
		p, ok := cursor.read(b.c, tag, i)
		at := i*spanSize - f.tpos
		if !ok || cap(p) != spanSize || !bytes.Equal(p, orig[at:at+spanSize]) {
			t.Fatal("view", i)
		}
		b.c.keepSpan(spanKey(tag, i), bytes.Clone(p), false)
		if q, _ := b.c.checkedSpan(spanKey(tag, i), false); q != nil {
			t.Fatal("duplicate", i)
		}
	}
	mixed := byteRange{servedPart - 17, 2*servedPart + 331}
	r := b.c.covered(tag, mixed)
	if r == nil {
		t.Fatal("gap across extent")
	}
	got, err := df134All(r)
	if err != nil || !bytes.Equal(got, orig[mixed.start-f.tpos:mixed.end-f.tpos+1]) {
		t.Fatal("clip", err)
	}
	groupKey := servedPartKey(tag, servedPart)
	sh2 := b.c.shard(groupKey)
	groupEntry := sh2.ents[groupKey].Value.(*winEnt)
	groupEntry.data[17] ^= 1
	if b.c.covered(tag, mixed) != nil || b.c.st.corrupt.Load() != 1 {
		t.Fatal("extent CRC")
	}
	groupEntry.data[17] ^= 1 // restore aliased bytes in the original cache
	ent.born = cacheNow() - int64(cacheRevalidateAfter) - 1
	if a.hit(f, e) {
		t.Fatal("expired")
	}
	sh = c.shard(spanKey(tag, 2))
	sh.ents[spanKey(tag, 2)].Value.(*winEnt).data[0] ^= 1
	if a.hit(f, authLongExt{f.tpos + spanSize, dst[:50]}) || c.st.corrupt.Load() != 1 {
		t.Fatal("corrupt")
	}
	if authLongHeld.Load() != start {
		t.Fatal("leak")
	}
	df134Sound(t, c)
}

func TestAstraServedOutput(t *testing.T) {
	useProductionLayout(t)
	// Build three explicit DEFLATE literals so the activation assertion
	// is independent of the host toolchain's binary size or compression.
	l := newAuthLab(t)
	base := genRandomBytes(515, 64<<10)
	pin, err := g1Pin(l.s, base)
	mustOK(t, err)
	const span = 3 << 20
	data := genRandomBytes(305, 3*span)
	for i := range data {
		data[i] &= 15
	}
	sum := sha256Sum(data)
	refs := []xdBaseRef{{pin, int64(len(base))}}
	blob := append([]byte(xdMagic), xdVersion)
	blob = binary.AppendUvarint(blob, uint64(len(data)))
	blob = append(blob, sum[:]...)
	blob = append(blob, 1)
	blob = append(blob, pin[:]...)
	blob = binary.AppendUvarint(blob, uint64(len(base)))
	blob = binary.AppendUvarint(blob, 3)
	var payload []byte
	for i := range 3 {
		raw := append(binary.AppendUvarint([]byte{0}, span), data[i*span:(i+1)*span]...)
		prog := xdDeflate(raw, 1)
		blob = binary.AppendUvarint(blob, span)
		blob = append(blob, xdModeDeflate)
		blob = binary.AppendUvarint(blob, uint64(len(prog)))
		payload = append(payload, prog...)
	}
	rec := &authRecord{SHA: sum, Size: int64(len(data)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: refs}
	rec.Pieces, err = l.s.authWritePieces(context.Background(), append(blob, payload...))
	mustOK(t, err)
	mustOK(t, l.s.authPublish(rec))
	l.put("served", data)
	l.close()
	l.open()
	_, sm, e := l.s.headServed("b", "served")
	mustOK(t, e)
	c := newWinCache(16 << 20)
	l.s.win.Store(c)
	rg := byteRange{0, int64(len(data)) - 1}
	initial := authLongHeld.Load()
	open := func() objectReader { return l.s.openServedReader(sm, rg) }
	check := func(r objectReader) {
		t.Helper()
		got, err := df134All(r)
		mustOK(t, err)
		if !bytes.Equal(data, got) || authLongHeld.Load() != initial {
			t.Fatal("whole response")
		}
		df134Sound(t, c)
	}
	check(open())
	if c.st.spanKept.Load() != 0 {
		t.Fatal("first touch")
	}
	r := open()
	_, e = r.next()
	mustOK(t, e)
	r.close()
	df134Sound(t, c)
	if c.st.spanKept.Load() != 0 || authLongHeld.Load() != initial {
		t.Fatal("early close")
	}
	r = open()
	body := r.(*primedReader).rd.(*authObjReader)
	body.want[0] ^= 1
	if _, err := df134All(r); err != errAuthMismatch || c.st.spanKept.Load() != 0 || authLongHeld.Load() != initial {
		t.Fatal("bad digest", err)
	}
	df134Sound(t, c)
	check(open())
	if c.st.spanKept.Load() == 0 {
		t.Fatal("missed repeat")
	}
	check(open())
	hits := c.st.spanHits.Load()
	if hits == 0 {
		t.Fatal("no hits")
	}
	// The first two eligible frames have populated ordinary aligned
	// spans. Check both direct span reuse and body-level lookup.
	for _, q := range []byteRange{{113, 2301}, {313, 2<<20 + 13}} {
		r := l.s.openServedReader(sm, q)
		got, e := df134All(r)
		if e != nil || !bytes.Equal(got, data[q.start:q.end+1]) || c.st.spanHits.Load() <= hits {
			t.Fatal("range reuse", q, e)
		}
		hits = c.st.spanHits.Load()
	}
	q := byteRange{911, 2<<20 + 57}
	r = l.s.openBodyReaderFor(sm, q, false)
	got, e := df134All(r)
	if e != nil || !bytes.Equal(got, data[q.start:q.end+1]) || c.st.spanHits.Load() <= hits {
		t.Fatal("direct body", e)
	}
	hits = c.st.spanHits.Load()
	check(l.s.openServedReaderFor(sm, rg, true))
	untagged, err := l.s.authOpenReader(sm.man, rg)
	mustOK(t, err)
	if untagged == nil {
		t.Fatal("missing authority reader")
	}
	check(untagged)
	if c.st.spanHits.Load() != hits {
		t.Fatal("background or untagged reuse")
	}
	t.Run("age", func(t *testing.T) {
		// Simulate a slow second request with both exact edges eligible.
		// Remove the group after the first returned bytes. Neither this
		// eviction nor a different clock may grant them a new lifetime.
		for _, q := range []byteRange{{113, 2<<20 + 39}, {3 << 20, (5 << 20) - 1}} {
			n := q.end - q.start + 1
			before := c.st.spanKept.Load()
			hits := c.st.spanHits.Load()
			body := l.s.openBodyReaderFor(sm, q, false)
			if !reserveBudget(&c.collecting, n, c.budget) {
				body.close()
				t.Fatal("reserve")
			}
			r := &longReader{s: l.s, c: c, sm: sm, rng: q, off: q.start, rd: body, again: true, held: n, waited: time.Second}
			if m := q.start % spanSize; m != 0 {
				r.interior = true
				r.leading = make([]byte, 0, spanSize-m)
				r.trailing = true
			}
			part, err := r.next()
			if err != nil || len(part) == 0 || c.st.spanHits.Load() == hits {
				r.close()
				t.Fatal("inactive", err)
			}
			prefix := bytes.Clone(part)
			key := servedPartKey(sm.sha, q.start-q.start%servedPart)
			sh := c.shard(key)
			sh.mu.Lock()
			el := sh.ents[key]
			if el != nil {
				sh.remove(el)
			}
			sh.mu.Unlock()
			rest, err := df134All(r)
			if err != nil || el == nil || !bytes.Equal(append(prefix, rest...), data[q.start:q.end+1]) || c.collecting.Load() != 0 {
				t.Fatal("stream", err)
			}
			if n := c.st.spanKept.Load() - before; n != 0 {
				t.Fatal("renewed cached bytes", n)
			}
			df134Sound(t, c)
		}
	})
}

// Between selection and publication another client can fill the
// shard. Neither provisional nor completed output may displace it.
func TestAstraSpareAdmission(t *testing.T) {
	c := newWinCache(12 << 20)
	tag := [32]byte{33}
	a := &servedOutput{c: c, tag: tag, born: cacheNow()}
	f := xdFrame{tpos: 511, span: 4 << 20, mode: xdModeDeflate}
	if !a.selectFrame(f, authLongExt{}) || a.selectFrame(f, authLongExt{off: f.tpos + 1}) || a.selectFrame(xdFrame{tpos: f.tpos + f.span, span: f.span}, authLongExt{}) {
		t.Fatal("cumulative eligibility")
	}
	pr := &xdProg{tpos: f.tpos, span: f.span, rel: []uint32{0}, tag: []uint16{0}, ref: []uint32{0}, data: genRandomBytes(326, int(f.span))}
	k := servedPartKey(tag, f.tpos)
	door, h := c.doorOf(k)
	door.Store(h)
	a.offer(f, pr)
	if a.held == 0 {
		t.Fatal("not staged")
	}
	sh := c.shard(k)
	for i := int64(0); sh.tot+spanOverhead+1 <= c.budget/winShards; i++ {
		fill := spanKey([32]byte{57}, i)
		if c.shard(fill) == sh {
			c.keepSpan(fill, make([]byte, min(64<<10, c.budget/winShards-sh.tot-spanOverhead)), false)
		}
	}
	before := sh.tot
	a.finish(true)
	if c.st.evict.Load() != 0 || before != sh.tot || sh.ents[k] != nil {
		t.Fatal("displaced live entries")
	}
	b := &servedOutput{c: c, tag: tag, born: cacheNow()}
	b.offer(f, pr)
	if b.held != 0 {
		b.finish(false)
		t.Fatal("staged despite full shard")
	}
	df134Sound(t, c)
}

// A short aligned block has the same name regardless of the frame
// geometry. Adjacent edge blocks must never alias each other or a
// block at the start of the object.
func TestAstraExtentKeys(t *testing.T) {
	tag := [32]byte{37}
	for _, base := range []int64{0, servedPart, 33 * servedPart, 1 << 34} {
		for _, skip := range []int64{0, 1, spanSize - 1, spanSize, servedPart - 1} {
			for _, length := range []int64{1, spanSize - 1, spanSize, servedPart - 1, servedPart, servedPart + 1, 3*servedPart + spanSize + 7} {
				start := base + skip
				end := start + length
				seen := map[winKey]bool{}
				for pos := start; pos < end; {
					k, n := servedRangeKey(tag, pos, end)
					if n <= 0 || n > end-pos || seen[k] {
						t.Fatal("overlap", start, end, pos, n)
					}
					seen[k] = true
					if n == spanSize {
						if pos%spanSize != 0 || k != spanKey(tag, pos/spanSize) {
							t.Fatal("edge index", pos, k.idx)
						}
					} else if k != servedPartKey(tag, pos) || n >= spanSize && (n != servedPart || pos%servedPart != 0) {
						t.Fatal("extent index", pos, n)
					}
					pos += n
				}
			}
		}
	}
}
