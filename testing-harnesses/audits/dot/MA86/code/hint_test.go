package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"
)

func TestMA86HintProof(t *testing.T) {
	p := ma86ZstdBlock(t)
	n, k := binary.Uvarint(p)
	frame := p[k:]
	lim := repSSzstdLimits(repStructuredSSTLimits())
	var plain, code bytes.Buffer
	expected, e := repZSParse(bytes.NewReader(frame), &plain, &code, repZSOptions{repZSLimits: lim})
	if e != nil {
		t.Fatal(e)
	}
	for _, hint := range []int64{0, 1, 97, int64(n) / 2, int64(n), 65536, 65537} {
		t.Run(fmt.Sprint(hint), func(t *testing.T) {
			bound := lim
			bound.shortFrameHint = hint
			var out, units, back bytes.Buffer
			next, e := repZSParse(bytes.NewReader(frame), &out, &units, repZSOptions{repZSLimits: bound})
			if e != nil || !bytes.Equal(out.Bytes(), plain.Bytes()) || !bytes.Equal(units.Bytes(), code.Bytes()) || !bytes.Equal(next.Raw, expected.Raw) {
				t.Fatalf("different exact recipe or plaintext: %v", e)
			}
			if _, e = repZSReplay(&back, next.Raw, bytes.NewReader(units.Bytes()), bytes.NewReader(out.Bytes()), bound); e != nil || !bytes.Equal(back.Bytes(), frame) {
				t.Fatalf("different compressed frame: %v", e)
			}
			t.Logf("hint=%d decoded=%d compressed=%x recipe=%x units=%x", hint, out.Len(), sha256.Sum256(back.Bytes()), sha256.Sum256(next.Raw), sha256.Sum256(units.Bytes()))
		})
	}
}
func TestMA86MatchHintFallback(t *testing.T) {
	const win = 2 << 20
	body := bytes.Repeat([]byte("local-prefix-native-bounded-frame-content/"), 321)
	ordinary, small := repZSnewMatchModel(win), repZSnewMatchModelHint(win, 43)
	if small.smallHeads == nil || small.mask != ordinary.mask || small.hbits != ordinary.hbits {
		t.Fatal("different model geometry")
	}
	view := &repZSblockView{buf: body, end: int64(len(body))}
	for q := int64(0); q < int64(len(body)); q += 9 {
		ordinary.advance(view, q)
		small.advance(view, q)
		var a, b []int64
		ordinary.walk(view, q, func(x int64) bool { a = append(a, x); return false })
		small.walk(view, q, func(x int64) bool { b = append(b, x); return false })
		if fmt.Sprint(a) != fmt.Sprint(b) {
			t.Fatalf("position %d chain %v != %v", q, a, b)
		}
		if q > 80 && small.smallHeads != nil {
			t.Fatal("longer input did not restore dense storage")
		}
	}
}
