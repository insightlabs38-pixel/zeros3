package main

import (
	"bytes"
	"testing"
)

func TestMA2070DictionaryViewShape(t *testing.T) {
	c := &authCtx{}
	// Represents already verified, immutable cache content; the signed store
	// test separately takes the real fetch and integrity paths.
	cache := bytes.Repeat([]byte("district"), 8192)
	pin := &authPinBody{c: c, rec: &authRecord{Size: int64(len(cache)) * 2},
		q: &pieceSeq{c: c, pieces: []authPiece{{Len: int64(len(cache))}, {Len: int64(len(cache))}}, offs: []int64{0, int64(len(cache))}, size: int64(len(cache)) * 2, lastI: 0, last: cache}}
	d := &authDeltaBody{c: c, rec: &authRecord{}, bases: []authBody{pin}}
	seg := []xdDictSeg{{0, 16380, 32768}}
	got, e := d.dict(seg)
	if e != nil || !bytes.Equal(got, cache[16380:49148]) || &got[0] != &cache[16380] || cap(got) != len(got) {
		t.Fatal("verified view shape", e)
	}
	if c.st.dicts.Load() != 1 || c.st.dictBytes.Load() != 32768 {
		t.Fatal("same successful dictionary counters required")
	}
	if _, ok, e := pin.dictionaryView(int64(len(cache))-4, 8); ok || e != nil {
		t.Fatal("cross-piece request must use existing safe copy path", e)
	}
	if _, ok, e := pin.dictionaryView(-1, 8); ok || e != nil {
		t.Fatal("bad range out of scope", e)
	}
	var kinds []byte
	c.trace = func(k byte, _ [32]byte, _ int64, _ int64) { kinds = append(kinds, k) }
	if view, ok, e := pin.dictionaryView(16380, 32768); ok || view != nil || e != nil {
		t.Fatal("traced sample must use stock copy and trace order", e)
	}
	if got, e := d.dict(seg); e != nil || !bytes.Equal(got, cache[16380:49148]) || &got[0] == &cache[16380] || !bytes.Equal(kinds, []byte{'i', 'd'}) {
		t.Fatal("preserve the observed trace order", kinds, e)
	}
	c.trace = nil

	for _, copies := range []bool{false, true} {
		b := testing.AllocsPerRun(250, func() {
			if copies {
				dst := make([]byte, 32768)
				n, e := pin.ReadAt(dst, 16380)
				if e != nil || n != 32768 || cap(dst) < len(dst) {
					panic("copy path")
				}
				// Published bundle returns this allocated slice to the decoder.
				ma2070Observe = dst
			} else {
				view, e := d.dict(seg)
				if e != nil || len(view) != 32768 {
					panic("borrow path")
				}
				ma2070Observe = view
			}
		})
		t.Logf("MA2070 row copies=%t allocs=%.2f", copies, b)
	}
}

var ma2070Observe []byte
