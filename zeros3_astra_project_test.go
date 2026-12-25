package main

import (
	"bytes"
	"encoding/binary"
	"math/rand/v2"
	"testing"
)

func TestAstraNestedDestinations(t *testing.T) {
	s := newTestStore(t)
	base := genRandomBytes(321, 2<<20)
	pin, err := g1Pin(s, base)
	mustOK(t, err)
	refs := []xdBaseRef{{pin, int64(len(base))}}
	var spans []int64
	var programs [][]byte
	var want []byte
	const unit = 64 << 10
	for i := range 24 {
		start := (23 - i) * unit
		b := base[start : start+unit]
		// Alternating copy, literal and mixed paths in the same fill.
		var p []byte
		switch i % 3 {
		case 0:
			p = binary.AppendUvarint(binary.AppendUvarint([]byte{1, 0}, uint64(start)), unit)
		case 1:
			p = append(binary.AppendUvarint([]byte{0}, unit), b...)
		default:
			p = append(binary.AppendUvarint([]byte{0}, 121), b[:121]...)
			p = binary.AppendUvarint(binary.AppendUvarint(append(p, 1, 0), uint64(start+121)), unit-121)
		}
		spans = append(spans, unit)
		programs = append(programs, p)
		want = append(want, b...)
	}
	blob := df106Envelope(int64(len(want)), sha256Sum(want), refs, spans, programs)
	c, rec := df106Delta(t, s, want, blob, refs, true)
	c.sparse = false
	b, _, err := c.body(rec.SHA, 0, 1)
	mustOK(t, err)
	x := &authLong{c: c, pool: new(authScratch)}
	defer x.close()
	if !x.canProject(b) || x.canProject(new(authWinBody)) {
		t.Fatal("wrong route")
	}
	c.sparse = true
	if x.canProject(b) {
		t.Fatal("sparse")
	}
	c.sparse = false
	in := x.basesOf(new(authDeltaBody), []authBody{b})
	rng := rand.New(rand.NewPCG(114, 227))
	for round := range 20 {
		// Disjoint source intervals in each unit with arbitrary destination
		// order. Keep every gap poisoned to catch accidental wide writes.
		dst := []authLongExt{{p: bytes.Repeat([]byte{149}, len(want))}, {p: bytes.Repeat([]byte{82}, len(want))}}
		ref := [][]byte{bytes.Clone(dst[0].p), bytes.Clone(dst[1].p)}
		var copies []authLongCopy
		for i := range 24 {
			for j := range 8 {
				src := i*unit + j*8192 + rng.IntN(24)
				n := 24 + rng.IntN(8135)
				to := (23-i)*unit + (7-j)*8192 + 12
				e := rng.IntN(2)
				copy(ref[e][to:to+n], want[src:src+n])
				copies = append(copies, authLongCopy{uint32(src % unit), uint32(to), uint32(n), uint32(i), uint32(e)})
			}
		}
		mustOK(t, x.scatter(in, [][]authLongCopy{copies}, len(copies), dst))
		if len(x.kept) != 0 || x.bytes != 0 || !bytes.Equal(ref[0], dst[0].p) || !bytes.Equal(ref[1], dst[1].p) {
			t.Fatal("routing", round, len(x.kept))
		}
	}
	// Overlapping source bytes need real fanout. The caller may supply
	// residuals and the output must remain independent of the cached unit.
	out := bytes.Repeat([]byte{7}, 2*unit)
	cs := []authLongCopy{{0, 0, unit, 0, 0}, {0, unit, unit | authLongRes, 0, 0}}
	mustOK(t, x.scatter(in, [][]authLongCopy{cs}, 2, []authLongExt{{p: out}}))
	for i, v := range want[:unit] {
		if out[i] != v || out[unit+i] != v+7 {
			t.Fatal("fanout", i)
		}
	}
	if len(x.kept) != 1 {
		t.Fatal("missing ordinary fallback")
	}
	clear(out)
	cs = []authLongCopy{{0, 0, unit, 0, 0}}
	mustOK(t, x.scatter(in, [][]authLongCopy{cs}, 1, []authLongExt{{p: out}}))
	if !bytes.Equal(out[:unit], want[:unit]) {
		t.Fatal("cached alias")
	}
	x.stop.Store(true)
	cs = []authLongCopy{{0, 0, unit, 1, 0}}
	if e := x.scatter(in, [][]authLongCopy{cs}, 1, []authLongExt{{p: out}}); e != errAuthLongStopped {
		t.Fatal("late work", e)
	}
}
