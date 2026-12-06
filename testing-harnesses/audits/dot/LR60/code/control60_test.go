package main

import (
	"bytes"
	"testing"
)

func lr60Synthetic(p, row []byte, step int) lr60Group {
	g := lr60Group{payload: p, rows: make([][]byte, 6), lenses: make([][]int, 6)}
	for i := range g.rows {
		g.rows[i] = bytes.Clone(row[i%max(1, len(row)):])
		plen := len(g.rows[i])
		for j := 0; j < plen; j += step {
			g.lenses[i] = append(g.lenses[i], min(step, plen-j))
		}
	}
	g.raw = repIXPackComp(g.payload, g.rows)
	return g
}
func lr60ProveControls(t testing.TB, p, row []byte, step int) {
	g := lr60Synthetic(p, row, step)
	ds := lr60Local(g)
	for _, local := range []bool{false, true} {
		f := lr60Frame(g, ds, local)
		out, e := lr60Restore(f, ds, local)
		if e != nil || !bytes.Equal(out, g.raw) {
			t.Fatal("frame mismatch", e)
		}
		if _, e := lr60Restore(append(bytes.Clone(f), 255), ds, local); e == nil {
			t.Fatal("trailing byte accepted")
		}
	}
	gs := []lr60Group{g, lr60Synthetic(row, p, step)}
	for _, split := range []bool{false, true} {
		b := lr60BundleBytes(gs, split)
		out, e := lr60BundleDecode(b, 6, split)
		if e != nil || len(out) != len(gs) {
			t.Fatal("bundle count", e)
		}
		for i, x := range gs {
			if !bytes.Equal(out[i], x.raw) {
				t.Fatal("bundle bytes")
			}
		}
		if _, e = lr60BundleDecode(append(bytes.Clone(b), 255), 6, split); e == nil {
			t.Fatal("trailing byte accepted")
		}
	}
}
func TestLR60CodecControls(t *testing.T) {
	for _, w := range []int{1, 2, 3, 4, 7, 12, 24, 64} {
		lr60ProveControls(t, []byte("footer"), bytes.Repeat([]byte("abc"), 79), w)
	}
}
func FuzzLR60CodecRoundTrip(f *testing.F) {
	f.Add([]byte("body"), []byte("aaaaaabb"), uint8(2))
	f.Add([]byte{}, []byte{0, 1, 0, 1, 7, 0, 7, 0}, uint8(4))
	f.Fuzz(func(t *testing.T, p, r []byte, w uint8) {
		if len(p)+len(r) > 4096 {
			return
		}
		lr60ProveControls(t, p, r, int(w%64)+1)
	})
}
