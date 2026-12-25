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
	"strings"
	"testing"
	"time"
	"unsafe"
)

func TestBacklogSnapMemo964(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_964_ROOT")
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
	for i := 0; i < 4096; i++ {
		put(2*i, 0)
	}
	for ep := 0; ep < 16; ep++ {
		if ep > 0 {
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
		t.Logf("memo964 trial=%d snapshots=%d roots=%d memocount=%d rootbytes=%d pages=%d scan=%s alloc=%d", trial, len(sets), count, memocount, rootBytes, pages, time.Since(at), mb.TotalAlloc-ma.TotalAlloc)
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
	var rows, native, internStrings, internTuples int64
	runtime.GC()
	var ma, mb runtime.MemStats
	runtime.ReadMemStats(&ma)
	stat := time.Now()
	keys := map[string]string{}
	uuids := map[string]string{}
	catalog := map[snapshotRoot]uint32{}
	var tuples []snapshotRoot
	var vectors [][]uint32
	for _, set := range sets {
		v := make([]uint32, 0, len(set.roots))
		for _, r := range set.roots {
			rows++
			native += 64 + int64(len(r.key)+len(r.uuid))
			if k, ok := keys[r.key]; ok {
				r.key = k
			} else {
				keys[r.key] = r.key
				internStrings += int64(len(r.key))
			}
			if u, ok := uuids[r.uuid]; ok {
				r.uuid = u
			} else {
				uuids[r.uuid] = r.uuid
				internStrings += int64(len(r.uuid))
			}
			id, ok := catalog[r]
			if !ok {
				id = uint32(len(tuples))
				catalog[r] = id
				tuples = append(tuples, r)
			}
			v = append(v, id)
		}
		vectors = append(vectors, v)
	}
	runtime.ReadMemStats(&mb)
	for i, set := range sets {
		for j, id := range vectors[i] {
			if int(id) >= len(tuples) || tuples[id] != set.roots[j] {
				t.Fatal("exact tuple replay", i, j)
			}
		}
	}
	internTuples = 64*int64(len(tuples)) + internStrings + 4*rows
	t.Logf("intern964 roots=%d unique_keys=%d unique_uuids=%d unique_tuples=%d nativebytes=%d strings_only=%d tuples_plus_vectors=%d catalogalloc=%d build_verify=%s", rows, len(keys), len(uuids), len(tuples), native, 64*rows+internStrings, internTuples, mb.TotalAlloc-ma.TotalAlloc, time.Since(stat))
	// Alternative practical no-persistent-map string sharing: two sorted
	// current/previous tables, preserve exact root key/UUID/SHA and compare
	// only string headers of the newly owned table, not descriptor proof.
	type strID struct {
		p *byte
		n int
	}
	heapStrings := func(tables [][]snapshotRoot) int64 {
		seen := map[strID]bool{}
		var n int64
		for _, rows := range tables {
			for _, r := range rows {
				for _, v := range []string{r.key, r.uuid} {
					if len(v) == 0 {
						continue
					}
					k := strID{unsafe.StringData(v), len(v)}
					if !seen[k] {
						seen[k] = true
						n += int64(len(v))
					}
				}
			}
		}
		return n
	}
	original := make([][]snapshotRoot, len(sets))
	for i, v := range sets {
		original[i] = v.roots
	}
	var merged [][]snapshotRoot
	var prev []snapshotRoot
	var keyShare, uuidShare int
	start := time.Now()
	for _, set := range sets {
		rows := slices.Clone(set.roots)
		if !slices.IsSortedFunc(rows, func(a, b snapshotRoot) int { return strings.Compare(a.key, b.key) }) {
			t.Fatal("native key order")
		}
		q := 0
		for j := range rows {
			for q < len(prev) && prev[q].key < rows[j].key {
				q++
			}
			if q < len(prev) && prev[q].key == rows[j].key {
				rows[j].key = prev[q].key
				keyShare++
				if rows[j].uuid == prev[q].uuid {
					rows[j].uuid = prev[q].uuid
					uuidShare++
				}
			}
		}
		if !slices.Equal(rows, set.roots) {
			t.Fatal("exact merged root table")
		}
		merged = append(merged, rows)
		prev = rows
	}
	mergeTime := time.Since(start)
	t.Logf("merge964 keys=%d uuids=%d originalStringStarts=%d mergedStringStarts=%d estimated_rowbytes=%d merge=%s", keyShare, uuidShare, heapStrings(original), heapStrings(merged), 64*rows, mergeTime)
	runtime.KeepAlive(original)
	runtime.KeepAlive(merged)

}
