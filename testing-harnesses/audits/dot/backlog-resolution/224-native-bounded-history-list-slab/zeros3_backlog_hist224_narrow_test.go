package main

import (
	"bytes"
	"fmt"
	"reflect"
	"runtime"
	"sync"
	"testing"
	"time"
)

func hist224Create(t *testing.T, s *Store, depth int, nkeys int) map[string][]*historyVersionEntry {
	t.Helper()
	expect := map[string][]*historyVersionEntry{}
	for k := 0; k < nkeys; k++ {
		key := fmt.Sprintf("series/%02d", k)
		for v := 0; v <= depth; v++ {
			b := []byte(fmt.Sprintf("archive key=%d version=%d", k, v))
			if _, e := seal199Put(s, "b", key, b, "application/octet-stream", nil); e != nil {
				t.Fatal(e)
			}
		}
		rows, _, e := s.ListVersions("b", key)
		if e != nil || len(rows) != depth {
			t.Fatal(key, e, len(rows))
		}
		expect[key] = rows
	}
	return expect
}
func hist224Capture(t *testing.T, s *Store) *nsCapture {
	t.Helper()
	s.commitMu.Lock()
	defer s.commitMu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	ov, release, e := s.nsObjectView("")
	if e != nil {
		t.Fatal(e)
	}
	defer release()
	hv, releaseH, e := s.nsHistoryView("")
	if e != nil {
		t.Fatal(e)
	}
	defer releaseH()
	return s.nsCaptureLocked(ov, hv)
}
func TestBacklogHist224ReadOnly(t *testing.T) {
	for _, depth := range []int{1, 8, 32, 128, 256, 512} {
		t.Run(fmt.Sprint(depth), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			const nkeys = 8
			expect := hist224Create(t, s, depth, nkeys)
			if e = s.nsConsolidate(true); e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			c := hist224Capture(t, s)
			defer c.release()
			for key, want := range expect {
				s.mu.Lock()
				_, _, disk, e := s.histSourceCK(nsKey("b", key))
				s.mu.Unlock()
				if e != nil || !disk {
					t.Fatal("expected persisted", key, e)
				}
				got, _, e := s.ListVersions("b", key)
				if e != nil || !reflect.DeepEqual(want, got) {
					t.Fatal("LIST exact", key, e)
				}
				got, e = c.history(nsKey("b", key))
				if e != nil || !reflect.DeepEqual(want, got) {
					t.Fatal("capture exact", key, e)
				}
			}
			for rep := 0; rep < 4; rep++ {
				for _, capture := range []bool{rep%2 == 0, rep%2 != 0} {
					n := 2048
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					for i := 0; i < n; i++ {
						key := fmt.Sprintf("series/%02d", i%nkeys)
						var rows []*historyVersionEntry
						if capture {
							rows, e = c.history(nsKey("b", key))
						} else {
							rows, _, e = s.ListVersions("b", key)
						}
						if e != nil || len(rows) != depth || rows[depth-1].seq != expect[key][depth-1].seq {
							t.Fatal(e)
						}
					}
					elapsed := time.Since(at)
					runtime.ReadMemStats(&z)
					t.Logf("depth=%d rep=%d capture=%t ops=%d wall=%s alloc=%d mallocs=%d", depth, rep, capture, n, elapsed, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
				}
			}
			// A mutable history first touch, prune and reopen must remain stock. Old
			// capture and prior LIST remain independent and exact throughout.
			keep := 1
			for key, want := range expect {
				if _, e = seal199Put(s, "b", key, []byte("new current"), "application/octet-stream", nil); e != nil {
					t.Fatal(e)
				}
				pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: key, KeepLast: &keep})
				if e != nil {
					t.Fatal(e)
				}
				if e = s.ApplyHistoryPrune(&pr); e != nil {
					t.Fatal(e)
				}
				got, e := c.history(nsKey("b", key))
				if e != nil || !reflect.DeepEqual(want, got) {
					t.Fatal("old capture changed", e)
				}
			}
			c.release()
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			for key := range expect {
				rows, _, e := s.ListVersions("b", key)
				if e != nil || len(rows) != 1 {
					t.Fatal(key, e, len(rows))
				}
				_, m, e := s.headServed("b", key)
				if e != nil {
					t.Fatal(e)
				}
				b, e := s.readServedRange(m, 0, m.man.TotalLength)
				if e != nil || !bytes.Equal(b, []byte("new current")) {
					t.Fatal(e)
				}
			}
			p, e := s.Verify(true)
			if e != nil || !p.OK() {
				t.Fatal(e, p.Issues)
			}
		})
	}
}
func TestBacklogHist224ConcurrentCapture(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	expect := hist224Create(t, s, 128, 8)
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	c := hist224Capture(t, s)
	defer c.release()
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < 256; i++ {
				key := fmt.Sprintf("series/%02d", (i+w)%8)
				got, e := c.history(nsKey("b", key))
				if e != nil || !reflect.DeepEqual(expect[key], got) {
					t.Error("capture changed", key, e)
					return
				}
				rows, _, e := s.ListVersions("b", key)
				if e != nil || len(rows) == 0 {
					t.Error("current versions", e)
					return
				}
			}
		}(w)
	}
	for i := 0; i < 32; i++ {
		key := fmt.Sprintf("series/%02d", i%8)
		if _, e = seal199Put(s, "b", key, []byte(fmt.Sprintf("new %d", i)), "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	wg.Wait()
	p, e := s.Verify(true)
	if e != nil || !p.OK() {
		t.Fatal(e, p.Issues)
	}
}
