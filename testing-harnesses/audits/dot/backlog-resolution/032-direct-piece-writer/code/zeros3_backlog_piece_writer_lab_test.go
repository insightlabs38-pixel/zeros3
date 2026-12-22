//go:build backloglab

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogPieceWriterWidths(t *testing.T) {
	const length = 8 << 20
	data := make([]byte, length)
	r := rand.New(rand.NewPCG(123, 147))
	for i := range data {
		data[i] = byte(r.Uint32())
	}
	for _, mode := range []string{"cas", "sink"} {
		for _, shape := range []string{"aligned", "fragmented", "units"} {
			t.Run(mode+"/"+shape, func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				var last []authPiece
				for _, phase := range []string{"first", "repeat"} {
					var w *authPieceWriter
					runtime.GC()
					var pre, post runtime.MemStats
					runtime.ReadMemStats(&pre)
					start := time.Now()
					if mode == "cas" {
						w = s.newAuthPieceWriter()
					} else {
						w = s.newAuthPieceWriterFor(length)
					}
					for off := 0; off < len(data); {
						width := xdPieceSize * 4
						switch shape {
						case "fragmented":
							width = 1777
						case "units":
							width = 3000 + (off % (xdPieceSize * 3))
							w.align(int64(min(width, len(data)-off)))
						}
						end := min(off+width, len(data))
						n, e := w.Write(data[off:end])
						if e != nil || n != end-off {
							t.Fatalf("write: %d %v", n, e)
						}
						off = end
					}
					ps, e := w.finish()
					elapsed := time.Since(start)
					runtime.ReadMemStats(&post)
					if e != nil {
						t.Fatal(e)
					}
					if last != nil && !slices.Equal(last, ps) {
						t.Fatal("piece identity changed")
					}
					last = slices.Clone(ps)
					var off int
					h := sha256.New()
					for _, p := range ps {
						raw, e := s.casRead(p.SHA)
						if e != nil || len(raw) != int(p.Len) || !bytes.Equal(raw, data[off:off+len(raw)]) {
							t.Fatalf("readback: %v", e)
						}
						off += len(raw)
						h.Write(p.SHA[:])
						fmt.Fprintf(h, ":%d;", p.Len)
					}
					if off != len(data) {
						t.Fatal("length")
					}
					t.Logf("mode=%s shape=%s phase=%s pieces=%d elapsed=%v allocated=%d mallocs=%d digest=%x", mode, shape, phase, len(ps), elapsed, post.TotalAlloc-pre.TotalAlloc, post.Mallocs-pre.Mallocs, h.Sum(nil))
					w.abort()
				}
			})
		}
	}
}
