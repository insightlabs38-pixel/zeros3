//go:build linux && amd64

package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestLR25RetiredArchiveRuns(t *testing.T) {
	dir, name := os.Getenv("LR25_CORPUS"), os.Getenv("LR25_ARCHIVE")
	if dir == "" || name == "" {
		t.Skip("set LR25_CORPUS and LR25_ARCHIVE")
	}
	raw, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var m []lr24File
	if e = json.Unmarshal(raw, &m); e != nil {
		t.Fatal(e)
	}
	hash := ""
	for _, f := range m {
		if f.Name == name {
			hash = f.SHA256
		}
	}
	body, e := os.ReadFile(filepath.Join(dir, name))
	if e != nil || hash == "" || fmt.Sprintf("%x", sha256.Sum256(body)) != hash {
		t.Fatalf("fixture pin %s: %v", name, e)
	}
	const part = 2048
	n := len(body) / part
	if n < 384 {
		t.Fatal("fixture below run geometry")
	}
	l := newRepLab(t, repModeOff)
	var gone []string
	for i := range n {
		key := fmt.Sprintf("gone/k%06d", i)
		if i == 0 {
			key = "gone/anchor/first"
		}
		if i%40 == 11 {
			key = fmt.Sprintf("keep/k%06d", i)
		} else {
			gone = append(gone, key)
		}
		l.put(key, body[i*part:(i+1)*part])
	}
	ent, e := l.s.captureSnapshotEntries("b", "gone/anchor")
	if e != nil || len(ent) != 1 {
		t.Fatalf("snapshot %d %v", len(ent), e)
	}
	id := newUUIDv7()
	if e = l.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: ent}); e != nil {
		t.Fatal(e)
	}
	l.s.sealSegments()
	for _, key := range gone {
		if e = l.s.DeleteObject("b", key); e != nil {
			t.Fatal(e)
		}
		delete(l.want, key)
	}
	l.close()
	zero := 0
	pr, e := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", Prefix: "gone/", KeepLast: &zero}, true)
	if e != nil || pr.VersionsPruned != len(gone) {
		t.Fatalf("prune %d/%d %v", pr.VersionsPruned, len(gone), e)
	}
	df21Resident(t, 400)
	l.s, e = openStoreWith(l.dir, true, nsCheckpointDefault(), true)
	if e != nil {
		t.Fatal(e)
	}
	l.s.setRepMode(repModeOff)
	l.s.locMergeWait()
	if l.s.LocatorStats().Runs == 0 {
		t.Fatal("native persisted runs were not loaded")
	}
	rr, e := l.s.computeReachability(false)
	if e != nil || !rr.OK() {
		t.Fatalf("native mark healthy=%t %v", rr.OK(), e)
	}
	live := rr.liveSet()
	st := l.s.packSnap()
	label := fmt.Sprintf("file=%s fragments=%d levels=%d runs=%d marks=%d", name, n, len(st.levels), l.s.LocatorStats().Runs, live.chunks.len()+live.manifests.len())
	lr25Equiv(t, st, live, label)
	for _, m := range []string{"point", "sorted-point"} {
		if !slices.Equal(lr25Usage(st, live, m, nil), packUsagesForState(st, live)) {
			t.Fatal("point control changed usage")
		}
	}
	if os.Getenv("LR25_PRODUCT") == "1" {
		lr25ProductPanel(t, st, live, label)
	} else {
		for _, cold := range []bool{false, true} {
			lr25MeasureIO(t, l.s, st, live, label, cold)
		}
	}
	opt := defaultMaintOptions()
	opt.MaxRewriteBytes = 4 << 20
	opt.Wait = 3 * time.Second
	for j := range 2 {
		r, e := l.s.maintainOnline(context.Background(), opt)
		if e != nil || !r.LiveSetOK || len(r.Issues) != 0 || len(r.Quarantined) != 0 || r.Canceled || r.Deferred != "" || r.RewriteSourceBytes > opt.MaxRewriteBytes {
			t.Fatalf("pass %d: %v, %d issues", j, e, len(r.Issues))
		}
		t.Logf("LR25QUAL pass=%d selected=%d retired=%d sourceB=%d deferredB=%d", j, r.CandidatePacks, r.PacksRetired, r.RewriteSourceBytes, r.DeferredSourceBytes)
	}
	l.offline(func() {})
	lr24Read(t, l, ent[0], body[:part])
	lr24Signed(t, l, gone[0])
	v, e := l.s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatalf("deep verify ended unhealthy: %v", e)
	}
}
