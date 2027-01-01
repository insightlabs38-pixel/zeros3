package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type oldRecLocks5091 struct {
	mu sync.Mutex
	m  map[string]chan struct{}
}

func (o *oldRecLocks5091) lock(id string) func() {
	o.mu.Lock()
	if o.m == nil {
		o.m = map[string]chan struct{}{}
	}
	m := o.m[id]
	if m == nil {
		m = make(chan struct{}, 1)
		o.m[id] = m
	}
	o.mu.Unlock()
	m <- struct{}{}
	return func() { <-m }
}
func TestRecordLockLifecycle5091(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	count := func() int { s.vols.recLocksMu.Lock(); defer s.vols.recLocksMu.Unlock(); return len(s.vols.recLocks) }
	id := newUUIDv7()
	ctx, stop := context.WithCancel(context.Background())
	stop()
	for i := 0; i < 128; i++ {
		u, e := s.recLockFor(ctx, id)
		if !errors.Is(e, context.Canceled) || u != nil {
			t.Fatal("pre-canceled", u != nil, e)
		}
	}
	if count() != 0 {
		t.Fatal("canceled call retained registry entry")
	}
	hold := s.recLock(id)
	ctx, stop = context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		u, e := s.recLockFor(ctx, id)
		if u != nil {
			u()
		}
		done <- e
	}()
	deadline := time.Now().Add(5 * time.Second)
	for {
		s.vols.recLocksMu.Lock()
		refs := s.vols.recLocks[id].refs
		s.vols.recLocksMu.Unlock()
		if refs == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("waiter did not enter")
		}
		runtime.Gosched()
	}
	stop()
	if e = <-done; !errors.Is(e, context.Canceled) {
		t.Fatal("wait cancellation", e)
	}
	if count() != 1 {
		t.Fatal("holder lost")
	}
	hold()
	hold()
	if count() != 0 {
		t.Fatal("idle slot retained")
	}
	// Same-ID serialization, distinct-ID independence and no ABA across
	// active waiters, releases, and reused pooled slots.
	var wg sync.WaitGroup
	var inside atomic.Int32
	var bad atomic.Bool
	var total atomic.Int64
	for j := 0; j < 16; j++ {
		wg.Go(func() {
			for k := 0; k < 300; k++ {
				u := s.recLock(id)
				if inside.Add(1) != 1 {
					bad.Store(true)
				}
				runtime.Gosched()
				total.Add(1)
				if inside.Add(-1) != 0 {
					bad.Store(true)
				}
				u()
			}
		})
	}
	wg.Wait()
	if bad.Load() || total.Load() != 4800 || count() != 0 {
		t.Fatal("serialization", bad.Load(), total.Load(), count())
	}
	u := s.recLock(id)
	other := newUUIDv7()
	v, e := s.recLockFor(context.Background(), other)
	if e != nil {
		t.Fatal(e)
	}
	if count() != 2 {
		t.Fatal("independent IDs")
	}
	v()
	u()
	// A stale release callback must not drain a recycled slot.
	old := s.recLock(id)
	old()
	next := s.recLock(other)
	old()
	if count() != 1 {
		t.Fatal("stale release altered next holder")
	}
	next()
	if count() != 0 {
		t.Fatal("registry not empty")
	}
}
func TestRecordLockScale5091(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5091"), "fixtures/pypi4979/events.jsonl.gz"))
	must(e)
	gz, e := gzip.NewReader(f)
	must(e)
	sc := bufio.NewScanner(gz)
	var rows [][]byte
	for len(rows) < 256 && sc.Scan() {
		rows = append(rows, append([]byte(nil), sc.Bytes()...))
	}
	must(sc.Err())
	must(gz.Close())
	must(f.Close())
	if len(rows) != 256 {
		t.Fatal("source count")
	}
	for i := 0; i < 64; i++ {
		r, e := s.RecordsCreate("actual short-lived source collection")
		must(e)
		_, e = s.RecordsCommit(r.ID, &RecordBatch{Expect: r.Gen, Ops: []RecordOp{{Op: "put", Key: "source", Value: rows[i]}}})
		must(e)
		must(s.RecordsDelete(r.ID))
	}
	r, e := s.RecordsCreate("actual concurrent native source collection")
	must(e)
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for j := 0; j < 8; j++ {
		wg.Go(func() {
			for i := j * 32; i < (j+1)*32; i++ {
				_, e := s.RecordsCommit(r.ID, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: fmt.Sprintf("%04d", i), Value: rows[i]}}})
				if e != nil {
					errs <- e
					return
				}
			}
		})
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		must(e)
	}
	rd, e := s.RecordsOpen(r.ID, 0)
	must(e)
	if rd.root.Records != 256 {
		t.Fatal("native record count", rd.root.Records)
	}
	for i, w := range rows {
		a, ok, e := rd.Get(fmt.Sprintf("%04d", i))
		must(e)
		if !ok || string(a) != string(w) {
			t.Fatal("native value", i)
		}
	}
	must(rd.Close())
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
	s.vols.recLocksMu.Lock()
	n := len(s.vols.recLocks)
	s.vols.recLocksMu.Unlock()
	if n != 0 {
		t.Fatal("actual store retained inactive locks", n)
	}
	// Isolate allocation/throughput cost from actual persistent batch I/O.
	ids := make([]string, 20000)
	for i := range ids {
		ids[i] = newUUIDv7()
	}
	for _, mode := range []string{"hot", "transient"} {
		for rep := 0; rep < 3; rep++ {
			for off := 0; off < 2; off++ {
				arm := (off + rep) % 2
				o := &oldRecLocks5091{}
				// Warm the same hot slot for both. No timing around UUID creation.
				if mode == "hot" {
					if arm == 0 {
						o.lock(ids[0])()
					} else {
						s.recLock(ids[0])()
					}
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				for i := 0; i < len(ids); i++ {
					k := ids[i]
					if mode == "hot" {
						k = ids[0]
					}
					if arm == 0 {
						o.lock(k)()
					} else {
						s.recLock(k)()
					}
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&b)
				retained := len(o.m)
				if arm == 1 {
					s.vols.recLocksMu.Lock()
					retained = len(s.vols.recLocks)
					s.vols.recLocksMu.Unlock()
					if retained != 0 {
						t.Fatal("map retained entries", retained)
					}
				}
				t.Logf("mode=%s rep=%d arm=%d operations=%d idle_registry=%d alloc=%d elapsed=%s", mode, rep, arm, len(ids), retained, b.TotalAlloc-a.TotalAlloc, elapsed)
			}
		}
	}
}
