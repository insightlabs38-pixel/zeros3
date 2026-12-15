package main

import (
	"fmt"
	"maps"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA3622ManyKeyPlanning(t *testing.T) {
	defer func() { ma3622ReuseOwnedHeaders = false }()
	for _, n := range []int{512, 16384} {
		for _, shape := range []string{"all-protected", "some", "clock-step"} {
			t.Run(fmt.Sprintf("%d-%s", n, shape), func(t *testing.T) {
				snap := make(map[string][]*historyVersionEntry, n)
				at := time.Unix(1760000000, 0).UTC()
				keep := 1
				if shape == "all-protected" {
					keep = 4
				}
				var cutoff *time.Time
				if shape == "clock-step" {
					cutoff = &at
				}
				for i := 0; i < n; i++ {
					var list []*historyVersionEntry
					for j := 0; j < 4; j++ {
						stamp := at.Add(time.Duration(j%2*2-1) * time.Second)
						list = append(list, &historyVersionEntry{versionID: fmt.Sprintf("history-%d-%d", i, j), archivedAt: stamp, seq: uint64(j + 1), size: int64(i + j)})
					}
					snap[fmt.Sprintf("prefix/k-%08d", n-i)] = list
				}
				run := func(m int, owned map[string][]*historyVersionEntry) HistoryPruneResult {
					ma3622ReuseOwnedHeaders = m == 1
					return ma3622CollectOwnedHistory(owned, &keep, cutoff, HistoryPruneResult{Bucket: "b"})
				}
				old := run(0, maps.Clone(snap))
				rounds := 5
				if os.Getenv("MA3622_RACE") == "1" {
					rounds = 1
				}
				for r := 0; r < rounds; r++ {
					seq := []int{0, 1, 2}
					if r%2 == 1 {
						seq = []int{2, 1, 0}
					}
					for _, m := range seq {
						owned := maps.Clone(snap)
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						ts := time.Now()
						got := run(m, owned)
						elapsed := time.Since(ts).Nanoseconds()
						runtime.ReadMemStats(&b)
						if !reflect.DeepEqual(old, got) {
							t.Fatal("ordered result, counts or pointers differ")
						}
						for _, original := range snap {
							if len(original) != 4 {
								t.Fatal("original headers changed")
							}
						}
						t.Logf("MA3622 price n=%d shape=%s r=%d mode=%d ns=%d alloc=%d count=%d", n, shape, r, m, elapsed, b.TotalAlloc-a.TotalAlloc, len(got.Versions))
					}
				}
			})
		}
	}
	t.Log("MA3622 exact: owned header replacement leaves ordered result and full counts unchanged")
}
func TestMA3622NativeArchive(t *testing.T) {
	useProductionLayout(t)
	defer func() { ma3622ReuseOwnedHeaders = false }()
	d := t.TempDir()
	s, e := OpenStore(d)
	mustOK(t, e)
	defer func() {
		if s != nil {
			mustOK(t, s.Close())
		}
	}()
	mustOK(t, s.CreateBucket("b"))
	for i := 0; i < 64; i++ {
		prefix := "p/"
		if i%4 == 0 {
			prefix = "other/"
		}
		key := fmt.Sprintf("%sk%04d", prefix, i)
		for v := 0; v < 3; v++ {
			_, e = s.PutObject("b", key, []byte(fmt.Sprint(v)), "text/plain", nil)
			mustOK(t, e)
		}
	}
	keep := 1
	opt := historyPruneOptions{Bucket: "b", Prefix: "p/", KeepLast: &keep}
	stock, e := s.PlanHistoryPrune(opt)
	mustOK(t, e)
	ma3622ReuseOwnedHeaders = true
	got, e := s.PlanHistoryPrune(opt)
	mustOK(t, e)
	if !reflect.DeepEqual(stock, got) || got.KeysMatched != 48 || got.HistoricalSelected != 48 || got.HistoricalExamined != 96 {
		t.Fatal("actual scoped plan differs")
	}
	mustOK(t, s.ApplyHistoryPrune(&got))
	mustOK(t, s.Close())
	s = nil
	s, e = OpenStore(d)
	mustOK(t, e)
	for i := 0; i < 64; i++ {
		prefix := "p/"
		expected := 1
		if i%4 == 0 {
			prefix = "other/"
			expected = 2
		}
		key := fmt.Sprintf("%sk%04d", prefix, i)
		history, _, e := s.ListVersions("b", key)
		mustOK(t, e)
		if len(history) != expected {
			t.Fatal("prefix-scoped history differs after reopen")
		}
		_, v, e := s.GetObject("b", key)
		mustOK(t, e)
		if string(v) != "2" {
			t.Fatal("current bytes changed after archive")
		}
	}
	t.Log("MA3622 exact: actual archived prefix scope, same plan and durable current/history")
}
