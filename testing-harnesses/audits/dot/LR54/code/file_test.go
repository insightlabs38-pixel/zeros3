package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const magic = "FBL54\x01"

type frameFile struct {
	r       io.ReaderAt
	n, g, w int
	off     []uint64
}

func writeFile(path string, src []byte, w, g int, enc func([]byte) []byte) error {
	if len(src) == 0 || len(src)%w != 0 || len(src) > 1<<26 {
		return bad
	}
	count := (len(src) + g - 1) / g
	h := make([]byte, 16+8*(count+1))
	copy(h, magic)
	h[6] = byte(w)
	le.PutUint32(h[8:], uint32(g))
	le.PutUint32(h[12:], uint32(len(src)))
	f, e := os.Create(path)
	if e != nil {
		return e
	}
	defer f.Close()
	if _, e = f.Write(h); e != nil {
		return e
	}
	pos := uint64(len(h))
	for b := 0; b < count; b++ {
		le.PutUint64(h[16+8*b:], pos)
		p := enc(src[b*g : min((b+1)*g, len(src))])
		if _, e = f.Write(p); e != nil {
			return e
		}
		pos += uint64(len(p))
	}
	le.PutUint64(h[16+8*count:], pos)
	if _, e = f.WriteAt(h, 0); e != nil {
		return e
	}
	return f.Sync()
}
func readAt(r io.ReaderAt, b []byte, off int64) error {
	n, e := r.ReadAt(b, off)
	if n != len(b) {
		if e != nil {
			return e
		}
		return io.ErrUnexpectedEOF
	}
	return nil
}
func openFile(r io.ReaderAt, size int64) (frameFile, error) {
	var h [16]byte
	if e := readAt(r, h[:], 0); e != nil {
		return frameFile{}, e
	}
	if string(h[:6]) != magic || h[7] != 0 {
		return frameFile{}, bad
	}
	w, g, n := int(h[6]), int(le.Uint32(h[8:])), int(le.Uint32(h[12:]))
	if w != 4 && w != 8 || g != 4096 && g != 16384 && g != 65536 || n == 0 || n > 1<<26 || n%w != 0 {
		return frameFile{}, bad
	}
	num := (n+g-1)/g + 1
	d := make([]byte, 8*num)
	if e := readAt(r, d, 16); e != nil {
		return frameFile{}, e
	}
	t := frameFile{r, n, g, w, make([]uint64, num)}
	for i := range t.off {
		t.off[i] = binary.LittleEndian.Uint64(d[8*i:])
		if t.off[i] > uint64(size) || i == 0 && t.off[i] != uint64(16+len(d)) {
			return frameFile{}, bad
		}
		if i > 0 && (t.off[i] <= t.off[i-1] || t.off[i]-t.off[i-1] > uint64(4*g+64)) {
			return frameFile{}, bad
		}
	}
	if t.off[num-1] != uint64(size) {
		return frameFile{}, bad
	}
	return t, nil
}
func (f frameFile) rangeBytes(off, n int) ([]byte, error) {
	if off < 0 || n < 0 || off > f.n || n > f.n-off {
		return nil, bad
	}
	out := make([]byte, 0, n)
	for left := off; left < off+n; {
		b := left / f.g
		s := b * f.g
		next := min(s+f.g, off+n)
		span := f.off[b+1] - f.off[b]
		p := make([]byte, int(span))
		if e := readAt(f.r, p, int64(f.off[b])); e != nil {
			return nil, e
		}
		d, e := decode(p, f.w, min(f.g, f.n-s)/f.w)
		if e != nil {
			return nil, e
		}
		out = append(out, d[left-s:next-s]...)
		left = next
	}
	return out, nil
}

type counted struct {
	io.ReaderAt
	bytes, num int
}

func (c *counted) ReadAt(b []byte, off int64) (int, error) {
	n, e := c.ReaderAt.ReadAt(b, off)
	c.bytes += n
	c.num++
	return n, e
}
func TestFileReopenRanges(t *testing.T) {
	files := []string{"yellow24-trip_distance.f64", "green25-tolls_amount.f64", "noaa-TMAX.f64", "cloud-part-1.f32", "P-part-0.f32", "U-part-1.f32", "TC-part-0.f32", "weights-transformer.wte.weight.f32", "control.f64"}
	for _, f := range files {
		src, e := os.ReadFile("corpus/" + f)
		if e != nil {
			if os.IsNotExist(e) {
				t.Skipf("run corpus.py first: %s", f)
			}
			t.Fatal(e)
		}
		w := 8
		if filepath.Ext(f) == ".f32" {
			w = 4
		}
		for _, g := range []int{4096, 16384, 65536} {
			for _, m := range []int{deflate, shuffle, forOne, forRoutes, 9} {
				p := filepath.Join(t.TempDir(), "frames.fbl")
				var c Compressor
				if e := writeFile(p, src, w, g, func(b []byte) []byte {
					if m == 9 {
						return c.sampled(b, w)
					}
					return c.encode(b, w, m)
				}); e != nil {
					t.Fatal(e)
				}
				f0, e := os.Open(p)
				if e != nil {
					t.Fatal(e)
				}
				st, e := f0.Stat()
				if e != nil {
					t.Fatal(e)
				}
				c0 := &counted{ReaderAt: f0}
				ff, e := openFile(c0, st.Size())
				if e != nil {
					t.Fatal(e)
				}
				headers := c0.bytes
				c0.bytes, c0.num = 0, 0
				rng := rand.New(rand.NewSource(540))
				qs := [][2]int{{0, 0}, {g - 3, 128}, {len(src) - 3, 3}, {0, 4096}, {len(src), 0}}
				for range 96 {
					off := rng.Intn(len(src))
					qs = append(qs, [2]int{off, min(len(src)-off, 128)}, [2]int{off, min(len(src)-off, 4096)})
				}
				var ns []int64
				for _, q := range qs {
					if q[0]+q[1] > len(src) {
						q[0] = len(src) - q[1]
					}
					at := time.Now()
					b, e := ff.rangeBytes(q[0], q[1])
					ns = append(ns, time.Since(at).Nanoseconds())
					if e != nil || !bytes.Equal(b, src[q[0]:q[0]+q[1]]) {
						t.Fatalf("range %v %s g=%d m=%d %v", q, f, g, m, e)
					}
				}
				if e := f0.Close(); e != nil {
					t.Fatal(e)
				}
				fmt.Printf("range\t%s\t%d\t%s\t%d\t%d\t%d\t%d\t%d\t%d\n", f, g, names[m], st.Size(), headers, len(qs), c0.num, c0.bytes, percentile(ns, 50))
			}
		}
	}
}
