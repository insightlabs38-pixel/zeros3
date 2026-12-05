package main

import (
	"bytes"
	"crypto/sha256"
	"math/rand"
	"testing"
)

// Unseen multi-base mix: the dictionary writer may never carry over state
// from a different dictionary. Compare complete emitted envelope digests.
func TestMA43MultiBaseHoldout(t *testing.T) {
	r := rand.New(rand.NewSource(431209))
	aa, bb := make([]byte, 512<<10), make([]byte, (256<<10)+9)
	r.Read(aa)
	r.Read(bb)
	q := ma43Input{s: []xdSrc{{sha256.Sum256(aa), aa}, {sha256.Sum256(bb), bb}}}
	for at := 0; at < 128; at++ {
		bi := at % 2
		src := q.s[bi].data
		off := (at * 7261) % (len(src) - 8192)
		q.ops = append(q.ops, xdOp{base: bi, off: int64(off), n: 4096, tpos: int64(len(q.t))})
		q.t = append(q.t, src[off:off+4096]...)
		lit := append([]byte(nil), src[off+4096:off+8192]...)
		for j := range 7 {
			lit[(j*157+at*181)%len(lit)] ^= 0x41
		}
		q.ops = append(q.ops, xdOp{base: -1, n: int64(len(lit)), lit: lit, tpos: int64(len(q.t))})
		q.t = append(q.t, lit...)
	}
	sum := sha256.Sum256(q.t)
	for _, mode := range []string{"off", "residual", "dict", "window", "alternate"} {
		b, refs, e := xdEncodeOpsPol(q.s, q.ops, q.t, sum, ma43Options(mode))
		if e != nil || len(refs) != 2 {
			t.Fatalf("encode %s: %v refs=%d", mode, e, len(refs))
		}
		h, out, e := ma43Reconstruct(b, q)
		if e != nil || h.sha != sum || !bytes.Equal(out, q.t) {
			t.Fatalf("wire proof %s: %v", mode, e)
		}
		t.Logf("MA43HOLD %s bytes=%d frames=%d wire=%x", mode, len(b), len(h.frames), sha256.Sum256(b))
	}
}
