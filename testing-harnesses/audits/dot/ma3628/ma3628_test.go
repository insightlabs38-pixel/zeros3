package main

import (
	"fmt"
	"testing"
)

func TestMA3628NativeForgetPlan(t *testing.T) {
	probe := &Store{}
	a, b, c := [32]byte{1}, [32]byte{2}, [32]byte{3}
	row := &reachManifest{loaded: true, ok: true}
	initial := &markMemo{m: map[[32]byte]*reachManifest{a: row, b: row}, bytes: 2 * markMemoCost(row)}
	probe.markMemo.Store(initial)
	probe.markMemoForgetPlan([]historyPruneVersion{{manSHA: c}})
	if probe.markMemo.Load() != initial {
		t.Fatal("unrelated prune should preserve memo identity")
	}
	probe.markMemoForgetPlan([]historyPruneVersion{{manSHA: c}, {manSHA: b}, {manSHA: b}})
	got := probe.markMemo.Load()
	if got == initial || got.m[b] != nil || got.m[a] == nil || got.bytes != markMemoCost(row) || initial.m[b] == nil {
		t.Fatal("miss, duplicate or immutable original changed")
	}
	useProductionLayout(t)
	d := t.TempDir()
	live, e := OpenStore(d)
	mustOK(t, e)
	defer func() {
		if live != nil {
			mustOK(t, live.Close())
		}
	}()
	mustOK(t, live.CreateBucket("b"))
	for i := 0; i < 45; i++ {
		_, e = live.PutObject("b", "k", []byte(fmt.Sprint("body", i)), "text/plain", nil)
		mustOK(t, e)
	}
	rows, _, e := live.ListVersions("b", "k")
	mustOK(t, e)
	added := &markMemo{m: map[[32]byte]*reachManifest{}}
	for _, v := range rows {
		p := &reachManifest{loaded: true, ok: true}
		added.m[v.manifestSHA256] = p
		added.bytes += markMemoCost(p)
	}
	live.markMemo.Store(added)
	keep := 9
	plan, e := live.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: "k", KeepLast: &keep})
	mustOK(t, e)
	mustOK(t, live.ApplyHistoryPrune(&plan))
	if got := live.markMemo.Load(); len(got.m) != keep || got.bytes != markMemoCost(&reachManifest{})*int64(keep) {
		t.Fatal("actual prune memo accounting wrong")
	}
	mustOK(t, live.Close())
	live = nil
	live, e = OpenStore(d)
	mustOK(t, e)
	after, _, e := live.ListVersions("b", "k")
	mustOK(t, e)
	_, body, e := live.GetObject("b", "k")
	mustOK(t, e)
	if len(after) != keep || string(body) != "body44" {
		t.Fatal("actual prune durable survivor mismatch")
	}
	t.Log("MA3628 exact: disjoint and duplicate memo accounting plus native prune retention and reopen")
}
