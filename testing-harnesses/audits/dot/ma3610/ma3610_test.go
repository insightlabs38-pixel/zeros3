package main

import (
	"bytes"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA3610Selection(t *testing.T) {
	defer func() { ma3610BorrowSelection = false }()
	base := time.Unix(1760000000, 0).UTC()
	for _, n := range []int{512, 65536} {
		for _, shape := range []string{"count-only", "monotonic", "sparse", "clock-step", "unordered", "none"} {
			t.Run(fmt.Sprintf("%d-%s", n, shape), func(t *testing.T) {
				rows := make([]*historyVersionEntry, n)
				keep := n / 3
				timestamp := base.Add(time.Duration(n/4) * time.Second)
				cutoff := &timestamp
				if shape == "count-only" {
					cutoff = nil
				}
				for i := range rows {
					at := base.Add(time.Duration(i) * time.Second)
					if shape == "sparse" {
						at = timestamp.Add(time.Second)
						if i%127 == 0 {
							at = timestamp.Add(-time.Nanosecond)
						}
					}
					if shape == "clock-step" && i >= n/3 && i < n/2 {
						at = base.Add(time.Second)
					}
					if shape == "none" {
						at = timestamp
					}
					rows[i] = &historyVersionEntry{seq: uint64(i + 1), archivedAt: at}
				}
				if shape == "unordered" {
					rows[2], rows[n/3] = rows[n/3], rows[2]
				}
				original := append([]*historyVersionEntry(nil), rows...)
				ma3610BorrowSelection = false
				expected := selectPruneVersions(rows, &keep, cutoff)
				rounds, reps := 5, 12
				if os.Getenv("MA3610_RACE") == "1" {
					rounds, reps = 1, 3
				}
				for r := 0; r < rounds; r++ {
					order := []int{0, 1, 2}
					if r%2 != 0 {
						order = []int{2, 1, 0}
					}
					for _, m := range order {
						ma3610BorrowSelection = m == 1
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						ts := time.Now()
						var got []*historyVersionEntry
						for k := 0; k < reps; k++ {
							got = selectPruneVersions(rows, &keep, cutoff)
						}
						ns := time.Since(ts).Nanoseconds()
						runtime.ReadMemStats(&b)
						if !reflect.DeepEqual(expected, got) || !reflect.DeepEqual(rows, original) {
							t.Fatal("selection/order/shared snapshot changed")
						}
						if m == 1 && shape != "unordered" && len(got) != cap(got) {
							t.Fatal("selected capped view retained excess append capacity")
						}
						t.Logf("MA3610 price n=%d shape=%s r=%d mode=%d ns=%d alloc=%d selected=%d", n, shape, r, m, ns, b.TotalAlloc-a.TotalAlloc, len(got))
					}
				}
			})
		}
	}
	t.Log("MA3610 exact: readonly selected cohorts match under wall clock steps and sequence permutations")
}
func TestMA3610NativePlan(t *testing.T) {
	useProductionLayout(t)
	defer func() { ma3610BorrowSelection = false }()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer func() {
		if s != nil {
			mustOK(t, s.Close())
		}
	}()
	mustOK(t, s.CreateBucket("b"))
	var body []byte
	for i := 0; i < 96; i++ {
		body = bytes.Repeat([]byte(fmt.Sprint(i)), 30+i)
		_, e := s.PutObject("b", "key", body, "application/octet-stream", nil)
		mustOK(t, e)
	}
	keep := 15
	opt := historyPruneOptions{Bucket: "b", Key: "key", KeepLast: &keep}
	ma3610BorrowSelection = false
	old, e := s.PlanHistoryPrune(opt)
	mustOK(t, e)
	ma3610BorrowSelection = true
	active, e := s.PlanHistoryPrune(opt)
	mustOK(t, e)
	if old.HistoricalSelected != 80 || !reflect.DeepEqual(old, active) {
		t.Fatal("unexpected candidate exact plan")
	}
	mustOK(t, s.ApplyHistoryPrune(&active))
	mustOK(t, s.Close())
	s = nil
	s, e = OpenStore(dir)
	mustOK(t, e)
	versions, _, e := s.ListVersions("b", "key")
	mustOK(t, e)
	_, got, e := s.GetObject("b", "key")
	mustOK(t, e)
	if len(versions) != keep || !bytes.Equal(got, body) {
		t.Fatal("reopen retained different rows or current bytes")
	}
	t.Log("MA3610 exact: real archive prune plan and durable retained rows after reopen")
}
