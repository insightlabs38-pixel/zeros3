package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand"
	"testing"
)

func ma45WindowFixture(n int) (*authWinBody, []byte, int64) {
	const size = 32768
	ran := rand.New(rand.NewSource(4521))
	raw := make([]byte, 3*size)
	ran.Read(raw)
	rec := &authRecord{SHA: sha256.Sum256(raw), Size: int64(n * size), Gen: 41}
	w := &dwDcoreWRecord{frames: make([]dwDcore_frameRec, n), tstart: make([]int64, n)}
	for i := range w.frames {
		w.tstart[i] = int64(i * size)
		w.frames[i].tlen = size
	}
	a := int64(size * (n - 3))
	wcache := newAuthWinCache(4 * size)
	// A second and third already verified window lets the test cross allocation,
	// copy and cache routing boundaries without doing unrelated decompression.
	for i := 1; i <= 2; i++ {
		off := a + int64(i*size)
		wcache.load(authWinKey{rec.SHA, rec.Gen, off}, func() ([]byte, error) { return raw[i*size : (i+1)*size], nil })
	}
	b := &authWinBody{c: &authCtx{}, rec: rec, wr: w, off: a, win: raw[:size], wc: wcache}
	// Keep all three known windows in the shared cache for nonmonotonic tests.
	wcache.load(authWinKey{rec.SHA, rec.Gen, a}, func() ([]byte, error) { return raw[:size], nil })
	return b, raw, a
}
func TestMA45WindowCursor(t *testing.T) {
	for _, n := range []int{3, 33, 2048} {
		c, plain, a := ma45WindowFixture(n)
		var total int
		r := rand.New(rand.NewSource(45073))
		h := sha256.New()
		for i := 0; i < 870; i++ {
			off := r.Intn(len(plain) + 1)
			if i%5 == 0 {
				off = ((i/5)%3+1)*32768 - 3
			}
			width := []int{0, 1, 4096, 65536}[i%4]
			got := make([]byte, width)
			n, e := c.ReadAt(got, a+int64(off))
			want := plain[off:min(len(plain), off+width)]
			var expected error
			if len(want) < width {
				expected = io.EOF
			}
			if n != len(want) || !bytes.Equal(got[:n], want) || e != expected {
				t.Fatalf("off=%d n=%d got=%d expected=%d error=%v", off, width, n, len(want), e)
			}
			h.Write(got[:n])
			total += n
		}
		t.Logf("MA45CURSOR frames=%d checks=870 produced=%d sha=%x", n, total, h.Sum(nil))
	}
}
func BenchmarkMA45WindowCursor(b *testing.B) {
	for _, n := range []int{3, 33, 2048} {
		for _, width := range []int{1, 4096, 65536} {
			b.Run(fmt.Sprintf("%d/%d", n, width), func(b *testing.B) {
				c, p, a := ma45WindowFixture(n)
				dst := make([]byte, width)
				i := 0
				b.ReportAllocs()
				for b.Loop() {
					// 1B/4KiB remain within one frame; 64KiB steps across windows.
					at := (i * 2783) % (len(p) - width + 1)
					if width <= 4096 {
						at = (i * 2783) % (32768 - width + 1)
					}
					n, e := c.ReadAt(dst, a+int64(at))
					if n != width || e != nil {
						b.Fatal(n, e)
					}
					i++
				}
			})
		}
	}
}
