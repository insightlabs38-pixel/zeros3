package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"math/rand"
	"testing"
)

func lr31Cached(count int) (*authCtx, []authPiece, []int64, [][]byte) {
	c := &authCtx{pieces: map[[32]byte][]byte{}}
	ps := make([]authPiece, count)
	data := make([][]byte, count)
	starts := make([]int64, count+1)
	for i := range ps {
		buf := make([]byte, 16+(i*271)%2031)
		r := rand.New(rand.NewSource(int64(310423 + i%1024)))
		r.Read(buf)
		id := sha256.Sum256(buf)
		if old, ok := c.pieces[id]; ok {
			buf = old
		} else {
			c.pieces[id] = buf
		}
		ps[i] = authPiece{SHA: id, Len: int64(len(buf))}
		starts[i+1] = starts[i] + int64(len(buf))
		data[i] = buf
	}
	return c, ps, starts, data
}

func TestLR31NativeRead(t *testing.T) {
	for _, count := range []int{0, 1, 7, 8, 9, 31, 32, 33, 257, 8192} {
		c, ps, starts, data := lr31Cached(count)
		q := newPieceSeq(c, ps)
		plain := bytes.Join(data, nil)
		h := sha256.New()
		r := rand.New(rand.NewSource(310695))
		a, b := make([]byte, 8192), make([]byte, 8192)
		for i := 0; i < 683; i++ {
			off := int(r.Int63n(int64(len(plain) + 1)))
			if i%3 == 0 {
				off = int(starts[i%len(starts)])
			}
			if i%3 == 1 && off > 0 {
				off--
			}
			width := []int{0, 1, 4096, 8192}[i%4]
			n, e := q.ReadAt(a[:width], int64(off))
			m, f := bytes.NewReader(plain).ReadAt(b[:width], int64(off))
			if width == 0 && off == len(plain) {
				f = nil
			}
			if n != m || e != f || !bytes.Equal(a[:n], b[:m]) {
				t.Fatalf("count=%d off=%d: %d %v, want %d %v", count, off, n, e, m, f)
			}
			h.Write(a[:n])
		}
		// Whole exact payload with a single ReadAt traversing all checkpoints.
		a = make([]byte, len(plain))
		if n, e := q.ReadAt(a, 0); n != len(a) || e != nil || !bytes.Equal(a, plain) {
			t.Fatalf("whole count=%d: %d %v", count, n, e)
		}
		t.Logf("LR31NATIVE n=%d ranges=%d receipt=%x whole=%x", count, 683, h.Sum(nil), sha256.Sum256(a))
	}
}

func TestLR31NativeLocate(t *testing.T) {
	for _, giant := range []int64{1 << 16, 1<<32 - 1, 1 << 32, 1<<32 + 1, 1 << 38} {
		q := newPieceSeq(nil, nil)
		if q.size != 0 {
			t.Fatal("empty size")
		}
		ps := make([]authPiece, 53)
		for i := range ps {
			ps[i].Len = int64(21 + i*31)
			if i == 21 {
				ps[i].Len = giant
			}
		}
		q = newPieceSeq(nil, ps)
		var at int64
		for i, p := range ps {
			for _, off := range []int64{at, at + 1, at + p.Len - 1} {
				n, start := lr31LocateAdapter(q, off)
				if n != i || start != at {
					t.Fatalf("span %d off=%d got %d,%d want %d,%d", giant, off, n, start, i, at)
				}
			}
			at += p.Len
		}
		if q.size != at {
			t.Fatal("size")
		}
		if n, e := q.ReadAt(make([]byte, 1), at); n != 0 || e != io.EOF {
			t.Fatalf("end %d %v", n, e)
		}
	}
}

var lr31QS *pieceSeq

func BenchmarkLR31Native(b *testing.B) {
	for _, shape := range []struct {
		name string
		n    int
	}{{"tiny", 7}, {"small", 127}, {"large", 8192}} {
		c, p, starts, _ := lr31Cached(shape.n)
		total := starts[len(p)]
		rnd := rand.New(rand.NewSource(310076))
		asks := make([]int64, 4096)
		for i := range asks {
			asks[i] = rnd.Int63n(total)
		}
		dst := make([]byte, 4096)
		b.Run(shape.name+"/random1B", func(b *testing.B) {
			q := newPieceSeq(c, p)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				n, e := q.ReadAt(dst[:1], asks[i&4095])
				if n != 1 || e != nil {
					b.Fatal(n, e)
				}
				i++
			}
		})
		b.Run(shape.name+"/fresh4KiB", func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				q := newPieceSeq(c, p)
				_, _ = q.ReadAt(dst, asks[i&4095])
				lr31QS = q
				i++
			}
		})
		b.Run(shape.name+"/cursor4KiB", func(b *testing.B) {
			q := newPieceSeq(c, p)
			b.ReportAllocs()
			var at int64
			for b.Loop() {
				_, _ = q.ReadAt(dst, at)
				at += 4096
				if at >= total {
					at = 0
				}
			}
		})
	}
}
