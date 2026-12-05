package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"slices"
	"testing"
)

func TestMA88RingFallback(t *testing.T) {
	b := make([]byte, 17000)
	x := uint32(0x98454c51)
	for i := range b {
		x ^= x << 13
		x ^= x >> 17
		x ^= x << 5
		b[i] = byte(x)
	}
	for i := 150; i+64 < len(b); i += 251 {
		copy(b[i:i+64], b[:64])
	}

	for _, window := range []int64{16384, 32768, 268435, 2 << 20} {
		for _, hint := range []int64{1, 65, 512, 8192} {
			a, c := repZSnewMatchModel(window), repZSnewMatchModelHint(window, hint)
			if a.mask != c.mask || a.hbits != c.hbits || len(c.prev) != int(hint) {
				t.Fatal("model geometry", window, hint)
			}
			view := &repZSblockView{buf: b, end: int64(len(b))}
			for q := int64(0); q < int64(len(b)); q += 13 {
				a.advance(view, q)
				c.advance(view, q)
				p1, p2 := make([]int64, 0, 64), make([]int64, 0, 64)
				a.walk(view, q, func(x int64) bool { p1 = append(p1, x); return false })
				c.walk(view, q, func(x int64) bool { p2 = append(p2, x); return false })
				if !slices.Equal(p1, p2) {
					t.Fatalf("chain mismatch win=%d hint=%d q=%d", window, hint, q)
				}
				if q > hint+13 && len(c.prev) != len(a.prev) {
					t.Fatal("incorrect hint didn't materialize all predecessor slots")
				}
			}
		}
	}
}
func TestMA88RealHint(t *testing.T) {
	for _, name := range []string{"dd_zstd.parquet", "pa_zstd_v1.parquet", "arrow-1024w-2048rg-1idx-zstd.parquet"} {
		p, w, ok := ma88Page(t, name, repPQCodecZstd)
		if !ok {
			t.Fatal("real Zstd fixture", name)
		}
		b := repPQNewCompressor(repPQCodecZstd, repPQLimits{}).zstdLimits()
		var plain, units bytes.Buffer
		ref, e := repZSParse(bytes.NewReader(p), &plain, &units, repZSOptions{repZSLimits: b})
		if e != nil {
			t.Fatal(e)
		}
		for _, hint := range []int64{1, 41, w / 2, w, 65536, 65537} {
			t.Run(fmt.Sprintf("%s/%d", name, hint), func(t *testing.T) {
				b.shortFrameHint = hint
				var q, u, out bytes.Buffer
				r, e := repZSParse(bytes.NewReader(p), &q, &u, repZSOptions{repZSLimits: b})
				if e != nil || !bytes.Equal(q.Bytes(), plain.Bytes()) || !bytes.Equal(u.Bytes(), units.Bytes()) || !bytes.Equal(r.Raw, ref.Raw) {
					t.Fatal("artifact changed", e)
				}
				if _, e = repZSReplay(&out, r.Raw, bytes.NewReader(u.Bytes()), bytes.NewReader(q.Bytes()), b); e != nil || !bytes.Equal(out.Bytes(), p) {
					t.Fatal("frame changed", e)
				}
				t.Logf("hint %s %d bytes=%d payload=%x recipe=%x", name, hint, len(p), sha256.Sum256(out.Bytes()), sha256.Sum256(r.Raw))
			})
		}
	}
}
