package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA2500PageSweepMemoryAndLiveSet(t *testing.T) {
	g1CDCSpecific(t, "layout")
	defer func() { ma2500HashOnly = false }()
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
			ma2500HashOnly = mode == 2
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			hashed := ma2500Hashed.Load()
			start := time.Now()
			r, e := sweepSnapshotPages(dir, false)
			ns := time.Since(start).Nanoseconds()
			runtime.ReadMemStats(&b)
			mustOK(t, e)
			if r.Live == 0 || r.Candidates == 0 || r.Removed != 0 {
				t.Fatalf("unexpected dry-run: %+v", r)
			}
			if baseline.Live == 0 {
				baseline = r
			} else if baseline != r {
				t.Fatal("changed sweep report")
			}
			n := ma2500Hashed.Load() - hashed
			if (mode == 2 && n != generations/2) || (mode < 2 && n != 0) {
				t.Fatal("portable hash routing differs")
			}
			t.Logf("MA2500 row rep=%d mode=%d ns=%d bytes=%d hashes=%d live=%d candidates=%d files_bytes=%d", rep, mode, ns, b.TotalAlloc-a.TotalAlloc, n, r.Live, r.Candidates, r.Bytes)
		}
	}
	// A malformed root must block even a requested sweep; only our fixture is touched.
	bad := filepath.Join(dir, "snapshots", "unknown-filename")
	mustOK(t, os.WriteFile(bad, []byte("controlled invalid descriptor"), 0600))
	var errorsSeen []string
	for arm := range 2 {
		ma2500HashOnly = arm == 1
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

func TestMA2500ExactPortableIdentity(t *testing.T) {
	stamp := time.Unix(1715551000, 5777000).UTC()
	for _, n := range []int{0, 1, 4096} {
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: stamp, SourceBucket: "b", SourcePrefix: "prefix<&"}
		if n > 0 {
			h := sha256.Sum256([]byte("small"))
			for i := range n {
				d.Entries = append(d.Entries, snapshotEntryV1{Key: fmt.Sprintf("key-%05d-雪", i), ManifestUUID: newUUIDv7(), ManifestSHA256: fmt.Sprintf("%x", h), Size: int64(i * 32768), ETag: "a&b", ContentType: "type "})
			}
		}
		raw, e := encodeSnapshotDescriptor(d)
		mustOK(t, e)
		a, e := ma2500PortableSnapshotSHA(d)
		mustOK(t, e)
		if a != sha256.Sum256(raw) {
			t.Fatal("portable frame hashes differ", n)
		}
	}
}
