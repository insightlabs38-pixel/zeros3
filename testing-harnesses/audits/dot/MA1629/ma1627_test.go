package main

import (
	"fmt"
	"reflect"
	"runtime"
	"testing"
)

func TestMA1627IntegratedPrune(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	const keys = 256
	body := [][]byte{b4Body(1031, 24<<10), b4Body(1032, 24<<10), b4Body(1033, 24<<10)}
	for i := range keys {
		key := fmt.Sprintf("archive/%04d/release", i)
		for _, b := range body {
			_, e = s.PutObject("b", key, b, "application/octet-stream", nil)
			mustOK(t, e)
		}
	}
	mustOK(t, s.nsConsolidate(true))
	mustOK(t, s.Close())
	s, e = OpenStore(dir)
	mustOK(t, e)
	// Keep a concurrent-generation overlay present in both planner arms.
	_, e = s.PutObject("b", "archive/0000/release", body[2], "application/octet-stream", nil)
	mustOK(t, e)
	var selected HistoryPruneResult
	for _, keep := range []int{1, 10} {
		opt := historyPruneOptions{Bucket: "b", Prefix: "archive/", KeepLast: &keep}
		for round := range 7 {
			order := [2]string{"legacy", "ordered"}
			if round&1 != 0 {
				order[0], order[1] = order[1], order[0]
			}
			got := map[string]HistoryPruneResult{}
			for _, arm := range order {
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				c := ma1624CPU(t)
				var out HistoryPruneResult
				if arm == "legacy" {
					out, e = s.ma1298ReferencePlan(opt)
				} else {
					out, e = s.PlanHistoryPrune(opt)
				}
				n := ma1624CPU(t) - c
				runtime.ReadMemStats(&b)
				mustOK(t, e)
				got[arm] = out
				t.Logf("MA1627 plan keep=%d round=%d arm=%s selected=%d bytes=%d count=%d cpu_ns=%d", keep, round, arm, len(out.Versions), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, n)
			}
			if !reflect.DeepEqual(got["legacy"], got["ordered"]) {
				t.Fatal("prune plan differs")
			}
			if keep == 1 {
				selected = got["ordered"]
			}
		}
	}
	mustOK(t, s.ApplyHistoryPrune(&selected))
	mustOK(t, s.Close())
	s, e = OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	for _, i := range []int{3, 41, 201} {
		key := fmt.Sprintf("archive/%04d/release", i)
		old, cur, e := s.ListVersions("b", key)
		mustOK(t, e)
		if len(old) != 1 || cur == nil {
			t.Fatal("wrong retained history", i)
		}
		ma1625Verify(t, s, key, body[2])
		_, _, e = s.RestoreObjectVersion("b", key, old[0].versionID)
		mustOK(t, e)
		ma1625Verify(t, s, key, body[1])
	}
}
