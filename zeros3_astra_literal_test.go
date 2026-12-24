package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
)

func TestAstraLiteralPieces(t *testing.T) {
	s := newTestStore(t)
	base := genRandomBytes(841, 128<<10)
	bsha, e := g1Pin(s, base)
	mustOK(t, e)
	refs := []xdBaseRef{{bsha, int64(len(base))}}
	data := genRandomBytes(842, 3<<20+751)
	const start = 211
	enc := func(b []byte) []byte { return append(binary.AppendUvarint([]byte{0}, uint64(len(b))), b...) }
	n := int64(len(data))
	blob := df106Envelope(n, sha256Sum(data), refs, []int64{start, n - start}, [][]byte{enc(data[:start]), enc(data[start:])})
	c, rec := df106Delta(t, s, data, blob, refs, true)
	c.sparse = false
	c.pc = newXDProgCache(16 << 20)
	obj, _, err := c.body(rec.SHA, 0, 1)
	mustOK(t, err)
	d := obj.(*authDeltaBody)
	x := &authLong{c: c, top: d}
	defer x.close()
	full := authLongExt{off: 0, p: make([]byte, len(data))}
	ok, err := x.literal(d, 1, full)
	if !ok || err != nil || !bytes.Equal(full.p[start:], data[start:]) || !bytes.Equal(full.p[:start], make([]byte, start)) {
		t.Fatalf("full literal: %v %v", ok, err)
	}
	// Read on both sides of piece boundaries with an unaligned target offset.
	for i := range 117 {
		off := int64(i*32063) % n
		length := min(n-off, int64(13+7919*i%(128<<10)))
		buf := make([]byte, length)
		if err := x.fill(d, []authLongExt{{off, buf}}); err != nil || !bytes.Equal(buf, data[off:off+length]) {
			t.Fatalf("range %d+%d: %v", off, length, err)
		}
	}
	c.sparse = true
	if ok, _ := x.literal(d, 1, full); ok {
		t.Fatal("unexpected sparse bypass")
	}
	c.sparse = false
	c.pc = newXDProgCache(64 << 20)
	if ok, _ := x.literal(d, 1, full); ok {
		t.Fatal("displaced cacheable program")
	}
	c.pc = nil
	x.stop.Store(true)
	if ok, err := x.literal(d, 1, full); !ok || !errors.Is(err, errAuthLongStopped) {
		t.Fatal("cancellation", err)
	}
	x.stop.Store(false)
	// A different operation with the same physical size must stay on the parser.
	index := 0
	for index+1 < len(d.blob.offs) && d.blob.offs[index+1] <= d.hdr.frames[1].poff {
		index++
	}
	tag := d.hdr.frames[1].poff - d.blob.offs[index]
	p := rec.Pieces[index]
	head := c.pieces[p.SHA]
	if int64(len(head)) <= tag {
		t.Fatal("fixture header")
	}
	alt := bytes.Clone(head)
	alt[tag] = 1
	c.pieces[p.SHA] = alt
	if ok, _ := x.literal(d, 1, full); ok {
		t.Fatal("accepted nonliteral")
	}
	c.pieces[p.SHA] = head
	// The regular dense path verifies the entire envelope frame. Damage
	// beyond the requested first slice must still fail this window.
	victim := rec.Pieces[len(rec.Pieces)-2]
	corruptChunkAnyLayout(t, s, victim.SHA)
	s.ccache.purge()
	fresh := s.newAuthCtx()
	defer fresh.close()
	fresh.overlay = map[[32]byte]*authRecord{rec.SHA: rec}
	o, _, err := fresh.body(rec.SHA, 0, 1)
	mustOK(t, err)
	other := &authLong{c: fresh, top: o}
	defer other.close()
	if err := other.fill(o, []authLongExt{{start, make([]byte, 511)}}); err == nil {
		t.Fatal("lost distant failure")
	}
}
