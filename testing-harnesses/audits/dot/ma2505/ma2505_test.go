package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA2505PageSweepMemoryAndLiveSet(t *testing.T) {
	g1CDCSpecific(t, "layout")
	defer func() { ma2499LowMemory = false; ma2500HashOnly = false; ma2499Observe = nil }()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.enableSnapshotPages())
	const keys, generations = 8192, 12
	put := func(i, g int) {
		k := fmt.Sprintf("key-%07d", i)
		_, e := s.PutObject("b", k, []byte(fmt.Sprintf("value-%d-%d", i, g)), "text/plain", nil)
		mustOK(t, e)
	}
	for i := range keys {
		put(i, 0)
	}
	var ids []string
	for g := range generations {
		if g != 0 {
			for j := range 32 {
				put((g*17+j*256)%keys, g)
			}
		}
		rows, e := s.captureSnapshotEntries("b", "")
		mustOK(t, e)
		if len(rows) != keys {
			t.Fatal("wrong snapshot row count", len(rows))
		}
		id := newUUIDv7()
		mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
			CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: rows}))
		ids = append(ids, id)
	}
	for _, i := range []int{0, 2, 4, 6, 8, 10} {
		mustOK(t, s.deleteSnapshot(ids[i]))
	}
	mustOK(t, s.Close())
	var baseline snapshotPagesGCReport
	for rep := range 4 {
		for j := range 3 {
			mode := (rep + j) % 3
			ma2499LowMemory = mode == 2
			ma2500HashOnly = ma2499LowMemory
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			kept := 0
			hashes := ma2500Hashed.Load()
			ma2499Observe = func(xs []snapshotDescriptorV1) { kept = len(xs) }
			start := time.Now()
			r, e := sweepSnapshotPages(dir, false)
			ns := time.Since(start).Nanoseconds()
			runtime.ReadMemStats(&b)
			ma2499Observe = nil
			mustOK(t, e)
			if r.Live == 0 || r.Candidates == 0 || r.Removed != 0 {
				t.Fatalf("unexpected dry-run: %+v", r)
			}
			if baseline.Live == 0 {
				baseline = r
			} else if baseline != r {
				t.Fatal("changed sweep report")
			}
			if (mode == 2 && kept != 0) || (mode < 2 && kept != generations/2) {
				t.Fatal("incomplete compare", mode, kept)
			}
			if n := ma2500Hashed.Load() - hashes; (mode == 2 && n != generations/2) || (mode < 2 && n != 0) {
				t.Fatal("portable-hash mode did not match", mode, n)
			}
			t.Logf("MA2505 row rep=%d mode=%d ns=%d bytes=%d kept=%d live=%d candidates=%d files_bytes=%d", rep, mode, ns, b.TotalAlloc-a.TotalAlloc, kept, r.Live, r.Candidates, r.Bytes)
		}
	}
	for arm := range 2 {
		ma2499LowMemory = arm == 1
		ma2500HashOnly = ma2499LowMemory
		ma2499Observe = func(xs []snapshotDescriptorV1) {
			runtime.GC()
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			runtime.KeepAlive(xs)
			t.Logf("MA2505 retention mode=%d kept=%d heap=%d", arm, len(xs), m.HeapAlloc)
		}
		r, e := sweepSnapshotPages(dir, false)
		mustOK(t, e)
		if r != baseline {
			t.Fatal("changed retained-page report")
		}
	}
	ma2499Observe = nil
	// A malformed root must block even a requested sweep; only our fixture is touched.
	bad := filepath.Join(dir, "snapshots", "unknown-filename")
	mustOK(t, os.WriteFile(bad, []byte("controlled invalid descriptor"), 0600))
	var errorsSeen []string
	for arm := range 2 {
		ma2499LowMemory = arm == 1
		ma2500HashOnly = ma2499LowMemory
		r, e := sweepSnapshotPages(dir, true)
		if e == nil || r.Removed != 0 {
			t.Fatal("fail-closed check did not hold")
		}
		errorsSeen = append(errorsSeen, e.Error())
	}
	if !reflect.DeepEqual(errorsSeen[:1], errorsSeen[1:]) {
		t.Fatal("issue order or message differs")
	}
	mustOK(t, os.Remove(bad))
	ma2499LowMemory = true
	ma2500HashOnly = true
	after, e := sweepSnapshotPages(dir, true)
	mustOK(t, e)
	if after.Removed != baseline.Candidates || after.Bytes != baseline.Bytes || after.Live != baseline.Live {
		t.Fatal("apply failed to match accepted set")
	}
	after, e = sweepSnapshotPages(dir, false)
	mustOK(t, e)
	if after.Candidates != 0 || after.Live != baseline.Live {
		t.Fatal("survivors differ after sweep")
	}
}
