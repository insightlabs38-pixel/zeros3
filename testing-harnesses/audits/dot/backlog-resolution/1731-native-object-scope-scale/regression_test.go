package main

import (
	"bytes"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeObjectScopeScale1731(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("fixture"))
	for trial := range 3 {
		for _, active := range []int{trial % 2 * 10000, (1 - trial%2) * 10000} {
			runtime.GC()
			var a, b, c runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			subscriptions := make([]*ObjectScopeSubscription, 0, active)
			for i := range active {
				w, e := s.SubscribeObjectScope("fixture", fmt.Sprintf("unrelated-%05d", i))
				ok(e)
				subscriptions = append(subscriptions, w)
			}
			reg := time.Since(start)
			runtime.ReadMemStats(&b)
			matched, e := s.SubscribeObjectScope("fixture", "hot")
			ok(e)
			s.mu.Lock()
			if len(s.objectScopeNotices) != active+1 {
				t.Fatal("active count")
			}
			s.mu.Unlock()
			start = time.Now()
			for i := range 512 {
				key := fmt.Sprintf("hot/trial-%d-active-%05d/key-%04d", trial, active, i)
				_, e = s.PutObject("fixture", key, bytes.Repeat([]byte(fmt.Sprintf("body-%04d/", i)), 128), "", nil)
				ok(e)
			}
			elapsed := time.Since(start)
			runtime.ReadMemStats(&c)
			ok(matched.Wait(t.Context()))
			for _, w := range subscriptions {
				select {
				case <-w.slot.done:
					t.Fatal("unrelated scope signaled")
				default:
				}
				w.Close()
			}
			s.mu.Lock()
			if len(s.objectScopeNotices) != 0 {
				t.Fatal("retained state")
			}
			s.mu.Unlock()
			t.Logf("scope1731 trial=%d active=%d register_ns=%d register_alloc=%d writes=512 write_ns=%d write_alloc=%d", trial, active, reg.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, elapsed.Nanoseconds(), c.TotalAlloc-b.TotalAlloc)
		}
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
