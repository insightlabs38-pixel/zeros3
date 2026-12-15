package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func ma3618Hash(v int) [32]byte {
	var h [32]byte
	binary.LittleEndian.PutUint64(h[:], uint64(v))
	return h
}
func ma3618MemoFixture(n int) *markMemo {
	m := &markMemo{m: make(map[[32]byte]*reachManifest, n)}
	val := &reachManifest{loaded: true, ok: true, ends: []int64{21}, sums: make([]byte, 32)}
	for i := 0; i < n; i++ {
		m.m[ma3618Hash(i)] = val
		m.bytes += markMemoCost(val)
	}
	return m
}
func TestMA3618ForgetPricing(t *testing.T) {
	for _, shape := range []string{"cold", "disjoint", "sparse", "dense"} {
		t.Run(shape, func(t *testing.T) {
			const n = 65536
			rows := make([]historyPruneVersion, n)
			var base *markMemo
			if shape != "cold" {
				base = ma3618MemoFixture(n / 2)
			}
			for i := range rows {
				v := i + n
				if shape == "sparse" && i%257 == 0 {
					v = i / 257
				}
				if shape == "dense" {
					v = i / 3
				}
				rows[i].manSHA = ma3618Hash(v)
			}
			stock := func(s *Store) {
				ids := make([][32]byte, 0, len(rows))
				for _, r := range rows {
					ids = append(ids, r.manSHA)
				}
				s.markMemoForget(ids)
			}
			x := &Store{}
			x.markMemo.Store(base)
			stock(x)
			want := x.markMemo.Load()
			reps, rounds := 8, 5
			if os.Getenv("MA3618_RACE") == "1" {
				reps, rounds = 2, 1
			}
			for r := 0; r < rounds; r++ {
				ar := []int{0, 1, 2, 3}
				if r%2 == 1 {
					ar = []int{3, 2, 1, 0}
				}
				for _, m := range ar {
					y := &Store{}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					for k := 0; k < reps; k++ {
						y.markMemo.Store(base)
						if m == 0 || m == 3 {
							stock(y)
						} else {
							y.ma3618ForgetPlan(rows, m == 2)
						}
					}
					elapsed := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&b)
					got := y.markMemo.Load()
					if !reflect.DeepEqual(got, want) {
						t.Fatal("memo entries or bytes differ")
					}
					if m == 2 && shape == "disjoint" && got != base {
						t.Fatal("unneeded clone despite no overlap")
					}
					t.Logf("MA3618 price shape=%s r=%d mode=%d ns=%d alloc=%d reps=%d", shape, r, m, elapsed, b.TotalAlloc-a.TotalAlloc, reps)
				}
			}
		})
	}
	t.Log("MA3618 exact: memo selected entries and bytes unchanged across all priced variants")
}
func TestMA3618RetryAndNativePrune(t *testing.T) {
	s := &Store{}
	first := ma3618MemoFixture(1)
	next := ma3618MemoFixture(2)
	s.markMemo.Store(first)
	swaps := 0
	ma3618AfterMiss = func() { s.markMemo.Store(next); swaps++ }
	s.ma3618ForgetPlan([]historyPruneVersion{{manSHA: ma3618Hash(1)}}, true)
	ma3618AfterMiss = nil
	if got := s.markMemo.Load(); swaps != 1 || len(got.m) != 1 || got.m[ma3618Hash(0)] == nil || got.bytes != first.bytes {
		t.Fatal("miss did not retry after memo publication")
	}
	defer ma3618ForgetMode.Store(0)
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
	ma3618ForgetMode.Store(2)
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
	t.Log("MA3618 exact: memo publication retry plus native prune retention and reopen")
}
