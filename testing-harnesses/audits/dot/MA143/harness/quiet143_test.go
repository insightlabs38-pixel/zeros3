package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"testing"
	"time"
)

func TestMA143WarmPaired(t *testing.T) {
	if os.Getenv("ZS_MA143_QUIET") != "on" {
		t.Skip("controlled warmed pair")
	}
	for _, shape := range []struct {
		kind         string
		width, packs int
	}{
		{"serial-dict", 65536, 4}, {"verified", 65536, 4}, {"raw", 4096, 1},
	} {
		s, e := OpenStore(t.TempDir())
		mustOK(t, e)
		var batch []compactCandidate
		for i := 0; i < shape.packs; i++ {
			keys := pack142(t, s, tierWarm, 1+i*100000, 96, shape.width, nil)
			for _, key := range keys {
				batch = append(batch, compactCandidate{sum: key, size: int64(shape.width)})
			}
		}
		read := s.casRead
		with := func(sum [32]byte, h *packHandles) ([]byte, error) { return s.casReadH(sum, nil, h) }
		if shape.kind == "raw" {
			read = s.readRawCarryCandidate
			with = s.readRawCarryCandidateH
		}
		skip := func(_ compactCandidate, e error) error { return e }
		if shape.kind == "serial-dict" {
			t.Setenv("ZEROS3_MAINT_WORKERS", "1")
		}
		stage := func(mode string) (string, error) {
			if shape.kind == "serial-dict" {
				comp := newBlockCompressor(true, 12)
				var path string
				var e error
				if mode == "handle" {
					path, _, e = s.stagePackWithinH(tierWarm, batch, read, with, skip, comp, -1, nil, nil)
				} else {
					path, _, e = s.stagePackWithin(tierWarm, batch, read, skip, comp, -1, nil, nil)
				}
				return path, e
			}
			b, e := s.newPackBuilder(tierWarm, nil, len(batch))
			if e != nil {
				return "", e
			}
			defer b.Abort()
			if mode == "handle" {
				e = s.stageRecordsParallelH(b, batch, read, with, skip, nil, 2, nil)
			} else {
				e = s.stageRecordsParallel(b, batch, read, skip, nil, 2, nil)
			}
			if e != nil {
				return "", e
			}
			path, _, e := b.Finish()
			return path, e
		}
		var id string
		for _, gc := range []string{"normal", "no-gc"} {
			for pair := 0; pair < 6; pair++ {
				order := []string{"open", "handle"}
				if pair%2 != 0 {
					order[0], order[1] = order[1], order[0]
				}
				for _, mode := range order {
					runtime.GC()
					var a, bm runtime.MemStats
					runtime.ReadMemStats(&a)
					orig := debug.SetGCPercent(73)
					if gc == "no-gc" {
						debug.SetGCPercent(-1)
					}
					start := time.Now()
					out, e := stage(mode)
					micros := time.Since(start).Microseconds()
					debug.SetGCPercent(orig)
					runtime.ReadMemStats(&bm)
					mustOK(t, e)
					n := 0
					info, _, e := verifyPackFileWhile(out, func(entry packEntry, data, _ []byte) bool {
						if isPackDict(entry.codec) {
							return true
						}
						if n >= len(batch) || entry.sha != batch[n].sum || len(data) != shape.width {
							t.Fatal("ordered bytes differ", shape.kind, n)
						}
						n++
						return true
					})
					mustOK(t, e)
					if n != len(batch) {
						t.Fatal("record count", n)
					}
					if id == "" {
						id = info.id
					}
					if info.id != id {
						t.Fatal("paired outputs diverged", shape.kind, id, info.id)
					}
					mustOK(t, os.Remove(out))
					fmt.Printf("QUIET143\t%s\t%s\t%d\t%s\t%d\t%d\t%s\n", shape.kind, gc, pair, mode, micros, bm.TotalAlloc-a.TotalAlloc, id)
				}
			}
		}
		mustOK(t, s.Close())
	}
}
