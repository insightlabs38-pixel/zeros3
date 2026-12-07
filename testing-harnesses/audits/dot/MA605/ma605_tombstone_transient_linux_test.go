package main

import (
	"fmt"
	"testing"
)

func TestMA605FullProofWithTransientOrDeadRows(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	for _, phase := range []string{"transient", "tombstone"} {
		t.Run(phase, func(t *testing.T) {
			s, _ := df49LooseStore(t)
			defer s.Close()
			var values [][]byte
			for i := range 32 {
				b := b4Body(60500+i, 4096)
				_, e := s.PutObject("b", fmt.Sprintf("p%02d", i), b, "application/octet-stream", nil)
				mustOK(t, e)
				values = append(values, b)
			}
			fb07AddRawPack(t, s, values...)
			retire, _ := fb07AddRawPack(t, s, b4Body(61000, 1024))
			rr, rep := df49Mark(t, s, true)
			if !rr.OK() || s.graph == nil || len(s.graph.loose) != 0 {
				t.Fatalf("expected a genuinely packed initial graph: %s", rep.GraphMark)
			}
			if phase == "tombstone" {
				mustOK(t, s.DeleteObject("b", "p00"))
				zero := 0
				p, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
				mustOK(t, e)
				mustOK(t, s.ApplyHistoryPrune(&p))
				rr, rep = df49Mark(t, s, true)
				if !rr.OK() || rep.GraphMark != "delta" || s.graph.chunks.live != 31 || len(s.graph.chunks.keys) != 32 {
					t.Fatalf("fixture did not preserve one genuine dead row: %s", rep.GraphMark)
				}
			}
			// Use the same immutable locator retirement operation as maintenance.
			s.packMu.Lock()
			st := s.packSnap()
			idx := -1
			for i, p := range st.packs {
				if p.id == retire.id && p.tier == retire.tier {
					idx = i
					break
				}
			}
			if idx < 0 {
				s.packMu.Unlock()
				t.Fatal("expected the independent test pack")
			}
			s.packSt.Store(st.withoutPacks([]int32{int32(idx)}))
			s.packMu.Unlock()
			if phase == "transient" {
				rr, rep = df49MarkDuring(t, s, true, func() {
					_, e := s.PutObject("b", "transient", b4Body(71000, 4096), "application/octet-stream", nil)
					mustOK(t, e)
				})
				if !rr.OK() || rep.GraphMark != "delta" || rr.JournalRootCount == 0 || rep.GraphChecks != 33 {
					t.Fatalf("mandatory plus transient checks differed: %s/%d/%d", rep.GraphMark, rr.JournalRootCount, rep.GraphChecks)
				}
				found, _ := df49Sets(rr)
				for d, n := range df48Oracle(t, s) {
					if found[d] != n {
						t.Fatal("exact transient closure missing")
					}
				}
			} else {
				rr, rep = df49Mark(t, s, true)
				if !rr.OK() || rep.GraphMark != "delta" || rep.GraphChecks != 31 {
					t.Fatalf("dead rows should not enter the required proof: %s/%d", rep.GraphMark, rep.GraphChecks)
				}
			}
			rr, rep = df49Mark(t, s, true)
			if !rr.OK() || rep.GraphMark != "delta" {
				t.Fatal("proof did not settle")
			}
			df49Check(t, s, "after-full-fallback", rr)
		})
	}
}
