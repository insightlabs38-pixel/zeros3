package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
	"unsafe"
)

func TestBacklogSnapMemo967(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_967_ROOT")
	raw, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	s.setRepMode(repModeOff)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	if e = s.enableSnapshotPages(); e != nil {
		t.Fatal(e)
	}
	key := func(id int) string { return fmt.Sprintf("family/%04d/obj-%05d", id/256, id) }
	body := func(id, ep int) []byte {
		off := ((id%1024)*353 + ep*7919) % (len(raw) - 256)
		return raw[off : off+256]
	}
	live := map[int]int{}
	put := func(id, ep int) {
		b := body(id, ep)
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", key(id), ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
		live[id] = ep
	}
	dense := os.Getenv("ZEROS3_967_DENSE") != ""
	keys := 4096
	if dense {
		keys = 512
	}
	if os.Getenv("ZEROS3_967_RACE_SMALL") != "" {
		keys = min(keys, 1024)
	}
	for i := 0; i < keys; i++ {
		put(2*i, 0)
	}
	iterations := 16
	if dense {
		iterations = 4
	}
	if os.Getenv("ZEROS3_967_RACE_SMALL") != "" {
		iterations = min(iterations, 8)
	}
	for ep := 0; ep < iterations; ep++ {
		if ep > 0 && dense {
			for id := range live {
				if e = s.DeleteObject("b", key(id)); e != nil {
					t.Fatal(e)
				}
				delete(live, id)
			}
			for i := 0; i < keys; i++ {
				put(10000*ep+i, ep)
			}
		} else if ep > 0 {
			ids := slices.Sorted(maps.Keys(live))
			for j := 0; j < 32; j++ {
				id := ids[(j*127+ep*31)%len(ids)]
				if _, ok := live[id]; !ok {
					continue
				}
				if e = s.DeleteObject("b", key(id)); e != nil {
					t.Fatal(e)
				}
				delete(live, id)
			}
			add := 48
			if ep%2 == 0 {
				add = 16
			}
			for j := 0; j < add; j++ {
				id := 2*((j*83+ep*79)%4096) + 1
				put(id, ep)
			}
			ids = slices.Sorted(maps.Keys(live))
			for j := 0; j < 32; j++ {
				put(ids[(j*109+ep*31)%len(ids)], ep)
			}
		}
		es, e := s.captureSnapshotEntries("b", "")
		if e != nil || len(es) != len(live) {
			t.Fatal("snapshot census", ep, len(es), len(live), e)
		}
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: es}
		if e = s.publishSnapshot(d); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("native deep", e, vr.Issues)
	}
	for j, id := range slices.Sorted(maps.Keys(live)) {
		if j%53 != 0 {
			continue
		}
		ent, sm, e := s.headServed("b", key(id))
		if e != nil {
			t.Fatal(e)
		}
		v, e := s.readServedRange(sm, 0, ent.size)
		if e != nil || sha256.Sum256(v) != sha256.Sum256(body(id, live[id])) {
			t.Fatal("original body", id, e)
		}
	} // Native proof before every memo reuse remains in scanSnapshotRoots.
	dir := s.root
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	var sets []snapshotRootSet
	for trial := 0; trial < 3; trial++ {
		runtime.GC()
		var ma, mb runtime.MemStats
		runtime.ReadMemStats(&ma)
		at := time.Now()
		var issues []VerifyIssue
		sets, issues = s.scanSnapshotRoots()
		if len(issues) > 0 {
			t.Fatal(issues)
		}
		runtime.ReadMemStats(&mb)
		var count int
		for _, ss := range sets {
			count += len(ss.roots)
		}
		s.snapMemoMu.Lock()
		rootBytes := s.snapRootBytes
		pages := s.snapMemoPages
		memocount := len(s.snapMemo)
		s.snapMemoMu.Unlock()
		t.Logf("memo967 trial=%d snapshots=%d roots=%d memocount=%d rootbytes=%d pages=%d scan=%s alloc=%d", trial, len(sets), count, memocount, rootBytes, pages, time.Since(at), mb.TotalAlloc-ma.TotalAlloc)
	}
	full, issues := s.scanSnapshots()
	if len(issues) > 0 || len(full) != len(sets) {
		t.Fatal("full descriptor", len(full), len(sets), issues)
	}
	for i, sn := range full {
		if sn.SnapshotID != sets[i].id || !slices.Equal(snapshotRootsOf(&sn), sets[i].roots) {
			t.Fatal("exact native memo roots", i)
		}
	}
	if os.Getenv("ZEROS3_967_DIRECT_COST") != "" {
		runSnapShareCost967(t, full)
	}
	type strID struct {
		p *byte
		n int
	}
	rootsBytes := func(tables []snapshotRootSet) (int64, int64) {
		seen := map[strID]bool{}
		var stringsBytes, rows int64
		for _, set := range tables {
			for _, r := range set.roots {
				rows++
				for _, v := range []string{r.key, r.uuid} {
					if len(v) == 0 {
						continue
					}
					k := strID{unsafe.StringData(v), len(v)}
					if !seen[k] {
						seen[k] = true
						stringsBytes += int64(len(v))
					}
				}
			}
		}
		return rows, stringsBytes
	}
	rows, stringsBytes := rootsBytes(sets)
	t.Logf("actual967 geometry=%s roots=%d rowbytes=%d stringBacking=%d estimate=%d", os.Getenv("ZEROS3_967_DENSE"), rows, rows*64, stringsBytes, rows*64+stringsBytes)
	// The actual returned root tables are immutable and remain exact across
	// independent reads and cache replacement. No model-generated memo.
	saved := sets
	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for i := 0; i < 4; i++ {
		wg.Go(func() {
			got, issues := s.scanSnapshotRoots()
			if len(issues) > 0 || len(got) != len(saved) {
				errs <- fmt.Errorf("concurrent roots count")
				return
			}
			for j := range got {
				if got[j].id != saved[j].id || !slices.Equal(got[j].roots, saved[j].roots) {
					errs <- fmt.Errorf("concurrent exact roots")
					return
				}
			}
		})
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Fatal(e)
	}
	lastID := sets[len(sets)-1].id
	if e = s.deleteSnapshot(lastID); e != nil {
		t.Fatal(e)
	}
	next, issues := s.scanSnapshotRoots()
	if len(issues) > 0 || len(next) != len(saved)-1 {
		t.Fatal("delete next", len(next), issues)
	}
	for j := range next {
		if next[j].id != saved[j].id || !slices.Equal(next[j].roots, saved[j].roots) {
			t.Fatal("surviving exact tables")
		}
	}
	// Holding saved tables across native memo removal is safe; read values
	// against independent complete descriptor tables from before deletion.
	for j, sn := range full {
		if sn.SnapshotID != saved[j].id || !slices.Equal(snapshotRootsOf(&sn), saved[j].roots) {
			t.Fatal("previous immutable table after memo replacement")
		}
	}
	s.snapMemoMu.Lock()
	var expected int64
	for _, m := range s.snapMemo {
		expected += m.rootBytes
	}
	actual := s.snapRootBytes
	s.snapMemoMu.Unlock()
	if expected != actual {
		t.Fatal("conservative memo accounting", expected, actual)
	}
	runtime.KeepAlive(saved)
	runtime.KeepAlive(next)
}
