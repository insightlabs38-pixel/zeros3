//go:build linux && amd64

package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"
)

var lr26ScanSink uint64

func lr26Scan(t *testing.T, s *Store, label string) {
	t.Helper()
	st := s.packSnap()
	var count int
	var prior int
	for rep := 0; rep < 4; rep++ {
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		c, w := lr26CPU(t), time.Now()
		count = 0
		for sum, loc := range st.primaries() {
			count++
			lr26ScanSink += uint64(sum[0]) + uint64(loc.off)
		}
		wall := time.Since(w).Microseconds()
		c = lr26CPU(t) - c
		runtime.ReadMemStats(&b)
		if rep != 0 && count != prior {
			t.Fatal("primaries changed")
		}
		prior = count
		t.Logf("LR26SCAN phase=%s cap=%d rep=%d primary=%d cpuUS=%d wallUS=%d allocatedB=%d mallocs=%d", label, locResidentRecords, rep, count, c, wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
	}
}

func TestLR26ArchiveChurn(t *testing.T) {
	root := os.Getenv("LR26_CORPUS")
	if root == "" {
		t.Skip("set LR26_CORPUS")
	}
	raw, e := os.ReadFile(filepath.Join(root, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var fs []lr24File
	if e = json.Unmarshal(raw, &fs); e != nil {
		t.Fatal(e)
	}
	if len(fs) != 3 {
		t.Fatal("frozen three-archive panel required")
	}
	capNow, e := strconv.Atoi(os.Getenv("LR26_LIMIT"))
	if e != nil || capNow < 0 {
		t.Fatal("bad LR26_LIMIT")
	}
	df21Resident(t, capNow)
	l := newRepLab(t, repModeOff)
	var gone []string
	var pin snapshotEntryV1
	var pinBody []byte
	var snapID string
	const part = 2048
	for epoch, f := range fs {
		raw, e := os.ReadFile(filepath.Join(root, f.Name))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != f.SHA256 {
			t.Fatalf("bad archive %s %v", f.Name, e)
		}
		n := min(len(raw), 4<<20) / part
		c, w := lr26CPU(t), time.Now()
		for i := range n {
			key := fmt.Sprintf("keep/e%d-%06d", epoch, i)
			if epoch == 0 && i%60 != 1 {
				key = fmt.Sprintf("gone/o%06d", i)
				if i == 0 {
					key = "gone/anchor/first"
					pinBody = raw[:part]
				}
				gone = append(gone, key)
			}
			l.put(key, raw[i*part:(i+1)*part])
		}
		l.s.sealSegments()
		l.s.locMergeWait()
		t.Logf("LR26INGEST epoch=%d cap=%d input=%d fragments=%d cpuUS=%d wallUS=%d", epoch, capNow, n*part, n, lr26CPU(t)-c, time.Since(w).Microseconds())
		lr26Meta(t, l.s, fmt.Sprintf("ingest%d", epoch))
		if epoch == 0 {
			entries, e := l.s.captureSnapshotEntries("b", "gone/anchor")
			if e != nil || len(entries) != 1 {
				t.Fatalf("snapshot %d %v", len(entries), e)
			}
			pin = entries[0]
			snapID = newUUIDv7()
			if e = l.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snapID, CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}); e != nil {
				t.Fatal(e)
			}
		}
	}
	for _, k := range gone {
		if e = l.s.DeleteObject("b", k); e != nil {
			t.Fatal(e)
		}
		delete(l.want, k)
	}
	lr26Meta(t, l.s, "before-prune")
	l.close()
	zero := 0
	pr, e := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", Prefix: "gone/", KeepLast: &zero}, true)
	if e != nil || pr.VersionsPruned != len(gone) {
		t.Fatalf("prune %d/%d %v", pr.VersionsPruned, len(gone), e)
	}
	l.s, e = openStoreWith(l.dir, true, nsCheckpointDefault(), true)
	if e != nil {
		t.Fatal(e)
	}
	l.s.setRepMode(repModeOff)
	l.s.locMergeWait()
	lr26Meta(t, l.s, "after-prune-reopen")
	lr26Scan(t, l.s, "after-prune-reopen")
	opt := defaultMaintOptions()
	opt.MaxRewriteBytes = 4 << 20
	opt.Wait = 3 * time.Second
	for j := range 2 {
		r, e := l.s.maintainOnline(context.Background(), opt)
		if e != nil || !r.LiveSetOK || len(r.Issues) != 0 || len(r.Quarantined) != 0 || r.Canceled || r.Deferred != "" || r.RewriteSourceBytes > opt.MaxRewriteBytes {
			t.Fatalf("ordinary maintenance failed %v", e)
		}
		l.s.locMergeWait()
		t.Logf("LR26MAINT pass=%d cap=%d sourceB=%d outputB=%d retired=%d deferred=%d", j, capNow, r.RewriteSourceBytes, r.BytesWritten, r.PacksRetired, r.PacksDeferred)
		lr26Meta(t, l.s, fmt.Sprintf("maint%d", j))
	}
	l.offline(func() {})
	// Manifest-only historical preservation and a fixed stratified signed live sample.
	desc, e := l.s.readSnapshot(snapID)
	if e != nil || len(desc.Entries) != 1 || desc.Entries[0].ManifestSHA256 != pin.ManifestSHA256 {
		t.Fatalf("snapshot changed %v", e)
	}
	lr24Read(t, l, pin, pinBody)
	sample := make(map[string][]byte)
	for k, b := range l.want {
		if len(k) < 6 {
			continue
		}
		tail := k[len(k)-6:]
		n, e := strconv.Atoi(tail)
		if e == nil && n%201 == 1 {
			sample[k] = b
		}
	}
	if len(sample) < 12 {
		t.Fatal("signed sample is too small")
	}
	lr26Signed(t, l.s, "b", sample)
	vr, e := l.s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatalf("deep verify %v", e)
	}
}
