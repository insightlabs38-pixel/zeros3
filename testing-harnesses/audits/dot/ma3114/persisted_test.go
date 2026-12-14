package main

import (
	"fmt"
	"testing"
)

func TestMA3114ExactHistoryRootReports(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	df49Verify(t)
	want := map[int][3]int{32: {65, 50, 35}, 256: {513, 386, 259}, 768: {1537, 1154, 771}}
	exact, small, wide := 0, 0, 0
	for _, width := range []int{32, 256, 768} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s, _ := df48Store(t)
			defer s.Close()
			put := func(key string, id int) {
				_, e := s.PutObject("b", key, b4Body(id, 530+id%37), "application/octet-stream", nil)
				mustOK(t, e)
			}
			for i := 0; i < width; i++ {
				put("hot", i)
			}
			for i := 0; i < 24; i++ {
				put(fmt.Sprintf("other/%d", i), 1000+i)
			}
			mustOK(t, s.nsConsolidate(true))
			df49Mark(t, s, true)
			if _, r := df49Mark(t, s, true); r.GraphMark != "delta" {
				t.Fatal("mark did not warm into delta", r.GraphMark)
			}
			for ix := 0; ix < 3; ix++ {
				put("hot", 2000+ix)
				if ix == 1 {
					keep := max(1, width/2)
					p, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
					mustOK(t, e)
					mustOK(t, s.ApplyHistoryPrune(&p))
				}
				mustOK(t, s.nsConsolidate(true))
				s.mu.Lock()
				row, ok, e := s.ns.hist.get(nsKey("b", "hot"))
				s.mu.Unlock()
				if e != nil || !ok {
					t.Fatal("missing persisted control row", e)
				}
				if len(row) < 4<<10 {
					small++
				} else {
					wide++
				}
				rr, r := df49Mark(t, s, true)
				if r.GraphMark != "delta" || r.GraphRoots != want[width][ix] {
					t.Fatalf("root report changed width=%d stage=%d mode=%q roots=%d", width, ix, r.GraphMark, r.GraphRoots)
				}
				df49Check(t, s, "real persisted history generation", rr)
				exact++
			}
		})
	}
	if small == 0 || wide == 0 {
		t.Fatal("need both sides of the streaming threshold", small, wide)
	}
	t.Logf("MA3114 exact persisted mark reports=%d small=%d wide=%d", exact, small, wide)
}
