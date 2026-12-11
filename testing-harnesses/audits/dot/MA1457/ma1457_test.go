package main

import (
	"bytes"
	"compress/flate"
	"io"
	"runtime"
	"testing"
	"time"
)

func TestMA1457DeflatePoolDestination(t *testing.T) {
	for _, level := range []int{0, 1, 3, 6, 9} {
		for i, n := range []int{0, 1, 29, 512, 4096, 8192, 65536, 262144} {
			for j := 0; j < 4; j++ {
				b := b4Body(1722+i+j*19, n)
				if j%2 != 0 {
					b = df72Text(i+j*19, n)
				}
				a := xdDeflate(b, level)
				out := ma1457Deflate(b, level)
				if !bytes.Equal(a, out) || xdDeflateLen(b, level) != len(out) || ma1457CountIndirect(b, level) != len(out) || ma1457CountInline(b, level) != len(out) || ma1457CountPinnedReset(b, level) != len(out) {
					t.Fatal("stream or count mismatch", n, level)
				}
				z := flate.NewReader(bytes.NewReader(out))
				d, e := io.ReadAll(z)
				mustOK(t, e)
				mustOK(t, z.Close())
				if !bytes.Equal(d, b) {
					t.Fatal("restore mismatch")
				}
			}
		}
	}
	if testing.Short() {
		return
	}
	fns := []func([]byte, int) int{xdDeflateLen, ma1457CountIndirect, ma1457CountInline, ma1457CountPinnedReset}
	for _, g := range []struct {
		name string
		data []byte
		reps int
	}{
		{"tiny", df72Text(111, 180), 300},
		{"record4k", df72Text(112, 4096), 180},
		{"record16k", df72Text(113, 16384), 90},
		{"text64k", df72Text(114, 65536), 40},
		{"noise64k", b4Body(115, 65536), 30},
		{"large", df72Text(116, 262144), 12},
	} {
		level := packPriceLevel
		want := xdDeflateLen(g.data, level)
		// Warm all arms before rotating the timed order.
		for _, f := range fns {
			if f(g.data, level) != want {
				t.Fatal("warm mismatch")
			}
		}
		for p := 0; p < 7; p++ {
			for j := 0; j < 4; j++ {
				a := (p + j) % 4
				f := fns[a]
				var pre, post runtime.MemStats
				runtime.ReadMemStats(&pre)
				start := time.Now()
				for range g.reps {
					if f(g.data, level) != want {
						t.Fatal("timed length mismatch")
					}
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&post)
				t.Logf("MA1457 timed cohort=%s pair=%d arm=%d ns=%d alloc=%d count=%d", g.name, p, a, elapsed.Nanoseconds()/int64(g.reps), (post.TotalAlloc-pre.TotalAlloc)/uint64(g.reps), (post.Mallocs-pre.Mallocs)/uint64(g.reps))
			}
		}
	}
}
