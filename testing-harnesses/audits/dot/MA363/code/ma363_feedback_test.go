package main

import (
	"runtime"
	"sync"
	"testing"
)

func TestMA363FeedbackReceipts(t *testing.T) {
	c := newChunkCache(1 << 20)
	sh := &c.shards[0]
	sh.admits.Store(32)
	sh.adapt()
	if sh.throttle.Load() != 1 || sh.snapAdmits.Load() != 32 {
		t.Fatal("admission threshold")
	}
	sh.adapt()
	if sh.throttle.Load() != 1 {
		t.Fatal("duplicate closure")
	}
	sh.hits.Store(4096)
	sh.adapt()
	if sh.throttle.Load() != 0 || sh.snapLooks.Load() != 4096 || sh.snapHits.Load() != 4096 {
		t.Fatal("lookup threshold")
	}
}
func TestMA363FeedbackConcurrent(t *testing.T) {
	old := runtime.GOMAXPROCS(4)
	defer runtime.GOMAXPROCS(old)
	c := newChunkCache(1 << 20)
	sh := &c.shards[0]
	var wg sync.WaitGroup
	for j := range 12 {
		wg.Go(func() {
			for i := 0; i < 7000; i++ {
				if (i+j)%4 == 0 {
					sh.misses.Add(1)
				} else {
					sh.hits.Add(1)
				}
				if i%31 == 0 {
					sh.admits.Add(1)
				}
				sh.adapt()
			}
		})
	}
	var last int64
	for i := 0; i < 30000; i++ {
		got := sh.snapLooks.Load()
		if got < last {
			t.Fatalf("feedback window went backward from %d to %d", last, got)
		}
		last = got
	}
	wg.Wait()
	sh.adapt()
	got := sh.snapLooks.Load()
	hits := sh.snapHits.Load()
	if got < hits || got > sh.hits.Load()+sh.misses.Load() || sh.snapAdmits.Load() > sh.admits.Load() {
		t.Fatal("feedback receipts outside counters")
	}
	if sh.adaptBusy.Load() {
		t.Fatal("feedback closure retained lock")
	}
}

func TestMA363BusyThenFreshWindow(t *testing.T) {
	sh := &newChunkCache(1 << 20).shards[0]
	sh.adaptBusy.Store(true)
	sh.admits.Store(35)
	sh.hits.Store(20)
	sh.adapt()
	if sh.snapAdmits.Load() != 0 || sh.throttle.Load() != 0 {
		t.Fatal("nonowner changed the receipt")
	}
	sh.adaptBusy.Store(false)
	sh.adapt()
	if sh.snapAdmits.Load() != 35 || sh.snapHits.Load() != 20 || sh.snapLooks.Load() != 20 || sh.throttle.Load() != 1 {
		t.Fatal("fresh owner did not capture arrivals while busy")
	}
}
