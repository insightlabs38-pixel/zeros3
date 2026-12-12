package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type ma2015Observation struct {
	delay   time.Duration
	started chan struct{}
	once    sync.Once
}

func TestMA2015HedgeSharedSpeculativePageWait(t *testing.T) {
	rem := newDF22Remote(t)
	dir, _ := df38Setup(t, rem, "shared-speculative-demand", 8, 0)
	var state atomic.Pointer[ma2015Observation]
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		span := q.Header.Get("Range")
		var lo, hi int64
		p := state.Load()
		if p != nil && q.Method == http.MethodGet && span != "" {
			fmt.Sscanf(span, "bytes=%d-%d", &lo, &hi)
			if hi-lo+1 >= 64<<10 {
				p.once.Do(func() { close(p.started) })
				time.Sleep(p.delay)
			} else {
				time.Sleep(2 * time.Millisecond)
			}
		}
		df38Forward(w, q, rem.url)
	}))
	defer proxy.Close()
	df38Repoint(t, dir, proxy.URL)
	closeRemoteStore(dir)
	rs, e := remoteStoreFor(dir)
	if e != nil {
		t.Fatal(e)
	}
	os, e := imageRemoteInventory(dir)
	if e != nil {
		t.Fatal(e)
	}
	keys := slices.Sorted(maps.Keys(os))
	var key string
	var size int64
	for _, k := range keys {
		if os[k].entry.Size > size {
			size = os[k].entry.Size
			key = k
		}
	}
	if size < 512<<10 {
		t.Fatal("need a real larger offloaded pack", size)
	}
	var bytesAll bytes.Buffer
	if e = rs.stream(context.Background(), key, size, func() io.Writer { bytesAll.Reset(); return &bytesAll }); e != nil {
		t.Fatal(e)
	}
	source := bytesAll.Bytes()
	if got := sha256.Sum256(source); got != os[key].entry.SHA256 {
		t.Fatal("source digest mismatch")
	}
	defer ma2015Delay.Store(0)
	for _, cfg := range []struct {
		name  string
		wait  time.Duration
		count int
	}{
		{"short-solo", 5 * time.Millisecond, 1}, {"slow-solo", 80 * time.Millisecond, 1}, {"slow-group8", 80 * time.Millisecond, 8},
	} {
		for rep := range 6 {
			for step := range 2 {
				next := (rep+step)%2 != 0
				df80Idle(t, rs)
				rs.invalidate(key, 0, size)
				ma2015Delay.Store(0)
				if next {
					ma2015Delay.Store(int64(20 * time.Millisecond))
				}
				wave := &ma2015Observation{delay: cfg.wait, started: make(chan struct{})}
				state.Store(wave)
				before := rs.snapshot()
				rs.prefetch(key, size, [][2]int64{{0, 256 << 10}})
				select {
				case <-wave.started:
				case <-time.After(4 * time.Second):
					t.Fatal("ordinary signed prefetch not in flight")
				}
				var wait sync.WaitGroup
				start := make(chan struct{})
				all := make([]int64, cfg.count)
				wait.Add(cfg.count)
				for j := range cfg.count {
					go func() {
						defer wait.Done()
						<-start
						b := make([]byte, 4096)
						now := time.Now()
						e := rs.readAt(key, size, b, 4096, true)
						all[j] = time.Since(now).Nanoseconds()
						if e != nil || !bytes.Equal(b, source[4096:8192]) {
							t.Error("exact foreground read", e)
						}
					}()
				}
				close(start)
				wait.Wait()
				df80Idle(t, rs)
				after := rs.snapshot()
				state.Store(nil)
				slices.Sort(all)
				t.Logf("MA2015 row %s rep=%d next=%t readers=%d min_ns=%d median_ns=%d max_ns=%d gets=%d wire=%d", cfg.name, rep, next, cfg.count, all[0], all[len(all)/2], all[len(all)-1], after.Gets-before.Gets, after.GetBytes-before.GetBytes)
			}
		}
	}
}
