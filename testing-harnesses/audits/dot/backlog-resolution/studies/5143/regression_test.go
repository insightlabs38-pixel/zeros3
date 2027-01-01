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
	"syscall"
	"testing"
	"time"
)

type oldRecLocks5143 struct {
	mu sync.Mutex
	m  map[string]chan struct{}
}

func (o *oldRecLocks5143) lock(id string) func() {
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
func TestRecordLockLifecycle5143(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for range recLockStableMax {
		s.recLock(newUUIDv7())()
	}
	count := func() int {
		s.vols.recLocksMu.Lock()
		defer s.vols.recLocksMu.Unlock()
		n := 0
		for _, m := range s.vols.recLocks {
			if m.refs.Load() > 0 {
				n++
			}
		}
		return n
	}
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
		refs := s.vols.recLocks[id].refs.Load()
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
	// The production API's once-release contract remains unchanged.
	old := s.recLock(id)
	old()
	next := s.recLock(other)
	if count() != 1 {
		t.Fatal("next independent holder")
	}
	next()
	if count() != 0 {
		t.Fatal("registry not empty")
	}
}
func TestRecordLockScale5143(t *testing.T) {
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
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5143"), "fixtures/pypi4979/events.jsonl.gz"))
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
	if n > recLockIdleMax {
		t.Fatal("actual store retained too many inactive locks", n)
	}
	// Isolate allocation/throughput cost from actual persistent batch I/O.
	ids := make([]string, 20000)
	for i := range ids {
		ids[i] = newUUIDv7()
	}
	for _, mode := range []string{"hot", "transient", "hot-after-churn"} {
		for rep := 0; rep < 5; rep++ {
			for off := 0; off < 2; off++ {
				arm := (off + rep) % 2
				o := &oldRecLocks5143{}
				// Warm the same hot slot for both. No timing around UUID creation.
				hotID := ids[0]
				if mode == "hot-after-churn" {
					hotID = ids[len(ids)-1]
				}
				if mode != "transient" {
					if arm == 0 {
						o.lock(hotID)()
					} else {
						s.recLock(hotID)()
					}
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				for i := 0; i < len(ids); i++ {
					k := ids[i]
					if mode != "transient" {
						k = hotID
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
					if retained > recLockIdleMax {
						t.Fatal("map retained too many idle entries", retained)
					}
				}
				t.Logf("mode=%s rep=%d arm=%d operations=%d idle_registry=%d alloc=%d elapsed=%s", mode, rep, arm, len(ids), retained, b.TotalAlloc-a.TotalAlloc, elapsed)
			}
		}
	}
}

// An exact extracted incumbent lock plus the unchanged RecordsCommit body.
// Runs only on separate owned scratch stores with no competing writers.
func oldRecordCommit5143(s *Store, o *oldRecLocks5143, id string, b *RecordBatch) (*RecordBatchResult, error) {
	if e := b.check(); e != nil {
		return nil, e
	}
	if s.sharedOpen {
		return nil, errors.New("records: the store is open read-only")
	}
	defer o.lock(id)()
	defer s.beginOp()()
	rd, e := s.RecordsOpen(id, 0)
	if e != nil {
		return nil, e
	}
	defer rd.Close()
	if e = rd.root.plain(b.index); e != nil {
		return nil, e
	}
	if b.Expect != 0 && b.Expect != rd.root.Gen {
		return nil, errRecordsConflict
	}
	return s.recApply(rd, b, nil)
}
func recLockCPU5143() int64 {
	var r syscall.Rusage
	if syscall.Getrusage(syscall.RUSAGE_SELF, &r) != nil {
		return -1
	}
	return (r.Utime.Sec+r.Stime.Sec)*1000000 + r.Utime.Usec + r.Stime.Usec
}
func TestRecordLockActualHot5143(t *testing.T) {
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5143"), "fixtures/pypi4979/events.jsonl.gz"))
	if e != nil {
		t.Fatal(e)
	}
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	sc := bufio.NewScanner(gz)
	var rows [][]byte
	for len(rows) < 256 && sc.Scan() {
		rows = append(rows, append([]byte(nil), sc.Bytes()...))
	}
	if e = sc.Err(); e != nil {
		t.Fatal(e)
	}
	gz.Close()
	f.Close()
	if len(rows) != 256 {
		t.Fatal(len(rows))
	}
	for rep := 0; rep < 7; rep++ {
		var contents [2][32]byte
		for off := 0; off < 2; off++ {
			arm := (rep + off) % 2
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			root, e := s.RecordsCreate("genuine hot collection commits")
			if e != nil {
				t.Fatal(e)
			}
			old := &oldRecLocks5143{}
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			cpu := recLockCPU5143()
			start := time.Now()
			for i, v := range rows {
				q := &RecordBatch{Expect: root.Gen, Ops: []RecordOp{{Op: "put", Key: fmt.Sprintf("%04d", i), Value: v}}}
				var r *RecordBatchResult
				if arm == 0 {
					r, e = oldRecordCommit5143(s, old, root.ID, q)
				} else {
					r, e = s.RecordsCommit(root.ID, q)
				}
				if e != nil {
					t.Fatal(e)
				}
				root = r.Root
			}
			elapsed := time.Since(start)
			cpu = recLockCPU5143() - cpu
			runtime.ReadMemStats(&b)
			if root.Records != 256 {
				t.Fatal(root.Records)
			}
			contents[arm] = root.Contents()
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal(v, e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			t.Logf("actual hot rep=%d arm=%d commits=%d alloc=%d elapsed=%s process_cpu_us=%d exact=true", rep, arm, len(rows), b.TotalAlloc-a.TotalAlloc, elapsed, cpu)
		}
		if contents[0] != contents[1] {
			t.Fatal("actual native content differs", rep)
		}
	}
}

func TestRecordLockBurst5143(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	const total = 8192
	ids := make([]string, total)
	u := make([]func(), total)
	for i := range total {
		ids[i] = newUUIDv7()
		u[i] = s.recLock(ids[i])
	}
	if s.vols.recLockSize.Load() != total {
		t.Fatal("active burst capped", s.vols.recLockSize.Load())
	}
	idx := recLockStableMax
	old := u[idx]
	old()
	s.vols.recLocksMu.Lock()
	_, present := s.vols.recLocks[ids[idx]]
	s.vols.recLocksMu.Unlock()
	if present {
		t.Fatal("retired exact slot remained above cache budget")
	}
	v := s.recLock(ids[idx])
	s.vols.recLocksMu.Lock()
	m := s.vols.recLocks[ids[idx]]
	if m == nil || m.refs.Load() != 1 || len(m.ch) != 1 {
		t.Fatal("stale release drained current same-ID slot")
	}
	s.vols.recLocksMu.Unlock()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if unlock, e := s.recLockFor(ctx, ids[idx]); !errors.Is(e, context.Canceled) || unlock != nil {
		t.Fatal("stale callback")
	}
	v()
	var wg sync.WaitGroup
	for i := 0; i < total; i++ {
		if i == idx {
			continue
		}
		wg.Go(func() { u[i]() })
	}
	wg.Wait()
	s.vols.recLocksMu.Lock()
	n, peak := len(s.vols.recLocks), s.vols.recLockPeak
	for _, m := range s.vols.recLocks {
		if m.refs.Load() != 0 || len(m.ch) != 0 {
			t.Fatal("retained live ref")
		}
	}
	s.vols.recLocksMu.Unlock()
	if n > recLockIdleMax || int64(n) != s.vols.recLockSize.Load() || peak > total/2 {
		t.Fatal("released burst retained", n, peak)
	}
	t.Logf("active=%d ending_idle=%d rehashed_peak=%d exact", total, n, peak)
}

func TestRecordLockStableCancel5143(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	id := newUUIDv7()
	u := s.recLock(id)
	ctx, stop := context.WithCancel(context.Background())
	entered := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		close(entered)
		v, e := s.recLockFor(ctx, id)
		if v != nil {
			v()
		}
		done <- e
	}()
	<-entered
	stop()
	if e = <-done; !errors.Is(e, context.Canceled) {
		t.Fatal("stable waiter cancellation", e)
	}
	s.vols.recLocksMu.Lock()
	m := s.vols.recLocks[id]
	s.vols.recLocksMu.Unlock()
	if m == nil || !m.stable || len(m.ch) != 1 {
		t.Fatal("stable holder identity changed")
	}
	u()
	v, e := s.recLockFor(context.Background(), id)
	if e != nil {
		t.Fatal(e)
	}
	v()
	if len(m.ch) != 0 {
		t.Fatal("stable lock not released")
	}
}

func TestRecordLockPermanentIndex5143(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	ids := make([]string, 1024)
	for i := range ids {
		ids[i] = newUUIDv7()
		s.recLock(ids[i])()
	}
	n := 0
	s.vols.recStableSlots.Range(func(k, v any) bool {
		id := k.(string)
		ch := v.(chan struct{})
		s.vols.recLocksMu.Lock()
		slot := s.vols.recLocks[id]
		s.vols.recLocksMu.Unlock()
		if slot == nil || !slot.stable || slot.ch != ch {
			t.Fatal("permanent registry identity")
		}
		n++
		return true
	})
	if n != recLockStableMax {
		t.Fatal(n)
	}
	for i := 0; i < 4096; i++ {
		s.recLock(newUUIDv7())()
	}
	for _, id := range ids[:recLockStableMax] {
		x, ok := s.vols.recStableSlots.Load(id)
		if !ok {
			t.Fatal("stable slot retired")
		}
		s.vols.recLocksMu.Lock()
		m := s.vols.recLocks[id]
		s.vols.recLocksMu.Unlock()
		if m == nil || m.ch != x.(chan struct{}) {
			t.Fatal("stable pointer changed")
		}
	}
}
