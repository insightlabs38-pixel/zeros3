package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"runtime/metrics"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func (s *Store) stockListVersions993(bucket, key string) ([]*historyVersionEntry, *objectEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var cur *objectEntry
	var err error
	if _, ok := s.buckets[bucket]; ok {
		if cur, err = s.objFind(bucket, key); err != nil {
			return nil, nil, err
		}
	}
	ck := nsKey(bucket, key)
	rows, payload, disk, err := s.histSourceCK(ck)
	if err != nil {
		return nil, nil, err
	}
	if disk {
		// The decoder owns this pointer slice; only overlays need copying.
		rows, err = s.ns.hist.g.decodeHistory(payload)
		if err != nil {
			return nil, nil, s.ns.fail(err)
		}
	} else {
		rows = append([]*historyVersionEntry(nil), rows...)
	}
	// Use the same comparator and sorting method as the old path.
	sort.Slice(rows, func(i, j int) bool { return rows[i].seq < rows[j].seq })
	return rows, cur, nil
}

func listPut993(s *Store, key string, b []byte) error {
	done := s.beginOp()
	defer done()
	ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
	if e == nil {
		_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
	}
	return e
}
func listCPU993() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

func TestBacklogListDisk993(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_993_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	body := func(i int) []byte { off := (i % 64) * 2017; return raw[off : off+1024] }
	workers := 4
	if v := os.Getenv("ZEROS3_993_WORKERS"); v != "" {
		n, e := strconv.Atoi(v)
		if e != nil || n < 1 || n > 4 {
			t.Fatal("workers", v)
		}
		workers = n
	}
	wide := 4096
	if os.Getenv("ZEROS3_993_SMALL") != "" {
		wide = 128
	}
	for _, n := range []int{1, 64, wide} {
		k := fmt.Sprint("history/", n)
		for j := 0; j <= n; j++ {
			if e = listPut993(s, k, body(j)); e != nil {
				t.Fatal(e)
			}
		}
	}
	if e = listPut993(s, "probe", body(0)); e != nil {
		t.Fatal(e)
	}
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	for _, n := range []int{1, 64, wide} {
		k := fmt.Sprint("history/", n)
		s.mu.Lock()
		_, _, disk, e := s.histSourceCK(nsKey("b", k))
		s.mu.Unlock()
		if e != nil || !disk {
			t.Fatal("not actual persisted row", k, e)
		}
		want, cur, e := s.stockListVersions993("b", k)
		if e != nil || len(want) != n {
			t.Fatal(e, len(want))
		}
		got, c, e := s.ListVersions("b", k)
		if e != nil || !reflect.DeepEqual(want, got) || !reflect.DeepEqual(cur, c) {
			t.Fatal("exact persisted", k, e)
		}
		if os.Getenv("ZEROS3_993_SMALL") != "" || os.Getenv("ZEROS3_993_WIDE_ONLY") != "" && n != wide {
			continue
		}
		methods := []func(string, string) ([]*historyVersionEntry, *objectEntry, error){s.stockListVersions993, s.ListVersions}
		reps := 64
		if n == wide {
			reps = 16
		}
		for trial := 0; trial < 6; trial++ {
			for j := 0; j < 2; j++ {
				arm := (j + trial) % 2
				runtime.GC()
				var ma, mb runtime.MemStats
				runtime.ReadMemStats(&ma)
				var progress atomic.Int64
				start := make(chan struct{})
				done := make(chan struct{})
				fail := make(chan error, 5)
				var probes []int64
				var observedPeak uint64
				var wg sync.WaitGroup
				wg.Go(func() {
					<-start
					for {
						select {
						case <-done:
							return
						default:
						}
						at := time.Now()
						_, e := s.lookupObject("b", "probe")
						if e != nil {
							fail <- e
							return
						}
						probes = append(probes, time.Since(at).Nanoseconds())
						progress.Add(1)
						if n == wide {
							sample := [...]metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
							metrics.Read(sample[:])
							observedPeak = max(observedPeak, sample[0].Value.Uint64())
						}
						time.Sleep(20 * time.Microsecond)
					}
				})
				var readers sync.WaitGroup
				for range workers {
					readers.Go(func() {
						<-start
						for range reps {
							got, c, e := methods[arm]("b", k)
							if e != nil || len(got) != len(want) || c.manifestUUID != cur.manifestUUID {
								fail <- fmt.Errorf("concurrent result %v", e)
								return
							}
						}
					})
				}
				cpu, at := listCPU993(), time.Now()
				close(start)
				readers.Wait()
				wall, used := time.Since(at), listCPU993()-cpu
				close(done)
				wg.Wait()
				close(fail)
				for e := range fail {
					t.Fatal(e)
				}
				runtime.ReadMemStats(&mb)
				sort.Slice(probes, func(i, j int) bool { return probes[i] < probes[j] })
				var p50, p95, p99 int64
				if len(probes) > 0 {
					p50 = probes[(len(probes)-1)/2]
					p95 = probes[(len(probes)-1)*95/100]
					p99 = probes[(len(probes)-1)*99/100]
				}
				t.Logf("listdisk993 size=%d trial=%d arm=%d workers=%d reads=%d cpu_ns=%d wall_ns=%d alloc=%d probes=%d p50_ns=%d p95_ns=%d p99_ns=%d sampled_heap_objects_peak=%d before_heap=%d", n, trial, arm, workers, workers*reps, used.Nanoseconds(), wall.Nanoseconds(), mb.TotalAlloc-ma.TotalAlloc, progress.Load(), p50, p95, p99, observedPeak, ma.HeapAlloc)
			}
		}
	}
	// A persisted immutable history must remain exact under repeated unrelated
	// native updates and consolidation, and calls may retain private decoded rows.
	key := fmt.Sprint("history/", wide)
	want, cur, e := s.stockListVersions993("b", key)
	if e != nil {
		t.Fatal(e)
	}
	fail := make(chan error, 4)
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			for range 32 {
				a, c, e := s.ListVersions("b", key)
				if e != nil || !reflect.DeepEqual(a, want) || !reflect.DeepEqual(c, cur) {
					fail <- fmt.Errorf("generation transition: %v", e)
					return
				}
			}
		})
	}
	wg.Go(func() {
		for i := 1; i <= 12; i++ {
			if e := listPut993(s, "probe", body(i)); e != nil {
				fail <- e
				return
			}
			if e := s.nsConsolidate(true); e != nil {
				fail <- e
				return
			}
		}
	})
	wg.Wait()
	close(fail)
	for e := range fail {
		t.Fatal(e)
	}
	if e = listPut993(s, key, body(31)); e != nil {
		t.Fatal(e)
	}
	if len(want) != wide || cur == nil {
		t.Fatal("private snapshot changed")
	}
	got, c, e := s.ListVersions("b", key)
	if e != nil || len(got) != wide+1 || c.manifestUUID == cur.manifestUUID {
		t.Fatal("new current", e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(s.root)
	if e != nil {
		t.Fatal(e)
	}
	a, z, e := s.ListVersions("b", key)
	if e != nil || !reflect.DeepEqual(a, got) || !reflect.DeepEqual(z, c) {
		t.Fatal("reopen", e)
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("deep", e, vr.Issues)
	}
}
