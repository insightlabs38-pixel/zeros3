// Owned scratch fixture; no pack file deletion or production storage.
package main

import (
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestMA599WholeRetirementProof(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	for _, n := range []int{128, 2048} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s, _ := df49LooseStore(t)
			defer s.Close()
			var batch [][]byte
			for i := range n {
				raw := b4Body(59600+i, 4096)
				_, e := s.PutObject("b", fmt.Sprintf("o%06d", i), raw, "application/octet-stream", nil)
				mustOK(t, e)
				batch = append(batch, raw)
				if len(batch) == 32 || i == n-1 {
					fb07AddRawPack(t, s, batch...)
					batch = batch[:0]
				}
			}
			if n == 2048 {
				// 64 packs with live data plus 184 unrelated and
				// then eight independently retiring packs.
				for j := range 184 {
					fb07AddRawPack(t, s, b4Body(88000+j, 1024))
				}
			}
			const trials = 8
			var inactive [trials]packInfo
			for i := range inactive {
				inactive[i], _ = fb07AddRawPack(t, s, b4Body(69600+i, 4096))
			}
			rr, rep := df49Mark(t, s, true)
			if !rr.OK() || s.graph == nil {
				t.Fatalf("no initial clean state: %s", rep.GraphMark)
			}
			if s.graph.chunks.live != n || len(s.graph.loose) != 0 {
				t.Fatalf("must have exactly %d pack-located chunks, got live=%d loose=%d", n, s.graph.chunks.live, len(s.graph.loose))
			}
			if n == 2048 && len(s.packSnap().packs) != 256 {
				t.Fatal("requires exactly 256 real packs")
			}
			df49Check(t, s, "before", rr)
			for r, v := range inactive {
				s.packMu.Lock()
				st := s.packSnap()
				selected := -1
				for i, p := range st.packs {
					if p.tier == v.tier && p.id == v.id && !st.isGone(uint32(i)) {
						selected = i
						break
					}
				}
				if selected < 0 {
					s.packMu.Unlock()
					t.Fatal("unrelated exact fixture pack is already missing")
				}
				s.packSt.Store(st.withoutPacks([]int32{int32(selected)}))
				s.packMu.Unlock()
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				p, w := ma483CPU(t), time.Now()
				rr, rep = df49Mark(t, s, true)
				cpu, wall := ma483CPU(t)-p, time.Since(w)
				runtime.ReadMemStats(&b)
				if !rr.OK() || rep.GraphMark != "delta" || rep.GraphChecks != n || rr.CurrentRootCount != n {
					t.Fatalf("required full proof shape not exercised: objects=%d checks=%d mode=%s", rr.CurrentRootCount, rep.GraphChecks, rep.GraphMark)
				}
				t.Logf("MA599 objects=%d cycle=%d exactChecks=%d graphReads=%d cpuNS=%d wallNS=%d allocB=%d allocs=%d", n, r, rep.GraphChecks, rep.GraphReads, cpu.Nanoseconds(), wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
			df49Check(t, s, "after", rr)
		})
	}
}
