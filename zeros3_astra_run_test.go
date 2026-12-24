package main

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestAstraFrameRun(t *testing.T) {
	var x authLong
	var d authDeltaBody
	n := int64(0)
	for i := range 511 {
		size := int64(1 + i*i%101)
		d.hdr.frames = append(d.hdr.frames, xdFrame{tpos: n, span: size})
		n += size
	}
	b := make([]byte, n)
	for _, f := range d.hdr.frames {
		for _, start := range []int64{f.tpos, f.tpos + f.span - 1} {
			for _, end := range []int64{start + 1, f.tpos + f.span, min(n, start+573), n} {
				e := authLongExt{start, b[start:end]}
				us, err := x.units(&d, []authLongExt{e})
				mustOK(t, err)
				run := frameRun(d.hdr.frames, e)
				if len(run.frames) != len(us) {
					t.Fatal(start, end, len(run.frames), len(us))
				}
				for i, u := range us {
					if run.unit(i) != u {
						t.Fatal("descriptor", start, end, i)
					}
				}
			}
		}
	}
	// A real two-batch selection with clipped ends and many small frames.
	s := newTestStore(t)
	data := genRandomBytes(2711, 3<<20+311)
	base := genRandomBytes(989, 8192)
	sha, err := g1Pin(s, base)
	mustOK(t, err)
	refs := []xdBaseRef{{sha, int64(len(base))}}
	var spans []int64
	var programs [][]byte
	for i := 0; i < len(data); {
		j := min(len(data), i+1443+i%533)
		spans = append(spans, int64(j-i))
		programs = append(programs, append(binary.AppendUvarint([]byte{0}, uint64(j-i)), data[i:j]...))
		i = j
	}
	blob := df106Envelope(int64(len(data)), sha256Sum(data), refs, spans, programs)
	c, rec := df106Delta(t, s, data, blob, refs, true)
	c.sparse = false
	obj, _, err := c.body(rec.SHA, 0, 1)
	mustOK(t, err)
	reader := &authLong{c: c, top: obj}
	defer reader.close()
	for _, a := range []int{0, 1, 1443, 8117} {
		want := data[a : len(data)-a]
		out := make([]byte, len(want))
		mustOK(t, reader.fill(obj, []authLongExt{{int64(a), out}}))
		if !bytes.Equal(want, out) {
			t.Fatal("clipped run", a)
		}
	}
}
