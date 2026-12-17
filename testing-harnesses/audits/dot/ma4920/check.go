package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestMA4920DigestInsertionOrder(t *testing.T) {
	defer digestLazyMA4920.Store(false)
	for _, hint := range []int{0, 8, 16, 1024} {
		want, got := newDigestTable(hint), newDigestTable(hint)
		for n := range 4096 {
			id := n
			if n%5 == 0 {
				id = n / 5
			}
			key := sha256.Sum256([]byte(fmt.Sprint(id)))
			length := int64(n + 7)
			digestLazyMA4920.Store(false)
			var wi int
			var wn bool
			if n%2 == 0 {
				wi, wn = want.add(key, length)
			} else {
				want.put(key, length)
			}
			digestLazyMA4920.Store(true)
			if n%2 == 0 {
				i, isNew := got.add(key, length)
				if i != wi || isNew != wn {
					t.Fatal("insertion ordinal changed")
				}
			} else {
				got.put(key, length)
			}
			if i, j := want.find(key), got.find(key); i != j || want.lens[i] != got.lens[j] {
				t.Fatal("key or length diverged")
			}
		}
		if !slices.Equal(want.keys, got.keys) || !slices.Equal(want.lens, got.lens) {
			t.Fatal("exact digest state diverged")
		}
	}
}

func TestMA4920ExactStatsDigestGrowth(t *testing.T) {
	for _, counts := range []struct{ id, unique, repeats int }{{1, 1000, 128}, {2, 1024, 128}, {3, 1048, 128}} {
		t.Run(fmt.Sprint(counts.id), func(t *testing.T) { ma4920Stats(t, counts.id, counts.unique, counts.repeats) })
	}
}
func ma4920Stats(t *testing.T, condition, unique, repeats int) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	defer digestLazyMA4920.Store(false)
	mustOK(t, s.CreateBucket("b"))
	for i := 0; i < unique+repeats; i++ {
		func() {
			defer s.beginOp()()
			k := fmt.Sprintf("g/%04d", i)
			data := []byte(fmt.Sprintf("item-%04d test payload", i%unique))
			ing, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
			mustOK(t, e)
			_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
			mustOK(t, e)
		}()
	}
	var base []byte
	for r := -1; r < 5; r++ {
		for j := range 3 {
			arm := (r + j + 3) % 3
			digestLazyMA4920.Store(arm == 1)
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			g := digestGrowsMA4920.Load()
			var x, y syscall.Rusage
			mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &x))
			start := time.Now()
			stats, e := s.computeStats(statsScope{})
			ns := time.Since(start).Nanoseconds()
			mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &y))
			cpu := y.Stime.Nano() + y.Utime.Nano() - x.Stime.Nano() - x.Utime.Nano()
			runtime.ReadMemStats(&b)
			mustOK(t, e)
			if stats.ScopeUniqueChunkCount != int64(unique) || stats.CurrentObjectCount != unique+repeats {
				t.Fatal("wrong native geometry")
			}
			data, e := json.Marshal(stats)
			mustOK(t, e)
			if base != nil && !bytes.Equal(base, data) {
				t.Fatal("stats changed")
			}
			base = data
			if r >= 0 {
				t.Logf("MA4920 condition=%d r=%d arm=%d alloc=%d cpu_ns=%d ns=%d grows=%d", condition, r, arm, b.TotalAlloc-a.TotalAlloc, cpu, ns, digestGrowsMA4920.Load()-g)
			}
		}
	}
}
