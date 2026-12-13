package main

// DF89/DF90 integration check: snapshots with edits and retained history, a full bundle of the base and a
// changes-only delta of the target, imported into a clean store, restored, then compared exactly after reopen,
// history prune and gc. Legacy and paged descriptors, fresh and segment-level destinations; run natively and under ZEROS3_G1_RETIRE_ALL.

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

type df8990Object struct {
	body        []byte
	contentType string
	meta        []metadataKV
}

func df8990Read(t *testing.T, s *Store, bucket, key string) df8990Object {
	t.Helper()
	_, body, err := s.GetObject(bucket, key)
	if err != nil {
		t.Fatalf("read %s/%s: %v", bucket, key, err)
	}
	e, m, err := s.HeadObject(bucket, key)
	mustOK(t, err)
	return df8990Object{body: body, contentType: e.contentType, meta: m.Metadata}
}

func df8990Open(t *testing.T, dir string, paged bool) *Store {
	t.Helper()
	s, err := openStoreWithFeatures(dir, true, true, true, false, false, storeResearch{snapshotPages: paged})
	mustOK(t, err)
	return s
}

func TestDF89DF90SnapshotBundleRestoreLifecycle(t *testing.T) {
	for _, paged := range []bool{false, true} {
		t.Run(fmt.Sprintf("paged=%v", paged), func(t *testing.T) { df8990Lifecycle(t, paged, false) })
		// The destination starts at the segment level, as after any small write: DF90's packed
		// import and inline manifest records.
		t.Run(fmt.Sprintf("paged=%v/segment-dest", paged), func(t *testing.T) { df8990Lifecycle(t, paged, true) })
	}
}

func df8990Lifecycle(t *testing.T, paged, segDest bool) {
	src := df8990Open(t, t.TempDir(), paged)
	defer src.Close()
	mustOK(t, src.CreateBucket("b"))
	put := func(i, gen int) {
		body := genRandomBytes(int64(100*gen+i%7), 900+(i%7)*37000) // shared content across keys, multi-chunk bodies
		body = append(body, fmt.Sprintf("key %d gen %d", i, gen)...)
		_, err := src.PutObject("b", fmt.Sprintf("p/k%03d", i), body, fmt.Sprintf("text/x-%d", i%3), map[string]string{"gen": fmt.Sprint(gen)})
		mustOK(t, err)
	}
	for i := range 60 {
		put(i, 0)
	}
	for i := 0; i < 60; i += 4 { // retained history in the source
		put(i, 1)
	}
	capture := func() (snapshotDescriptorV1, map[string]df8990Object) {
		entries, err := src.captureSnapshotEntries("b", "p")
		mustOK(t, err)
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(),
			CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "p", Entries: entries}
		mustOK(t, src.publishSnapshot(d))
		want := map[string]df8990Object{}
		for _, e := range entries {
			want[strings.TrimPrefix(e.Key, "p/")] = df8990Read(t, src, "b", e.Key)
		}
		return d, want
	}
	base, wantBase := capture()
	for i := 1; i < 60; i += 6 { // edits: rewrite, delete, insert
		put(i, 2)
	}
	for i := 2; i < 60; i += 11 {
		mustOK(t, src.DeleteObject("b", fmt.Sprintf("p/k%03d", i)))
	}
	for i := 60; i < 64; i++ {
		put(i, 3)
	}
	target, wantTarget := capture()

	var full, delta bytes.Buffer
	_, err := src.exportBundle(base.SnapshotID, &full, paged)
	mustOK(t, err)
	st, err := src.exportDeltaMode(base.SnapshotID, target.SnapshotID, &delta, !paged, true)
	mustOK(t, err)
	if st.ChangedKeys == 0 || st.ChangedKeys >= len(target.Entries) {
		t.Fatalf("changes-only delta: %+v", st)
	}

	dir := t.TempDir()
	dst := df8990Open(t, dir, paged)
	if segDest {
		mustOK(t, dst.ensureSegFormat())
	}
	mustOK(t, dst.CreateBucket("r"))
	// Rejected base and failed publication publish nothing.
	if _, err := dst.importDeltaBundle(bytes.NewReader(delta.Bytes())); err == nil {
		t.Fatal("a changes-only delta was accepted without its base")
	}
	_, err = dst.importBundle(bytes.NewReader(full.Bytes()))
	mustOK(t, err)
	bad := bytes.Clone(delta.Bytes())
	bad[len(bad)/2] ^= 0x10
	if _, err := dst.importDeltaBundle(bytes.NewReader(bad)); err == nil {
		t.Fatal("a damaged delta was accepted")
	}
	if _, err := dst.readSnapshot(target.SnapshotID); err == nil {
		t.Fatal("a failed import published its target")
	}
	_, err = dst.importDeltaBundle(bytes.NewReader(delta.Bytes()))
	mustOK(t, err)
	if segDest {
		if packs := len(dst.packSnap().packs); packs == 0 {
			t.Fatal("segment-level destination: the import published no pack")
		}
	}
	portable := func(s *Store, d snapshotDescriptorV1) {
		t.Helper()
		got, frame, err := s.readSnapshotFrame(d.SnapshotID)
		mustOK(t, err)
		want, err := encodeSnapshotDescriptor(d)
		mustOK(t, err)
		if !bytes.Equal(frame, want) || !reflect.DeepEqual(got, d) {
			t.Fatalf("snapshot %s lost its portable identity", d.SnapshotID)
		}
	}
	portable(dst, base)
	portable(dst, target)
	df89SameSummaries(t, dst)

	creds := Credentials{AccessKeyID: "AKIASYNCTESTACCESSKEY1", SecretAccessKey: "SyncTestSecretKeyForZeroS3M6Tests0123456"}
	serve := func(s *Store) (syncClientConfig, func()) {
		ts := httptest.NewServer(NewServer(s, creds, "us-east-1"))
		return syncClientConfig{Endpoint: ts.URL, Creds: creds, Region: "us-east-1", HTTPClient: ts.Client()}, ts.Close
	}
	restore := func(s *Store, d snapshotDescriptorV1, prefix string) {
		t.Helper()
		cfg, done := serve(s)
		defer done()
		dest := cfg
		dest.Bucket = "r"
		res, err := restoreNamespace(restoreNamespaceConfig{Snapshot: cfg, SnapshotID: d.SnapshotID, Dest: dest, DestPrefix: prefix})
		if err != nil || !res.OK() || res.Replicated != len(d.Entries) {
			t.Fatalf("restore %s into %s: %+v %v", d.SnapshotID, prefix, res, err)
		}
	}
	check := func(s *Store, stage string) {
		t.Helper()
		for prefix, want := range map[string]map[string]df8990Object{"base": wantBase, "target": wantTarget} {
			for _, rel := range slices.Sorted(maps.Keys(want)) {
				if got := df8990Read(t, s, "r", prefix+"/"+rel); !reflect.DeepEqual(got, want[rel]) {
					t.Fatalf("%s: r/%s/%s differs from the source at capture", stage, prefix, rel)
				}
			}
		}
		portable(s, base)
		portable(s, target)
		// Independent deep verify: every stored copy, manifest and snapshot root re-read and re-hashed.
		if vr, err := s.Verify(true); err != nil || !vr.OK() {
			t.Fatalf("%s: deep verify: %v %+v", stage, err, vr.Issues)
		}
	}
	restore(dst, base, "base")
	restore(dst, target, "target")
	restore(dst, target, "target") // a rerun: equivalent objects republished, history retained
	check(dst, "restored")
	mustOK(t, dst.Close())

	dst = df8990Open(t, dir, paged)
	defer dst.Close()
	check(dst, "reopened")
	keep := 0
	plan, err := dst.PlanHistoryPrune(historyPruneOptions{Bucket: "r", KeepLast: &keep})
	mustOK(t, err)
	if plan.HistoricalSelected != len(target.Entries) {
		t.Fatalf("the restore rerun left %d history versions, want %d", plan.HistoricalSelected, len(target.Entries))
	}
	mustOK(t, dst.ApplyHistoryPrune(&plan))
	for range 2 {
		_, err = dst.maintainOnline(context.Background(), MaintOptions{GC: true})
		mustOK(t, err)
	}
	check(dst, "pruned and collected")
	restore(dst, target, "target") // restore still reads every snapshot entry after gc
	df89SameSummaries(t, dst)

	// The imported target re-exports with the same portable identity.
	var again bytes.Buffer
	_, err = dst.exportBundle(target.SnapshotID, &again, false)
	mustOK(t, err)
	third := df8990Open(t, t.TempDir(), !paged)
	defer third.Close()
	_, err = third.importBundle(bytes.NewReader(again.Bytes()))
	mustOK(t, err)
	portable(third, target)
}
