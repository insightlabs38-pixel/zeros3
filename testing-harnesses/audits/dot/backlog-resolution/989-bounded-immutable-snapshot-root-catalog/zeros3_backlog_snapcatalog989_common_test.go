package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sync"
	"syscall"
	"testing"
	"time"
)

type view989 struct {
	id, bucket string
	fp         [32]byte
	n          int
	at         func(int) snapshotRoot
}

func cpu989() int64 {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return r.Utime.Nano() + r.Stime.Nano()
}
func exactView989(v view989, d snapshotDescriptorV1) bool {
	if v.id != d.SnapshotID || v.bucket != d.SourceBucket || v.fp != graphSnapPrint(&d) {
		return false
	}
	rows := snapshotRootsOf(&d)
	if len(rows) != v.n {
		return false
	}
	for i, r := range rows {
		if v.at(i) != r {
			return false
		}
	}
	return true
}
func verifyViews989(a, b []view989) bool {
	if len(a) != len(b) {
		return false
	}
	for i, x := range a {
		y := b[i]
		if x.id != y.id || x.bucket != y.bucket || x.fp != y.fp || x.n != y.n {
			return false
		}
		for j := 0; j < x.n; j++ {
			if x.at(j) != y.at(j) {
				return false
			}
		}
	}
	return true
}
func table989(r reachabilityResult) map[[32]byte]int64 {
	m := map[[32]byte]int64{}
	for i, k := range r.tbl.keys {
		m[k] = r.tbl.lens[i]
	}
	return m
}
func TestBacklogSnapCatalog989(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_989_ROOT")
	raw, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	dense := os.Getenv("ZEROS3_989_DENSE") != ""
	small := os.Getenv("ZEROS3_989_SMALL") != ""
	if os.Getenv("ZEROS3_989_LOW_BUDGET") != "" {
		old := snapshotMemoMaxRootBytes
		snapshotMemoMaxRootBytes = 32 << 10
		t.Cleanup(func() { snapshotMemoMaxRootBytes = old })
		small = true
	}
	if os.Getenv("ZEROS3_989_PRESSURE") != "" {
		old := snapshotMemoMaxRootBytes
		snapshotMemoMaxRootBytes = 2 << 20
		t.Cleanup(func() { snapshotMemoMaxRootBytes = old })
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
	body := func(i, ep int) []byte { off := ((i%1024)*353 + ep*7919) % (len(raw) - 256); return raw[off : off+256] }
	live := map[int]int{}
	put := func(i, ep int) {
		b := body(i, ep)
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", key(i), ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
		live[i] = ep
	}
	keys, epochs := 4096, 16
	if dense {
		keys, epochs = 1024, 4
	} else if small {
		keys, epochs = 1024, 8
	}
	for i := 0; i < keys; i++ {
		if dense {
			put(4*i, 0)
		} else {
			put(2*i, 0)
		}
	}
	for ep := 0; ep < epochs; ep++ {
		if ep > 0 && dense {
			for id := range live {
				if e = s.DeleteObject("b", key(id)); e != nil {
					t.Fatal(e)
				}
				delete(live, id)
			}
			for i := 0; i < keys; i++ {
				put(4*i+ep, ep)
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
				put(2*((j*83+ep*79)%4096)+1, ep)
			}
			ids = slices.Sorted(maps.Keys(live))
			for j := 0; j < 32; j++ {
				put(ids[(j*109+ep*31)%len(ids)], ep)
			}
		}
		es, e := s.captureSnapshotEntries("b", "")
		if e != nil || len(es) != len(live) {
			t.Fatal("exact capture", e)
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
		t.Fatal("deep before reopen", e, vr.Issues)
	}
	for j, id := range slices.Sorted(maps.Keys(live)) {
		if j%53 != 0 {
			continue
		}
		ent, m, e := s.headServed("b", key(id))
		if e != nil {
			t.Fatal(e)
		}
		b, e := s.readServedRange(m, 0, ent.size)
		if e != nil || sha256.Sum256(b) != sha256.Sum256(body(id, live[id])) {
			t.Fatal("actual original body", id, e)
		}
	}
	dir := s.root
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	var views []view989
	for trial := 0; trial < 5; trial++ {
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		cpu, at := cpu989(), time.Now()
		var issues []VerifyIssue
		views, issues = scanViews989(s)
		if len(issues) != 0 {
			t.Fatal(issues)
		}
		cpu, wall := cpu989()-cpu, time.Since(at)
		runtime.ReadMemStats(&b)
		var n int
		for _, v := range views {
			n += v.n
		}
		mem, cat, tables := account989(t, s)
		t.Logf("catalog989 trial=%d snapshots=%d roots=%d charge=%d cats=%d packed_tables=%d cpu_ns=%d wall=%s alloc=%d", trial, len(views), n, mem, cat, tables, cpu, wall, b.TotalAlloc-a.TotalAlloc)
	}
	full, issues := s.scanSnapshots()
	if len(issues) > 0 || len(full) != len(views) {
		t.Fatal("full independent descriptor", issues)
	}
	for i, d := range full {
		if !exactView989(views[i], d) {
			t.Fatal("exact entire root table", i)
		}
	}
	account989(t, s)
	// Native consumers and the independent full descriptor path must agree
	// on every reachable digest and root/census result.
	rr, e := s.reachabilityScanOpts(reachOpts{dependencies: true})
	if e != nil || !rr.ok() {
		t.Fatal("native view", e, rr.Issues)
	}
	rf, e := s.reachabilityScanOpts(reachOpts{dependencies: true, fullSnapshots: true})
	if e != nil || !rf.ok() {
		t.Fatal("full snapshot scan", e, rf.Issues)
	}
	if !maps.Equal(table989(rr), table989(rf)) || !reflect.DeepEqual(rr.ReferencedManifests, rf.ReferencedManifests) || !reflect.DeepEqual(rr.ManifestSHA, rf.ManifestSHA) || rr.CurrentRootCount != rf.CurrentRootCount || rr.HistoricalRootCount != rf.HistoricalRootCount || rr.SnapshotRootCount != rf.SnapshotRootCount || rr.MultipartRootCount != rf.MultipartRootCount {
		t.Fatal("full native view/descriptor reachability differs")
	}
	saved := views
	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for range 4 {
		wg.Go(func() {
			v, issues := scanViews989(s)
			if len(issues) > 0 || !verifyViews989(saved, v) {
				errs <- fmt.Errorf("concurrent exact immutable view")
			}
		})
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Fatal(e)
	}
	account989(t, s)
	for i := len(saved) - 1; i >= 1; i-- {
		if e = s.deleteSnapshot(saved[i].id); e != nil {
			t.Fatal(e)
		}
		account989(t, s)
	}
	left, issues := scanViews989(s)
	if len(issues) > 0 || len(left) != 1 || !exactView989(left[0], full[0]) {
		t.Fatal("one survivor exact", issues)
	}
	mem, cats, packed := account989(t, s)
	t.Logf("catalog989 one_survivor charge=%d cats=%d packed=%d", mem, cats, packed)
	for i, d := range full {
		if !exactView989(saved[i], d) {
			t.Fatal("old ownership retained", i)
		}
	}
	if e = s.deleteSnapshot(saved[0].id); e != nil {
		t.Fatal(e)
	}
	left, issues = scanViews989(s)
	if len(issues) > 0 || len(left) != 0 {
		t.Fatal("all retired views", issues)
	}
	mem, cats, packed = account989(t, s)
	if mem != 0 || cats != 0 || packed != 0 {
		t.Fatal("complete memo retirement", mem, cats, packed)
	}
}
