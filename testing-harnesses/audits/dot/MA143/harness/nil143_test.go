package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"testing"
	"time"
)

func TestMA143NilReaderPaired(t *testing.T) {
	if os.Getenv("ZS_MA143_NIL") != "on" {
		t.Skip("paired no-handle overhead control")
	}
	for _, shape := range []struct{ n, width int }{{1537, 256}, {195, 65536}} {
		s, e := OpenStore(t.TempDir())
		mustOK(t, e)
		f := stagedFixture139{n: shape.width, shape: "compress"}
		batch, ids := f.batch(shape.n)
		read := func(sum [32]byte) ([]byte, error) { return f.row(ids[sum]), nil }
		skip := func(_ compactCandidate, e error) error { return e }
		var wantBody [32]byte
		for _, gc := range []string{"normal", "no-gc"} {
			for i := 0; i < 12; i++ {
				order := []string{"legacy", "current"}
				if i%2 != 0 {
					order[0], order[1] = order[1], order[0]
				}
				for _, mode := range order {
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					old := debug.SetGCPercent(73)
					if gc == "no-gc" {
						debug.SetGCPercent(-1)
					}
					begin := time.Now()
					b, e := s.newPackBuilder(tierHot, nil, len(batch))
					mustOK(t, e)
					if mode == "legacy" {
						e = s.stageLegacy143(b, batch, read, skip, nil, 2, nil)
					} else {
						e = s.stageRecordsParallel(b, batch, read, skip, nil, 2, nil)
					}
					mustOK(t, e)
					p, rows, e := b.Finish()
					dur := time.Since(begin)
					debug.SetGCPercent(old)
					runtime.ReadMemStats(&after)
					mustOK(t, e)
					if wantBody == ([32]byte{}) {
						wantBody = b.sum
					}
					if len(rows) != len(batch) || b.sum != wantBody {
						t.Fatal("default pack changed", mode, len(rows))
					}
					mustOK(t, os.Remove(p))
					fmt.Printf("NIL143\t%d\t%s\t%d\t%s\t%d\t%d\n", shape.width, gc, i, mode, dur.Microseconds(), after.TotalAlloc-before.TotalAlloc)
				}
			}
		}
		mustOK(t, s.Close())
	}
}
