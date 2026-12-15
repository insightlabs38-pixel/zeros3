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

func TestMA3630CheckpointedPlans(t *testing.T) {
	useProductionLayout(t)
	defer ma3630Project.Store(false)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer func() {
		if s != nil {
			mustOK(t, s.Close())
		}
	}()
	mustOK(t, s.CreateBucket("b"))
	for i := 0; i < 192; i++ {
		prefix := "p/"
		if i%11 == 0 {
			prefix = "other/"
		}
		key := fmt.Sprintf("%sk%04d", prefix, i)
		for j := 0; j < 8; j++ {
			_, e = s.PutObject("b", key, []byte(fmt.Sprintf("v-%d-%d", i, j)), "text/plain", nil)
			mustOK(t, e)
		}
	}
	s.ns.wg.Wait()
	mustOK(t, s.nsPublishNow(1))
	s.ns.wg.Wait()
	mustOK(t, s.Close())
	s = nil
	s, e = OpenStore(dir)
	mustOK(t, e)
	for i := 1; i < 192; i += 17 {
		key := fmt.Sprintf("p/k%04d", i)
		_, e = s.PutObject("b", key, []byte("fresh overlay"), "text/plain", nil)
		mustOK(t, e)
	}
	lo := nsKey("b", "p/")
	s.mu.Lock()
	v, release, e := s.nsHistoryView(lo)
	s.mu.Unlock()
	mustOK(t, e)
	disk, overlay := 0, 0
	for v.next() && bytes.HasPrefix(v.key, []byte(lo)) {
		if v.from < 0 {
			disk++
		} else {
			overlay++
		}
	}
	mustOK(t, v.err)
	release()
	if disk < 100 || overlay < 2 {
		t.Fatalf("fixture lacks mixed history view disk=%d overlay=%d", disk, overlay)
	}
	nLow, nHigh := 1, 7
	for _, shape := range []struct {
		name string
		opt  historyPruneOptions
	}{
		{"protected", historyPruneOptions{Bucket: "b", Prefix: "p/", KeepLast: &nHigh}},
		{"dense", historyPruneOptions{Bucket: "b", Prefix: "p/", KeepLast: &nLow}},
		{"strict-empty", historyPruneOptions{Bucket: "b", Prefix: "p/", Now: time.Unix(1, 0).UTC(), OlderThan: time.Hour}},
		{"other-prefix", historyPruneOptions{Bucket: "b", Prefix: "other/", KeepLast: &nLow}},
		{"single-key", historyPruneOptions{Bucket: "b", Key: "p/k0001", KeepLast: &nLow}},
	} {
		t.Run(shape.name, func(t *testing.T) {
			ma3630Project.Store(false)
			expected, e := s.PlanHistoryPrune(shape.opt)
			mustOK(t, e)
			rounds, reps := 5, 10
			if os.Getenv("MA3630_RACE") == "1" {
				rounds, reps = 1, 2
			}
			for r := 0; r < rounds; r++ {
				seq := []int{0, 1, 2}
				if r%2 == 1 {
					seq = []int{2, 1, 0}
				}
				for _, m := range seq {
					ma3630Project.Store(m == 1)
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					ts := time.Now()
					var got HistoryPruneResult
					for k := 0; k < reps; k++ {
						got, e = s.PlanHistoryPrune(shape.opt)
						mustOK(t, e)
					}
					ns := time.Since(ts).Nanoseconds()
					runtime.ReadMemStats(&b)
					if !reflect.DeepEqual(got, expected) {
						t.Fatal("pinned mixed-layer plan changed")
					}
					t.Logf("MA3630 price shape=%s r=%d mode=%d ns=%d alloc=%d selected=%d disk=%d overlay=%d reps=%d", shape.name, r, m, ns, b.TotalAlloc-a.TotalAlloc, len(got.Versions), disk, overlay, reps)
				}
			}
		})
	}
	t.Log("MA3630 exact: actual mixed checkpoint and overlay planner counts and ordered receipts")
}
