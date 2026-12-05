package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"math/rand"
	"testing"
)

func ma44PieceFixture() (*pieceSeq, []byte) {
	c := &authCtx{pieces: map[[32]byte][]byte{}}
	var p []authPiece
	var full []byte
	r := rand.New(rand.NewSource(440217))
	for i := 0; i < 257; i++ {
		raw := make([]byte, 4096+(i*271)%16384)
		r.Read(raw)
		id := sha256.Sum256(raw)
		c.pieces[id] = raw
		full = append(full, raw...)
		p = append(p, authPiece{id, int64(len(raw))})
	}
	return newPieceSeq(c, p), full
}
func TestMA44PieceCursor(t *testing.T) {
	q, plain := ma44PieceFixture()
	r := rand.New(rand.NewSource(44041))
	h := sha256.New()
	for i := 0; i < 600; i++ {
		at := r.Intn(len(plain) + 1)
		if i%4 == 0 {
			at = int(q.offs[i%len(q.offs)])
		}
		width := []int{0, 1, 4096, 65536, 2 << 20}[i%5]
		a, b := make([]byte, width), make([]byte, width)
		x, e := q.ReadAt(a, int64(at))
		y, f := bytes.NewReader(plain).ReadAt(b, int64(at))
		if width == 0 && at == len(plain) && f == io.EOF {
			f = nil
		}
		if x != y || e != f || !bytes.Equal(a[:x], b[:y]) {
			t.Fatalf("%d %+v %v vs %+v %v", i, x, e, y, f)
		}
		h.Write(a[:x])
	}
	t.Logf("MA44PIECE ranges=600 wire=%x", h.Sum(nil))
}
func BenchmarkMA44PieceCursor(b *testing.B) {
	q, plain := ma44PieceFixture()
	dst := make([]byte, len(plain))
	b.Run("whole-hot", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(dst)))
		for b.Loop() {
			if n, e := q.ReadAt(dst, 0); e != nil || n != len(dst) {
				b.Fatalf("read %d %v", n, e)
			}
		}
	})
	b.Run("nearby-4KiB", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(4096)
		at := 0
		for b.Loop() {
			if n, e := q.ReadAt(dst[:4096], int64(at)); e != nil || n != 4096 {
				b.Fatalf("read %d %v", n, e)
			}
			at = (at + 4096) % (len(plain) - 4096)
		}
	})
}
