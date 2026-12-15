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

func TestMA3660ManyKeyPlanning(t *testing.T) {
	defer func() { ma3654PlannerMode = 0 }()
	for _, n := range []int{512, 16384} {
		for _, shape := range []string{"all-protected", "some", "clock-step", "protected-plus-cutoff", "cutoff-none", "one-eligible", "cutoff-only", "sixteen", "seventeen", "sixty-four", "two-fifty-six"} {
			t.Run(fmt.Sprintf("%d-%s", n, shape), func(t *testing.T) {
				snap := make(map[string][]*historyVersionEntry, n)
				at := time.Unix(1760000000, 0).UTC()
				keep := 1
				sparseWidth:=map[string]int{"one-eligible":1,"sixteen":16,"seventeen":17,"sixty-four":64,"two-fifty-six":256}[shape]
				if sparseWidth>0 || shape == "all-protected" || shape == "protected-plus-cutoff" || shape == "one-eligible" {
					keep = 4
				}
				var cutoff *time.Time
				if shape == "clock-step" || shape == "protected-plus-cutoff" || shape == "cutoff-none" || shape == "cutoff-only" {
					cutoff = &at
				}
				for i := 0; i < n; i++ {
					var list []*historyVersionEntry
					width := 4
					if sparseWidth>0 && (i*41)%n<sparseWidth {
						width = 5
					}
					for j := 0; j < width; j++ {
						stamp := at.Add(time.Duration(j%2*2-1) * time.Second)
						if shape == "cutoff-none" || shape == "cutoff-only" {
							stamp = at
						}
						list = append(list, &historyVersionEntry{versionID: fmt.Sprintf("history-%d-%d", i, j), archivedAt: stamp, seq: uint64(j + 1), size: int64(i + j)})
					}
					snap[fmt.Sprintf("prefix/k-%08d", n-i)] = list
				}
				keepPtr := &keep
				if shape == "cutoff-only" {
					keepPtr = nil
				}
				run := func(m int, owned map[string][]*historyVersionEntry) HistoryPruneResult {
					ma3654PlannerMode = []int{0,3,4,0}[m]
					if ma3654PlannerMode != 0 {
						return ma3654SelectedKeys(owned, keepPtr, cutoff, HistoryPruneResult{Bucket: "b"})
					}
					return ma3622CollectOwnedHistory(owned, keepPtr, cutoff, HistoryPruneResult{Bucket: "b"})
				}
				old := run(0, maps.Clone(snap))
				rounds := 5
				if os.Getenv("MA3660_RACE") == "1" {
					rounds = 1
				}
				for r := 0; r < rounds; r++ {
					seq := []int{0, 1, 2, 3}
					if r%2 == 1 {
						seq = []int{3, 2, 1, 0}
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
							if len(original) != 4 && (sparseWidth==0 || len(original) != 5) {
								t.Fatal("original headers changed")
							}
						}
						t.Logf("MA3660 price n=%d shape=%s r=%d mode=%d ns=%d alloc=%d count=%d", n, shape, r, m, elapsed, b.TotalAlloc-a.TotalAlloc, len(got.Versions))
					}
				}
			})
		}
	}
	t.Log("MA3660 exact: owned header replacement leaves ordered result and full counts unchanged")
}
func TestMA3660NativeArchive(t *testing.T) {
	useProductionLayout(t)
	defer func() { ma3654PlannerMode = 0 }()
	d := t.TempDir()
	s, e := OpenStore(d)
	mustOK(t, e)
	defer func() {
		if s != nil {
			mustOK(t, s.Close())
		}
	}()
	mustOK(t, s.CreateBucket("b"))
	for i := 0; i < 176; i++ {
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
	ma3654PlannerMode = 3
	got, e := s.PlanHistoryPrune(opt)
	mustOK(t, e)
	if !reflect.DeepEqual(stock, got) || got.KeysMatched != 132 || got.HistoricalSelected != 132 || got.HistoricalExamined != 264 {
		t.Fatal("actual scoped plan differs")
	}
	k:=2
	opt.KeepLast=&k
	noop,e:=s.PlanHistoryPrune(opt)
	mustOK(t,e)
	if noop.HistoricalExamined!=264 || noop.HistoricalSelected!=0 {t.Fatal("actual no-op shape differs")}
	mustOK(t,s.ApplyHistoryPrune(&got))
	mustOK(t, s.Close())
	s = nil
	s, e = OpenStore(d)
	mustOK(t, e)
	for i := 0; i < 176; i++ {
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
	t.Log("MA3660 exact: actual archived prefix scope, same plan and durable current/history")
}
