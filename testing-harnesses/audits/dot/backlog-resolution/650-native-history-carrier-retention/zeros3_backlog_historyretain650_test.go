package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func source650(t *testing.T, v string, n int) [][]byte {
	f, e := os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_650_TS"), v+".tgz"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	r := tar.NewReader(g)
	var out [][]byte
	for len(out) < n {
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA {
			continue
		}
		for remaining := h.Size; remaining > 0 && len(out) < n; {
			size := min(remaining, int64(4096))
			b := make([]byte, size)
			if _, e = io.ReadFull(r, b); e != nil {
				t.Fatal(e)
			}
			remaining -= size
			if size >= 1024 {
				out = append(out, b)
			}
		}
	}
	if len(out) != n {
		t.Fatal("actual source input", v, len(out))
	}
	return out
}

type hist650row struct {
	Key          string    `json:"key"`
	Version      string    `json:"version,omitempty"`
	ManifestUUID string    `json:"manifest_uuid"`
	ManifestSHA  [32]byte  `json:"manifest_sha"`
	Size         int64     `json:"size"`
	ETag         string    `json:"etag"`
	ContentType  string    `json:"content_type"`
	ArchivedAt   time.Time `json:"archived_at,omitempty"`
	Reason       string    `json:"reason,omitempty"`
	Seq          uint64    `json:"seq"`
	Current      bool      `json:"current,omitempty"`
}

func TestBacklogHistoryCarrierRetention650(t *testing.T) {
	const keys = 256
	sources := [][][]byte{source650(t, "3.9.10", keys), source650(t, "4.0.8", keys), source650(t, "4.3.2", keys)}
	root := t.TempDir()
	s, e := openStoreWith(root, true, true, true)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	key := func(i int) string { return fmt.Sprintf("source/%05d", i) }
	originals := map[[32]byte][]byte{}
	put := func(k string, b []byte) error {
		done := s.beginOp()
		defer done()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
		}
		return e
	}
	for round, bodies := range sources {
		for i, b := range bodies {
			if round == 2 && i%9 == 0 {
				continue
			}
			originals[sha256.Sum256(b)] = b
			if e = put(key(i), b); e != nil {
				t.Fatal(e)
			}
		}
		if round == 1 {
			for i := 0; i < keys; i += 7 {
				if e = s.DeleteObject("b", key(i)); e != nil {
					t.Fatal(e)
				}
			}
		}
	}
	// Ordinary retained version rows captured before later explicit history retirement.
	var rows []hist650row
	for i := 0; i < keys; i++ {
		h, c, e := s.ListVersions("b", key(i))
		if e != nil {
			t.Fatal(e)
		}
		for _, v := range h {
			rows = append(rows, hist650row{Key: key(i), Version: v.versionID, ManifestUUID: v.manifestUUID, ManifestSHA: v.manifestSHA256, Size: v.size, ETag: v.etag, ContentType: v.contentType, ArchivedAt: v.archivedAt, Reason: v.reason, Seq: v.seq})
		}
		if c != nil {
			rows = append(rows, hist650row{Key: key(i), ManifestUUID: c.manifestUUID, ManifestSHA: c.manifestSHA256, Size: c.size, ETag: c.etag, ContentType: c.contentType, Seq: c.seq, Current: true})
		}
	}
	var entries []snapshotEntryV1
	for i, r := range rows {
		entries = append(entries, snapshotEntryV1{Key: fmt.Sprintf("history-carrier/%08d", i), ManifestUUID: r.ManifestUUID, ManifestSHA256: hex.EncodeToString(r.ManifestSHA[:]), Size: r.Size, ETag: r.ETag, ContentType: r.ContentType})
	}
	carrier := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "history-carrier", Entries: entries}
	done := s.beginOp()
	e = s.publishSnapshot(carrier)
	done()
	if e != nil {
		t.Fatal("ordinary durable snapshot carrier", e)
	}
	// Explicit native healthy segment seal creates physical immutable packs.
	// Keep source and unrelated control cohorts in separate ordinary seals.
	s.sealSegments()
	beforeInv, e := listPackInventory(root, s.formatSnapshot().StoreFormatVersion)
	if e != nil || len(beforeInv) == 0 {
		t.Fatal("actual native sealed source inventory", e)
	}
	// Unrelated disposable owned corpus verifies that maintenance can reclaim
	// ordinary unreferenced data; never remove real external/user files.
	control := source650(t, "2.0.9", 80)
	for i, b := range control {
		k := fmt.Sprintf("discard/%05d", i)
		if e = put(k, b); e != nil {
			t.Fatal(e)
		}
		if e = s.DeleteObject("b", k); e != nil {
			t.Fatal(e)
		}
	}
	s.sealSegments()
	controlInv, e := listPackInventory(root, s.formatSnapshot().StoreFormatVersion)
	if e != nil || len(controlInv) <= len(beforeInv) {
		t.Fatal("actual native separate sealed control", e, len(controlInv), len(beforeInv))
	}
	t.Logf("native_sealed_inventory source=%d including_control=%d", len(beforeInv), len(controlInv))
	var pruned int
	keep := 0
	for _, prefix := range []string{"source/", "discard/"} {
		r, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Prefix: prefix, KeepLast: &keep})
		if e != nil || r.HistoricalSelected == 0 {
			t.Fatal("ordinary prune plan", prefix, e, r.HistoricalSelected)
		}
		if e = s.ApplyHistoryPrune(&r); e != nil || r.VersionsPruned != r.HistoricalSelected {
			t.Fatal("ordinary prune", e, r.VersionsPruned, r.HistoricalSelected)
		}
		t.Logf("ordinary_history_prune prefix=%s selected=%d removed=%d", prefix, r.HistoricalSelected, r.VersionsPruned)
		pruned += r.VersionsPruned
	}
	var before, after int64
	maintenance := func(label string) *MaintReport {
		t.Helper()
		o := defaultMaintOptions()
		o.MaxSourcePacks = 64
		o.RecompressRaw = false
		r, e := s.maintainOnline(t.Context(), o)
		if e != nil || !r.LiveSetOK || len(r.Issues) > 0 {
			t.Fatal("healthy ordinary maintenance", label, e, r.Issues)
		}
		t.Logf("native_maintenance stage=%s reclaimed=%d net=%d markseq=%d", label, r.BytesReclaimed, r.NetBytesReclaimed, r.MarkSeq)
		return &r
	}
	for i := 0; i < 3; i++ {
		r := maintenance(fmt.Sprintf("carrier-live-%d", i))
		before += r.BytesReclaimed
	}
	verifyBodies := func(store *Store) {
		t.Helper()
		d, e := store.readSnapshot(carrier.SnapshotID)
		if e != nil || len(d.Entries) != len(entries) {
			t.Fatal("exact carrier root", e, len(d.Entries))
		}
		for i, r := range rows {
			if d.Entries[i] != entries[i] {
				t.Fatal("exact carrier row")
			}
			_, m, e := store.readBundleManifest(bundleManifestRef{r.ManifestUUID, r.ManifestSHA})
			if e != nil || m.TotalLength != r.Size {
				t.Fatal("exact carrier manifest", e)
			}
			rd := store.newAuthObjAt(m)
			out := make([]byte, m.TotalLength)
			n, e := rd.ReadAt(out, 0)
			rd.close()
			if e != nil || int64(n) != m.TotalLength {
				t.Fatal("exact carrier body", e, n)
			}
			old, ok := originals[sha256.Sum256(out)]
			if !ok || !bytes.Equal(out, old) {
				t.Fatal("exact original source body")
			}
		}
	}
	verifyBodies(s)
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("native deep after retained closure GC", e, vr.Issues)
	}
	path := filepath.Join(t.TempDir(), "carrier.tar")
	out, e := os.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	st, e := writeArchive(s, nil, []archiveRoot{{Kind: "snapshot", ID: carrier.SnapshotID}}, out, archiveOptions{codec: archGzip, workers: 1})
	if e != nil {
		t.Fatal(e)
	}
	if e = out.Close(); e != nil {
		t.Fatal(e)
	}
	proof, e := verifyArchives([]string{path})
	if e != nil || len(proof) != 1 || proof[0].ID != st.ID {
		t.Fatal("complete independent portable backup", e)
	}
	// Ordinary root deletion happens only in the disposable scratch store;
	// the already verified, separate portable archive must remain independent.
	if e = s.deleteSnapshot(carrier.SnapshotID); e != nil {
		t.Fatal("ordinary carrier root deletion", e)
	}
	for i := 0; i < 3; i++ {
		r := maintenance(fmt.Sprintf("carrier-removed-%d", i))
		after += r.BytesReclaimed
	}
	vr, e = s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("healthy remaining current namespace", e, vr.Issues)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s = nil
	reopened, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close()
	vr, e = reopened.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("healthy reopen", e, vr.Issues)
	}
	expectedCurrent := map[string]hist650row{}
	for _, r := range rows {
		if r.Current {
			expectedCurrent[r.Key] = r
		}
	}
	remainingHistory := 0
	for i := 0; i < keys; i++ {
		k := key(i)
		hist, cur, e := reopened.ListVersions("b", k)
		if e != nil {
			t.Fatal(e)
		}
		remainingHistory += len(hist)
		want, ok := expectedCurrent[k]
		if ok != (cur != nil) {
			t.Fatal("exact remaining current membership", k)
		}
		if !ok {
			continue
		}
		if cur.manifestUUID != want.ManifestUUID || cur.manifestSHA256 != want.ManifestSHA {
			t.Fatal("exact remaining current manifest")
		}
		_, m, e := reopened.HeadObject("b", k)
		if e != nil || m.TotalLength != want.Size {
			t.Fatal("exact current source", e)
		}
		rd := reopened.newAuthObjAt(m)
		out := make([]byte, m.TotalLength)
		n, e := rd.ReadAt(out, 0)
		rd.close()
		old, found := originals[sha256.Sum256(out)]
		if e != nil || int64(n) != m.TotalLength || !found || !bytes.Equal(out, old) {
			t.Fatal("exact remaining current body", e)
		}
	}
	t.Logf("remaining_current_after_prune_and_gc=%d remaining_history=%d", len(expectedCurrent), remainingHistory)
	bv, e := openBundles([]string{path}, false)
	if e != nil {
		t.Fatal(e)
	}
	defer closeBundles(bv)
	verifyBodies(bv)
	t.Logf("history_carrier_lifecycle rows=%d pruned=%d reclaimed_while_carrier_live=%d reclaimed_after_carrier_removed=%d portable_archive_bytes=%d portable_archive_id=%s", len(rows), pruned, before, after, st.ArchiveBytes, st.ID)
}
