package main

import (
	"fmt"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func TestMA591ActualPackedGraphRefresh(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	for _, n := range []int{0, 32, 256} {
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			s, _ := df49LooseStore(t)
			defer s.Close()
			for i := range 48 {
				body := b4Body(59100+i, 8192)
				_, e := s.PutObject("b", fmt.Sprintf("k%03d", i), body, "application/octet-stream", nil)
				mustOK(t, e)
				if n > 0 && i < min(n, 48) {
					fb07AddRawPack(t, s, body)
				}
			}
			var victim packInfo
			for i := min(n, 48); i < n; i++ {
				p, _ := fb07AddRawPack(t, s, b4Body(60100+i, 4096))
				victim = p
			}
			rr, rep := df49Mark(t, s, true)
			if !rr.OK() || s.graph == nil {
				t.Fatalf("native graph was not admitted: %s", rep.GraphMark)
			}
			df49Check(t, s, "initial", rr)
			if got := len(s.packSnap().packs); got != n {
				t.Fatalf("fixture packs: want=%d got=%d", n, got)
			}
			for _, mode := range []string{"steady", "append", "retired"} {
				if mode == "append" {
					fb07AddRawPack(t, s, b4Body(61000, 4096))
				}
				if mode == "retired" {
					if n < 256 {
						continue
					}
					s.packMu.Lock()
					st := s.packSnap()
					idx := -1
					for j, p := range st.packs {
						if p.id == victim.id && p.tier == victim.tier {
							idx = j
							break
						}
					}
					if idx < 0 {
						s.packMu.Unlock()
						t.Fatal("fixture could not identify unrelated verified pack")
					}
					// Same immutable snapshot operation as online retirement, only on
					// a scratch pack with no live namespace. Keep the file on disk.
					s.packSt.Store(st.withoutPacks([]int32{int32(idx)}))
					s.packMu.Unlock()
				}
				rr, rep = df49Mark(t, s, true)
				if !rr.OK() || rep.GraphMark != "delta" {
					t.Fatalf("%s phase did not use native delta: %s", mode, rep.GraphMark)
				}
				if mode == "retired" && rep.GraphChecks < 48 {
					t.Fatalf("live closure was not revisited after retirement: %d", rep.GraphChecks)
				}
				df49Check(t, s, mode, rr)
				for cycle := range 6 {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					p, w := ma483CPU(t), time.Now()
					var graphChecks, graphReads int
					const k = 16
					for j := range k {
						rr, rep = df49Mark(t, s, true)
						if !rr.OK() || rep.GraphMark != "delta" || rr.CurrentRootCount != 48 {
							t.Fatalf("%s timed mark %d invalid: %s objects=%d", mode, j, rep.GraphMark, rr.CurrentRootCount)
						}
						graphChecks += rep.GraphChecks
						graphReads += rep.GraphReads
					}
					cpu, wall := ma483CPU(t)-p, time.Since(w)
					runtime.ReadMemStats(&b)
					t.Logf("MA591 n=%d phase=%s builds=%d objects=%d checks=%d reads=%d cpuNS=%d wallNS=%d allocB=%d allocs=%d cycle=%d", n, mode, k, rr.CurrentRootCount, graphChecks, graphReads, cpu.Nanoseconds()/k, wall.Nanoseconds()/k, (b.TotalAlloc-a.TotalAlloc)/k, (b.Mallocs-a.Mallocs)/k, cycle)
				}
				df49Check(t, s, mode+"/end", rr)
			}
		})
	}
}
