package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestLR51NativeShuffle(t *testing.T) {
	b := make([]byte, 1<<17)
	for i := 0; i < 65536; i++ {
		binary.LittleEndian.PutUint16(b[i*2:], uint16(i))
	}
	for _, w := range []int{2, 4, 8, 18, 144, 4096} {
		h := sha256.New()
		for off := 0; off < 16; off++ {
			for _, n := range []int{0, 1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 17, 63, 64, 65, 255, 256, 257, 511, 512, 513, 4093} {
				if off+n*w > len(b) {
					continue
				}
				in := b[off : off+n*w]
				want := repMDPlaneChunks(in, w, max(1, n))
				buf := make([]byte, len(in)+17)
				out := buf[7 : 7+len(in)]
				repMDplaneOne(out, in, w)
				if !bytes.Equal(out, want) || !bytes.Equal(buf[:7], make([]byte, 7)) || !bytes.Equal(buf[7+len(in):], make([]byte, 10)) {
					t.Fatalf("encode w=%d n=%d off=%d", w, n, off)
				}
				recovered := make([]byte, len(in)+7)
				repMDunplane(recovered[3:3+len(in)], out, w)
				if !bytes.Equal(in, recovered[3:3+len(in)]) {
					t.Fatalf("decode w=%d n=%d off=%d", w, n, off)
				}
				h.Write(out)
			}
		}
		t.Logf("shuffle w=%d hash=%x", w, h.Sum(nil))
	}
	out := make([]byte, len(b))
	repMDplaneOne(out, b, 2)
	back := make([]byte, len(b))
	repMDunplane(back, out, 2)
	if !bytes.Equal(back, b) || !bytes.Equal(out, repMDPlaneChunks(b, 2, 65536)) {
		t.Fatal("full BF16 bit domain")
	}
}

func BenchmarkLR51Shuffle(b *testing.B) {
	const m = 262144
	src, e := os.ReadFile(filepath.Join(os.Getenv("LR51_MODELS"), "oa-embedding-fit.bin"))
	if e != nil {
		b.Fatal(e)
	}
	for _, w := range []int{2, 4, 8, 18, 144} {
		for _, n := range []int{4096, m} {
			in := src[:n/w*w]
			planes := repMDPlaneChunks(in, w, len(in)/w)
			out := make([]byte, len(in))
			b.Run(fmt.Sprintf("encode-%d-%d", w, n), func(b *testing.B) {
				b.SetBytes(int64(len(in)))
				b.ReportAllocs()
				for j := 0; j < b.N; j++ {
					repMDplaneOne(out, in, w)
				}
			})
			b.Run(fmt.Sprintf("decode-%d-%d", w, n), func(b *testing.B) {
				b.SetBytes(int64(len(in)))
				b.ReportAllocs()
				for j := 0; j < b.N; j++ {
					repMDunplane(out, planes, w)
				}
			})
		}
	}
}
