package main

import (
	"bytes"
	"encoding/binary"
	"math/rand/v2"
	"testing"
)

func TestAstraPieceSteps(t *testing.T) {
	rng := rand.New(rand.NewPCG(234671, 742173))
	base := genRandomBytes(62, 1<<20)
	s := newTestStore(t)
	sha, err := g1Pin(s, base)
	mustOK(t, err)
	refs := []xdBaseRef{{sha, int64(len(base))}}
	h := xdHeader{ver: xdVersion, bases: refs}
	var spans []int64
	var programs [][]byte
	var want []byte
	check := func(data []byte, span int64, expect bool) {
		t.Helper()
		f := xdFrame{span: span, plen: int64(len(data))}
		bi, off, v, ok := rawSingle(&h, f, data)
		if expect && !ok {
			t.Fatal("not selected")
		}
		if !ok {
			return
		}
		h.frames = []xdFrame{f}
		p, err := xdLowerFrame(&h, 0, data, nil)
		if err != nil || len(p.rel) != 1 {
			t.Fatalf("invalid fast operation %v", err)
		}
		pos, n, k, a, d := p.op(0)
		if pos != 0 || n != span || k != bi || bi >= 0 && a != off || !bytes.Equal(v, d) {
			t.Fatal("different operation")
		}
	}
	for i := range 14443 {
		n := int64(4 + rng.IntN(263))
		start := rng.IntN(len(base) - int(n))
		b := base[start : start+int(n)]
		var prog []byte
		switch i % 4 {
		case 0, 1:
			prog = append(binary.AppendUvarint([]byte{0}, uint64(n)), b...)
		case 2:
			prog = binary.AppendUvarint(binary.AppendUvarint([]byte{1, 0}, uint64(start)), uint64(n))
		case 3:
			// Valid multi-operation fallback, preserving the exact output.
			prog = append([]byte{0, 1, b[0]}, binary.AppendUvarint([]byte{0}, uint64(n-1))...)
			prog = append(prog, b[1:]...)
		}
		check(prog, n, i%4 != 3)
		check(prog[:rng.IntN(len(prog))], n, false)
		alt := bytes.Clone(prog)
		alt[rng.IntN(len(alt))] ^= byte(1 + rng.IntN(255))
		check(alt, n, false)
		spans = append(spans, n)
		programs = append(programs, prog)
		want = append(want, b...)
	}
	blob := df106Envelope(int64(len(want)), sha256Sum(want), refs, spans, programs)
	c, rec := df106Delta(t, s, want, blob, refs, true)
	c.sparse = false
	obj, _, err := c.body(rec.SHA, 0, 1)
	mustOK(t, err)
	x := &authLong{c: c, top: obj}
	defer x.close()
	for _, r := range []byteRange{{0, int64(len(want)) - 1}, {11, int64(len(want)) - 111}, {60431, 99877}} {
		b := make([]byte, r.end-r.start+1)
		mustOK(t, x.fill(obj, []authLongExt{{r.start, b}}))
		if !bytes.Equal(b, want[r.start:r.end+1]) {
			t.Fatalf("range %v", r)
		}
	}
}
