package main

import (
	"errors"
	"fmt"
	"maps"
	"runtime"
	"testing"
	"time"
)

type rowMemo1756 struct {
	stamp fileStamp
	roots []archiveRoot
}
type incidence1756 struct {
	rows        map[string]rowMemo1756
	reads, hits int
}

func (m *incidence1756) scan(s *Store) (map[archiveRoot]int, uint64, error) {
	s.vols.mu.Lock()
	at := s.vols.published
	s.vols.mu.Unlock()
	ids, e := s.rootIDs(fileTreeKind)
	if e != nil {
		return nil, 0, e
	}
	out := map[archiveRoot]int{}
	next := map[string]rowMemo1756{}
	for _, id := range ids {
		gens, e := s.FileTreeGenerations(id)
		if errors.Is(e, errNoSuchFileTree) {
			continue
		}
		if e != nil {
			return nil, 0, e
		}
		for _, g := range gens {
			key, path := volKey(id, g), s.rootPath(fileTreeKind, id, g)
			stamp := fileStampOf(path)
			if stamp == (fileStamp{}) {
				return nil, 0, errCaptureIncarnationMoved
			}
			row, ok := m.rows[key]
			if !ok || row.stamp != stamp {
				c, e := s.CaptureAt(id, g, false)
				m.reads++
				if e != nil && !errors.Is(e, errVolumeArgument) && !errors.Is(e, errNoSuchFileTree) {
					return nil, 0, e
				}
				row = rowMemo1756{stamp: stamp}
				if e == nil {
					for _, r := range c.Members {
						row.roots = append(row.roots, r.root())
					}
				}
				if fileStampOf(path) != stamp {
					return nil, 0, errCaptureIncarnationMoved
				}
			} else {
				m.hits++
			}
			next[key] = row
			for _, r := range row.roots {
				out[r]++
			}
		}
	}
	s.vols.mu.Lock()
	same := at == s.vols.published
	s.vols.mu.Unlock()
	if !same {
		return nil, 0, errCaptureInventoryMoved
	}
	m.rows = next
	return out, at, nil
}
func TestBacklogNativeCaptureIncidenceMemo1756(t *testing.T) {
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
	var series []string
	for i := range 64 {
		id := newUUIDv7()
		series = append(series, id)
		for g := range 4 {
			_, e = s.PutObject("fixture", "file", []byte(fmt.Sprint(i, "-", g)), "", nil)
			ok(e)
			q := CaptureRequest{Version: captureVersion, Series: id, Operation: newUUIDv7()}
			if g == 0 {
				q.New = true
				q.Name = "incidence"
				q.Members = []CaptureMember{{Name: "objects", Kind: "snapshot", Bucket: "fixture"}}
			}
			_, e = s.CaptureTake(q, func() {})
			ok(e)
		}
		// real unrelated immutable tree roots
		_, e = s.FileTreeCreate()
		ok(e)
	}
	m := &incidence1756{}
	check := func(label string) {
		var a, b, r1, r2 runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&a)
		start := time.Now()
		want, at, e := s.captureRetireInventory()
		ok(e)
		stock := time.Since(start)
		runtime.ReadMemStats(&b)
		m.reads, m.hits = 0, 0
		runtime.GC()
		runtime.ReadMemStats(&r1)
		start = time.Now()
		got, bt, e := m.scan(s)
		ok(e)
		dt := time.Since(start)
		runtime.ReadMemStats(&r2)
		if at != bt || !maps.Equal(want, got) {
			t.Fatal("incidence", label)
		}
		t.Logf("incidence1756 phase=%s records=%d reads=%d hits=%d stock_ns=%d memo_ns=%d stock_alloc=%d memo_alloc=%d", label, len(m.rows), m.reads, m.hits, stock.Nanoseconds(), dt.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, r2.TotalAlloc-r1.TotalAlloc)
	}
	check("cold")
	check("warm")
	// A typed publication outside captures invalidates epoch, but no old
	// immutable capture descriptor must be reparsed.
	for range 16 {
		_, e = s.FileTreeCreate()
		ok(e)
	}
	check("ordinary-publish")
	a, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Name: "alias", Operation: newUUIDv7(), Of: series[0] + "@1"}, func() {})
	ok(e)
	check("alias")
	r, e := s.CapturePrune(series[0], 1)
	ok(e)
	if r.Captures != 3 {
		t.Fatal(r)
	}
	check("prune")
	if c, e := s.CaptureAt(a.Series, 1, true); e != nil || len(c.Missing) != 0 {
		t.Fatal(c, e)
	}
	_, e = s.PutObject("fixture", "file", []byte("new"), "", nil)
	ok(e)
	_, e = s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series[1], Operation: newUUIDv7()}, func() {})
	ok(e)
	check("new-capture")
	prior := m.rows[volKey(series[2], 1)].stamp
	_, e = s.CaptureDelete(series[2])
	ok(e)
	_, e = s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series[2], New: true, Name: "recreated", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "objects", Kind: "snapshot", Bucket: "fixture"}}}, func() {})
	ok(e)
	check("recreated-same-id")
	if m.rows[volKey(series[2], 1)].stamp == prior {
		t.Fatal("recreation did not change native stamp")
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
