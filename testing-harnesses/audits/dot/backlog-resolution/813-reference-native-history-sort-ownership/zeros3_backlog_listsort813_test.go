package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"sync"
	"syscall"
	"testing"
	"time"
)

func (s *Store) stockListVersions813(bucket, key string) ([]*historyVersionEntry, *objectEntry, error) {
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

func (s *Store) captureListVersions813(bucket, key string) ([]*historyVersionEntry, *objectEntry, error) {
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
	return rows, cur, nil
}

func listSort813(rows []*historyVersionEntry) {
	for i := 1; i < len(rows); i++ {
		if rows[i].seq < rows[i-1].seq {
			sort.Slice(rows, func(i, j int) bool { return rows[i].seq < rows[j].seq })
			return
		}
	}
}
func listPut813(s *Store, key string, b []byte) error {
	done := s.beginOp()
	defer done()
	ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
	if e == nil {
		_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
	}
	return e
}
func listCPU813() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogListSort813(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_813_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 1<<20 {
		t.Fatal(e)
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	body := func(i int) []byte { off := (i % 64) * 2017; return raw[off : off+1024] }
	wide := 2048
	if os.Getenv("ZEROS3_813_SMALL") != "" {
		wide = 128
	}
	for _, n := range []int{1, 8, 64, wide} {
		key := fmt.Sprint("series/", n)
		for j := 0; j <= n; j++ {
			if e = listPut813(s, key, body(j)); e != nil {
				t.Fatal(e)
			}
		}
	}
	type req struct {
		rows []*historyVersionEntry
		cur  *objectEntry
		err  error
	}
	methods := []func(string) ([]*historyVersionEntry, *objectEntry, error){
		func(k string) ([]*historyVersionEntry, *objectEntry, error) { return s.stockListVersions813("b", k) },
		func(k string) ([]*historyVersionEntry, *objectEntry, error) {
			r, c, e := s.captureListVersions813("b", k)
			if e == nil {
				sort.Slice(r, func(i, j int) bool { return r[i].seq < r[j].seq })
			}
			return r, c, e
		},
		func(k string) ([]*historyVersionEntry, *objectEntry, error) {
			r, c, e := s.captureListVersions813("b", k)
			if e == nil {
				listSort813(r)
			}
			return r, c, e
		},
		func(k string) ([]*historyVersionEntry, *objectEntry, error) { return s.captureListVersions813("b", k) },
	}
	check := func(k string) req {
		t.Helper()
		r, c, e := s.ListVersions("b", k)
		if e != nil {
			t.Fatal(e)
		}
		w := req{r, c, e}
		for _, f := range methods {
			a, b, e := f(k)
			if e != nil || !reflect.DeepEqual(r, a) || !reflect.DeepEqual(c, b) {
				t.Fatal("oracle mismatch", k, e)
			}
		}
		return w
	}
	for phase := 0; phase < 2; phase++ {
		if phase == 1 {
			if e = s.nsConsolidate(true); e != nil {
				t.Fatal(e)
			}
		}
		for _, n := range []int{1, 8, 64, wide} {
			k := fmt.Sprint("series/", n)
			w := check(k)
			if len(w.rows) != n {
				t.Fatal("wrong width", n, len(w.rows))
			}
			s.mu.Lock()
			_, _, disk, e := s.histSourceCK(nsKey("b", k))
			s.mu.Unlock()
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("list813 geometry phase=%d width=%d disk=%v", phase, n, disk)
			loops := 128
			if n >= wide {
				loops = 16
			}
			for rep := 0; rep < 6; rep++ {
				for j := 0; j < 4; j++ {
					m := (j + rep) % 4
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					cpu := listCPU813()
					var got req
					for x := 0; x < loops; x++ {
						got.rows, got.cur, got.err = methods[m](k)
						if got.err != nil {
							t.Fatal(got.err)
						}
					}
					elapsed, used := time.Since(start), listCPU813()-cpu
					runtime.ReadMemStats(&b)
					if !reflect.DeepEqual(w, got) {
						t.Fatal("exact rows", k)
					}
					t.Logf("list813 phase=%d width=%d rep=%d mode=%d calls=%d wall=%s cpu=%s alloc=%d", phase, n, rep, m, loops, elapsed, used, b.TotalAlloc-a.TotalAlloc)
				}
			}
		}
	}
	hot := fmt.Sprint("series/", wide)
	before := check(hot)
	captured, c, e := s.captureListVersions813("b", hot)
	if e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	for j := 0; j < 3; j++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 24; i++ {
				r, cur, e := methods[2](hot)
				if e != nil || cur == nil || len(r) < wide {
					t.Error("concurrent snapshot", e, len(r))
					return
				}
				for j := 1; j < len(r); j++ {
					if r[j].seq < r[j-1].seq {
						t.Error("sequence")
						return
					}
				}
			}
		}()
	}
	for i := 0; i < 16; i++ {
		if e = listPut813(s, hot, body(i+9)); e != nil {
			t.Fatal(e)
		}
	}
	wg.Wait()
	sort.Slice(captured, func(i, j int) bool { return captured[i].seq < captured[j].seq })
	if !reflect.DeepEqual(before, req{captured, c, nil}) {
		t.Fatal("private capture mutated")
	}
	after := check(hot)
	if len(after.rows) != wide+16 {
		t.Fatal("version append", len(after.rows))
	}
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s = nil
	s, e = OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(after, check(hot)) {
		t.Fatal("exact reopen")
	}
	if p, e := s.Verify(true); e != nil || !p.OK() {
		t.Fatal(e, p.Issues)
	}
	// Differential fallback preserves prior sort result even with nonascending test-only rows.
	x := append([]*historyVersionEntry(nil), before.rows...)
	for i, j := 0, len(x)-1; i < j; i, j = i+1, j-1 {
		x[i], x[j] = x[j], x[i]
	}
	y := append([]*historyVersionEntry(nil), x...)
	sort.Slice(x, func(i, j int) bool { return x[i].seq < x[j].seq })
	listSort813(y)
	if !reflect.DeepEqual(x, y) {
		t.Fatal("fallback differs")
	}
}
