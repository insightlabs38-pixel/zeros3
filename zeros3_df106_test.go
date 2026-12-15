package main

import (
	"testing"
)

// TestDF106FrameOpsSizedExactly: every frame the encoder writes, in every mode, decodes into an operation slice
// allocated once at exactly its length (xdCountOps agrees with the decoder), and truncating the payload still fails.
func TestDF106FrameOpsSizedExactly(t *testing.T) {
	modes := map[byte]int{}
	for _, c := range df81Cases() {
		ops := df16Match(t, c.bases, c.target)
		sum := sha256Sum(c.target)
		for on, o := range df81Opts() {
			blob, _, err := xdEncodeOpsPol(df16Srcs(c.bases), ops, c.target, sum, o)
			mustOKTB(t, err)
			h, _, err := xdParseHeader(blob)
			mustOKTB(t, err)
			hb := df16HeaderBases(t, blob, c.bases)
			dict := func(segs []xdDictSeg) ([]byte, error) {
				var d []byte
				for _, s := range segs {
					d = append(d, hb[s.base][s.off:s.off+s.n]...)
				}
				return d, nil
			}
			for i, f := range h.frames {
				modes[f.mode]++
				p := blob[f.poff : f.poff+f.plen]
				got, err := xdDecodeFrameWith(&h, i, p, dict)
				mustOKTB(t, err)
				if cap(got) != len(got) || len(got) == 0 {
					t.Fatalf("%s/%s frame %d (mode %d): %d operations in a slice of %d", c.name, on, i, f.mode, len(got), cap(got))
				}
				if f.mode&(xdModeDeflate|xdModeLZRC) == 0 && f.plen > 1 {
					h2 := h
					h2.frames = append([]xdFrame(nil), h.frames...)
					h2.frames[i].plen--
					if _, err := xdDecodeFrameWith(&h2, i, p[:len(p)-1], dict); err == nil {
						t.Fatalf("%s/%s frame %d: a truncated program decoded", c.name, on, i)
					}
				}
			}
		}
	}
	if len(modes) < 3 {
		t.Fatalf("frame modes exercised: %v", modes)
	}
}

func TestDF106CountOpsMalformed(t *testing.T) {
	for _, c := range []struct {
		prog  []byte
		split bool
		want  int
	}{
		{nil, false, 0},
		{[]byte{0, 2, 'a', 'b'}, false, 1},
		{[]byte{0, 5, 'a'}, false, 0},             // literal past the end
		{[]byte{1, 0, 3, 4, 0, 1, 'x'}, false, 2}, // copy, literal
		{[]byte{1, 0, 3}, false, 0},               // truncated copy
		{[]byte{0, 7, 0, 3}, true, 2},             // split literals take no inline bytes
		{[]byte{0, 0x80}, false, 0},               // truncated varint
	} {
		if got := xdCountOps(c.prog, c.split); got != c.want {
			t.Fatalf("xdCountOps(%v, %v) = %d, want %d", c.prog, c.split, got, c.want)
		}
	}
}
