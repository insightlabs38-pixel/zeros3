package main

import (
	"bytes"
	"encoding/binary"
	"math/rand/v2"
	"slices"
	"testing"
)

// Compare arbitrary permutations and many-to-one reads of a source
// to the ordinary scatter, including poisoned gaps and byte overflow.
func TestAstraSplicePartition(t *testing.T) {
	rng := rand.New(rand.NewPCG(719, 521))
	const unit = 64 << 10
	src := genRandomBytes(67, unit)
	for round := range 160 {
		const base = 13317
		dst := []authLongExt{{p: bytes.Repeat([]byte{245}, unit)}, {p: bytes.Repeat([]byte{211}, unit)}}
		ref := []authLongExt{{p: bytes.Clone(dst[0].p)}, {p: bytes.Clone(dst[1].p)}}
		var cs []authLongCopy
		for i := range 32 {
			n := 1 + rng.IntN(3000)
			start := rng.IntN(unit - n + 1)
			if i%7 == 0 {
				start = 0
			}
			if i%11 == 0 {
				start = unit - n
			}
			if i%9 == 0 {
				n = min(n, 1024) | authLongRes
			}
			cs = append(cs, authLongCopy{uint32(start), uint32((i/2)*4096 + 3), uint32(n), 0, uint32(i % 2)})
		}
		rng.Shuffle(len(cs), func(i, j int) { cs[i], cs[j] = cs[j], cs[i] })
		saved := slices.Clone(cs)
		authLongApply(cs, src, ref)
		route := authProjection{copies: func(int) []authLongCopy { return cs }, dst: dst}
		front := []authLongExt{{off: 13, p: []byte{187}}}
		exts, q := route.splice(front, 0, []int64{base, base + unit}, unit)
		if q.copies == nil {
			t.Fatal("missing routing", round)
		}
		prev := int64(base)
		for _, e := range exts[q.lo:q.hi] {
			if e.off < prev || len(e.p) == 0 || len(e.p) != cap(e.p) {
				t.Fatal("partition", round)
			}
			copy(e.p, src[e.off-base:])
			prev = e.off + int64(len(e.p))
		}
		q.finish(exts, dst)
		if !bytes.Equal(ref[0].p, dst[0].p) || !bytes.Equal(ref[1].p, dst[1].p) || !slices.Equal(cs, saved) || front[0].p[0] != 187 {
			t.Fatal("mismatch", round)
		}
	}
	for _, cs := range [][]authLongCopy{
		{{n: unit}, {n: unit}}, {{n: unit/8 + 1 | authLongRes}}, {{n: 0}}, {{src: unit - 4, n: 7}}, make([]authLongCopy, unit/256+1),
	} {
		p := authProjection{copies: func(int) []authLongCopy { return cs }}
		if exts, q := p.splice(nil, 0, []int64{0, unit}, unit); q.copies != nil || len(exts) > 0 {
			t.Fatal("unsafe route")
		}
	}
}

func TestAstraSpliceNested(t *testing.T) {
	s := newTestStore(t)
	const unit = 64 << 10
	const units = 12
	src := genRandomBytes(481, units*unit)
	pin, err := g1Pin(s, src)
	src = bytes.Clone(src)
	src[unit+7] ^= 42 // literal frame, distinct target identity
	mustOK(t, err)
	refs := []xdBaseRef{{pin, int64(len(src))}}
	var spans []int64
	var ops [][]byte
	for i := range units {
		p := binary.AppendUvarint(binary.AppendUvarint([]byte{1, 0}, uint64(i*unit)), unit)
		if i%2 != 0 {
			p = append(binary.AppendUvarint([]byte{0}, unit), src[i*unit:(i+1)*unit]...)
		}
		ops = append(ops, p)
		spans = append(spans, unit)
	}
	blob := df106Envelope(int64(len(src)), sha256Sum(src), refs, spans, ops)
	c, rec := df106Delta(t, s, src, blob, refs, true)
	c.sparse = false
	b, _, err := c.body(rec.SHA, 0, 1)
	mustOK(t, err)
	x := &authLong{c: c, pool: new(authScratch)}
	defer x.close()
	in := x.basesOf(new(authDeltaBody), []authBody{b})
	var cs []authLongCopy
	out := bytes.Repeat([]byte{201}, units*2*unit)
	want := bytes.Clone(out)
	for i := range units {
		dst := 2*unit*i + 5
		for j, span := range [][2]int{{45, 64}, {4, 18}, {38, 42}, {0, 24}, {20, 40}} {
			a, z := span[0]<<10, span[1]<<10
			n := uint32(z - a)
			for k, v := range src[i*unit+a : i*unit+z] {
				if j == 2 {
					v += 201
				}
				want[dst+k] = v
			}
			if j == 2 {
				n |= authLongRes
			}
			cs = append(cs, authLongCopy{uint32(a), uint32(dst), n, uint32(i), 0})
			dst += z - a + 3
		}
	}
	ext := []authLongExt{{p: out}}
	mustOK(t, x.scatter(in, [][]authLongCopy{cs}, len(cs), ext))
	if !bytes.Equal(out, want) || len(x.kept) != 0 || x.bytes != 0 {
		t.Fatal("unexpected materialization or bytes", len(x.kept), x.bytes)
	}
	x.stop.Store(true)
	if err := x.scatter(in, [][]authLongCopy{cs}, len(cs), ext); err != errAuthLongStopped {
		t.Fatal("cancellation", err)
	}
}
