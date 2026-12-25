package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

type ownerRef1081 struct {
	len    int64
	counts [3][numScopes]int
}

func ownerAdd1081(t *testing.T, m map[string]ownerRef1081, scope rootScope, bucket string, refs []chunkRef) {
	t.Helper()
	i := int(bucket[0] - 'a')
	if i < 0 || i >= 3 {
		t.Fatal("unrecognized fixture bucket")
	}
	for _, r := range refs {
		v, ok := m[r.SHA256]
		if ok && v.len != r.Length {
			t.Fatal("length identity")
		}
		v.len = r.Length
		v.counts[i][scope]++
		m[r.SHA256] = v
	}
}
func TestBacklogOwnerRetire1081(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1081_ROOT")
	src, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	put := func(b, k string, off, n int) {
		if _, e = s.PutObject(b, k, src[off:off+n], "", nil); e != nil {
			t.Fatal(e)
		}
	}
	for i, b := range []string{"a", "b", "c"} {
		if e = s.CreateBucket(b); e != nil {
			t.Fatal(e)
		}
		for j := 0; j < 24; j++ {
			off := (i*24 + j) * 8192
			if j%4 == 0 {
				off = j * 8192
			}
			put(b, fmt.Sprintf("p/%02d", j), off, 8192)
		}
	}
	for i, b := range []string{"a", "b", "c"} {
		entries, e := s.captureSnapshotEntries(b, "p")
		if e != nil {
			t.Fatal(e)
		}
		if e = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: b, SourcePrefix: "p", Entries: entries}); e != nil {
			t.Fatal(e)
		}
		for j := 0; j < 6; j++ {
			put(b, fmt.Sprintf("p/%02d", j), 300*4096+(i*6+j)*8192, 8192)
		}
		// New current roots absent from the older snapshot; some payloads are genuinely current-only.
		for j := 0; j < 4; j++ {
			put(b, fmt.Sprintf("new/%02d", j), 500*4096+(i*4+j)*8192, 8192)
		}
		id, e := s.CreateMultipartUpload(b, "pending", "", nil)
		if e != nil {
			t.Fatal(e)
		}
		for j := 0; j < 2; j++ {
			off := 700*4096 + (i*2+j)*16384
			body := src[off : off+16384]
			ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), noObject: true})
			if e != nil {
				t.Fatal(e)
			}
			if _, e = s.commitPart(b, "pending", id, j+1, ing); e != nil {
				t.Fatal(e)
			}
		}
	}
	s.Close()
	s = nil
	co := defaultCompactOptions()
	co.TargetBytes, co.MinBytes, co.Compress = 32768, 1, false
	if _, e = compactStore(dir, co); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	oracle := func() map[string]ownerRef1081 {
		out := map[string]ownerRef1081{}
		add := func(scope rootScope, b, id string, sum [32]byte) {
			m, e := s.readVerifiedManifest(id, sum)
			if e != nil {
				t.Fatal(e)
			}
			ownerAdd1081(t, out, scope, b, m.Chunks)
		}
		cur, e := s.snapshotNamespace()
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range cur {
			add(scopeCurrent, r.bucket, r.entry.manifestUUID, r.entry.manifestSHA256)
		}
		hist, e := s.snapshotHistory()
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range hist {
			add(scopeHistory, r.bucket, r.entry.manifestUUID, r.entry.manifestSHA256)
		}
		snaps, e := s.listSnapshots()
		if e != nil {
			t.Fatal(e)
		}
		for _, d := range snaps {
			for _, r := range d.Entries {
				sum, e := decodeHexSHA256(r.ManifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				add(scopeSnapshot, d.SourceBucket, r.ManifestUUID, sum)
			}
		}
		for _, u := range s.snapshotUploads() {
			for _, r := range u.parts {
				refs, e := s.multipartPageRefs(r.pages, r.chunks, r.size)
				if e != nil {
					t.Fatal(e)
				}
				ownerAdd1081(t, out, scopeMultipart, u.bucket, refs)
			}
		}
		return out
	}
	run := func(volume bool) {
		got := map[string]ownerRef1081{}
		otherRoots := 0
		rr, e := s.reachabilityScanOpts(reachOpts{obs: func(scope rootScope, bucket, key string, refs []chunkRef) {
			if bucket != "a" && bucket != "b" && bucket != "c" {
				otherRoots++
				return
			}
			ownerAdd1081(t, got, scope, bucket, refs)
		}})
		if e != nil || !rr.OK() || !reflect.DeepEqual(got, oracle()) {
			t.Fatal("native conventional root incidence mismatch", e, rr.OK())
		}
		if (rr.VolumeRootCount > 0) != volume || (otherRoots > 0) != volume {
			t.Fatal("volume control")
		}
		exclusive := func(r ownerRef1081, i int, all bool) bool {
			target, other := 0, 0
			for j, row := range r.counts {
				for sc, n := range row {
					if j == i && (all || rootScope(sc) == scopeCurrent) {
						target += n
					} else {
						other += n
					}
				}
			}
			return target > 0 && other == 0
		}
		f, e := loadOrInitFormat(dir, filepath.Join(dir, "FORMAT.json"))
		if e != nil {
			t.Fatal(e)
		}
		inv, e := listPackInventory(dir, f.StoreFormatVersion)
		if e != nil {
			t.Fatal(e)
		}
		var current, all, packBytes [3]int64
		var packs [3]int
		for _, r := range got {
			for i := 0; i < 3; i++ {
				if exclusive(r, i, false) {
					current[i] += r.len
				}
				if exclusive(r, i, true) {
					all[i] += r.len
				}
			}
		}
		// Conventional payload-only upper estimate; never propose reclaim when other root types exist.
		allowed := otherRoots == 0 && !volume && !rr.authPresent && rr.RepRoots == 0 && rr.FileTreeRootCount == 0
		if allowed {
			for _, p := range inv {
				_, entries, e := statPackFile(p.path)
				if e != nil {
					t.Fatal(e)
				}
				fi, e := os.Stat(p.path)
				if e != nil {
					t.Fatal(e)
				}
				for i := 0; i < 3; i++ {
					ok := len(entries) > 0
					for _, r := range entries {
						v, known := got[fmt.Sprintf("%x", r.sha)]
						if !known || !exclusive(v, i, true) {
							ok = false
							break
						}
					}
					if ok {
						packs[i]++
						packBytes[i] += fi.Size()
					}
				}
			}
		}
		t.Logf("ownerretire1081 volume=%t nonbucket_callbacks=%d payload_index=%d current_roots=%d history=%d snapshots=%d multipart=%d payload_current_only=%v payload_all_bucket=%v hypothetical_whole_pack_allowed=%t pack_count=%v pack_bytes=%v", volume, otherRoots, len(got), rr.CurrentRootCount, rr.HistoricalRootCount, rr.SnapshotRootCount, rr.MultipartRootCount, current, all, allowed, packs, packBytes)
		if !volume && (all[0] <= current[0] || rr.HistoricalRootCount == 0 || rr.SnapshotRootCount == 0 || rr.MultipartRootCount == 0) {
			t.Fatal("root category controls not exercised")
		}
	}
	run(false)
	// Same bytes can be retained by a native nonbucket root category, outside the conventional owner assignment.
	if _, e = s.VolumeImport(bytes.NewReader(src[:8192]), 8192, VolumeGeometry{Block: 4096}); e != nil {
		t.Fatal(e)
	}
	run(true)
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("deep", v, e)
	}
}
