//go:build linux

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

// Native independently acquired bytes, actual inline manifests and stock GC.
// References to LR24 are reusable signed-read/snapshot-only assertion helpers.
func TestMA35NativeRetention(t *testing.T) {
	dir := os.Getenv("MA35_CORPUS")
	name := os.Getenv("MA35_ARCHIVE")
	if dir == "" || name == "" {
		t.Skip("set MA35_CORPUS and MA35_ARCHIVE")
	}
	raw, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var fs []lr24File
	if e = json.Unmarshal(raw, &fs); e != nil {
		t.Fatal(e)
	}
	var wantSHA string
	for _, f := range fs {
		if f.Name == name {
			wantSHA = f.SHA256
		}
	}
	data, e := os.ReadFile(filepath.Join(dir, name))
	if e != nil || wantSHA == "" || fmt.Sprintf("%x", sha256.Sum256(data)) != wantSHA {
		t.Fatalf("fixture pin %q: %v", name, e)
	}
	const part = 2 << 10
	n := min(len(data), 12<<20) / part
	l := newRepLab(t, repModeOff)
	var gone []string
	var pinned []byte
	for i := 0; i < n; i++ {
		key := fmt.Sprintf("gone/o%06d", i)
		b := data[i*part : (i+1)*part]
		if i == 0 {
			key = "gone/anchor/first"
			pinned = b
		}
		if i%384 == 11 {
			key = fmt.Sprintf("keep/k%06d", i)
		} else {
			gone = append(gone, key)
		}
		l.put(key, b)
	}
	entries, e := l.s.captureSnapshotEntries("b", "gone/anchor")
	if e != nil || len(entries) != 1 {
		t.Fatalf("snapshot %v %v", entries, e)
	}
	snap := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}
	if e = l.s.publishSnapshot(snap); e != nil {
		t.Fatal(e)
	}
	l.s.sealSegments()
	if os.Getenv("MA35_DENSE_DIAG") == "1" {
		l.offline(func() {})
		rr, e := l.s.computeReachability(false)
		if e != nil || !rr.OK() {
			t.Fatalf("dense mark: %v", e)
		}
		st := l.s.packSnap()
		live := rr.liveSet()
		if len(st.levels) != 1 || st.gone != nil || st.levels[0].disk != nil || st.levels[0].run != nil || ma35GateSparse(st, live) {
			t.Fatal("no dense single-level control")
		}
		ma35Assert(t, st, live)
		dense := ma35Resident
		if os.Getenv("MA35_CONTROL_PRODUCTION") == "1" {
			dense = packUsagesForState
		}
		ma35NativeCross(t, "dense", st, live, dense, 128)
	}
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
		t.Fatalf("prune removed %d of %d: %v", pr.VersionsPruned, len(gone), e)
	}
	if os.Getenv("MA35_DISK_DIAG") == "1" {
		if _, e = buildLocatorGeneration(l.dir, fb06Format(t, l.dir)); e != nil {
			t.Fatal(e)
		}
		ctrl, e := openStoreWithLocator(l.dir, true, nsCheckpointDefault(), false, true, true)
		if e != nil {
			t.Fatal(e)
		}
		rr, e := ctrl.computeReachability(false)
		if e != nil || !rr.OK() {
			t.Fatalf("tag mark: %v", e)
		}
		st := ctrl.packSnap()
		live := rr.liveSet()
		if !ctrl.locatorFromGeneration.Load() || len(st.levels) != 1 || st.levels[0].disk == nil || ma35GateSparse(st, live) {
			t.Fatal("tagged control path not activated")
		}
		ma35Assert(t, st, live)
		ma35NativeCross(t, "tagged", st, live, ma35AlwaysProbe, 96)
		if e = ctrl.Close(); e != nil {
			t.Fatal(e)
		}
	}
	l.s, e = openStoreWith(l.dir, true, nsCheckpointDefault(), true)
	if e != nil {
		t.Fatal(e)
	}
	l.s.setRepMode(repModeOff)
	rr, e := l.s.computeReachability(false)
	if e != nil || !rr.OK() {
		t.Fatalf("mark healthy=%t %v", rr.OK(), e)
	}
	live := rr.liveSet()
	st := l.s.packSnap()
	if !ma35GateSparse(st, live) {
		t.Fatalf("native workload didn't enter sparse lane: levels=%d liveChunks=%d liveManifests=%d", len(st.levels), live.chunks.len(), live.manifests.len())
	}
	t.Logf("MA35NATIVE shape archive=%s fragments=%d levels=%d chunks=%d manifests=%d", name, n, len(st.levels), live.chunks.len(), live.manifests.len())
	ma35Assert(t, st, live)
	if os.Getenv("MA35_NATIVE_TIMING") == "1" {
		for rep := 0; rep < 3; rep++ {
			for k := 0; k < 2; k++ {
				v := ma35Variants[0]
				if (rep+k)%2 == 1 {
					v = ma35Variants[2]
					if os.Getenv("MA35_CONTROL_PRODUCTION") == "1" {
						v = ma35Variants[1]
					}
				}
				br := testing.Benchmark(func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						ma35UsageSink = v.fn(st, live)
					}
				})
				t.Logf("MA35NATIVE_BENCH rep=%d x=%s ns=%d bytes=%d alloc=%d", rep, v.name, br.NsPerOp(), br.AllocedBytesPerOp(), br.AllocsPerOp())
			}
		}
	}
	opt := defaultMaintOptions()
	opt.MaxRewriteBytes = 4 << 20
	opt.Wait = 3 * time.Second
	for pass := 0; pass < 3; pass++ {
		r, e := l.s.maintainOnline(context.Background(), opt)
		if e != nil || !r.LiveSetOK || len(r.Issues) != 0 || len(r.Quarantined) != 0 || r.Canceled || r.Deferred != "" || r.RewriteSourceBytes > opt.MaxRewriteBytes {
			t.Fatalf("unsafe result pass %d %v", pass, e)
		}
		t.Logf("MA35NATIVE pass=%d candidates=%d retired=%d deferred=%d rawWriteB=%d sourceB=%d", pass, r.CandidatePacks, r.PacksRetired, r.PacksDeferred, r.BytesWritten, r.RewriteSourceBytes)
	}
	l.offline(func() {})
	lr24Read(t, l, entries[0], pinned)
	lr24Signed(t, l, gone[0])
	vr, e := l.s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatalf("deep verify %v, ok=%t", e, vr.OK())
	}
	t.Logf("MA35NATIVE exact end verified=%d", len(l.want))
}

func ma35NativeCross(t *testing.T, label string, st *packState, l *liveSet, alt func(*packState, *liveSet) []packUsage, iterations int) {
	t.Helper()
	want, got := ma35Reference(st, l), alt(st, l)
	if !slices.Equal(want, got) {
		t.Fatal("native control changed a physical usage record")
	}
	for rep := 0; rep < 6; rep++ {
		for k := 0; k < 2; k++ {
			name := "reference"
			fn := ma35Reference
			if (rep+k)%2 == 1 {
				name = "candidate"
				fn = alt
			}
			ma35UsageSink = fn(st, l)
			start := ma35CPU(t)
			for i := 0; i < iterations; i++ {
				ma35UsageSink = fn(st, l)
			}
			t.Logf("MA35NATIVECROSS label=%s rep=%d lane=%s iters=%d cpuUS=%d", label, rep, name, iterations, ma35CPU(t)-start)
		}
	}
}
