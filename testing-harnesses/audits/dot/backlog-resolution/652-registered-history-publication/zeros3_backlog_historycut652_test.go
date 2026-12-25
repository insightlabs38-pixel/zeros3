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
	"sync"
	"testing"
	"time"
)

func source652(t *testing.T, v string, n int) [][]byte {
	f, e := os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_652_TS"), v+".tgz"))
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

type hist652row struct {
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

func TestBacklogHistoryCarrierMarkOverlap652(t *testing.T) {
	const keys = 256
	sources := [][][]byte{source652(t, "3.9.10", keys), source652(t, "4.0.8", keys), source652(t, "4.3.2", keys)}
	root := t.TempDir()
	s, e := openStoreWith(root, true, true, true)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	key := func(i int) string { return fmt.Sprintf("source/%05d", i) }
	original := map[[32]byte][]byte{}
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
			original[sha256.Sum256(b)] = b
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
	s.sealSegments()
	for i, b := range source652(t, "2.0.9", 80) {
		k := fmt.Sprintf("discard/%05d", i)
		if e = put(k, b); e != nil {
			t.Fatal(e)
		}
		if e = s.DeleteObject("b", k); e != nil {
			t.Fatal(e)
		}
	}
	s.sealSegments()
	// Operation registration is the existing native contract for a potential new root.
	// The capture and publication are intentionally one registered operation.
	finish := s.beginOp()
	var finishOnce sync.Once
	release := func() { finishOnce.Do(finish) }
	defer release()
	var rows []hist652row
	for i := 0; i < keys; i++ {
		h, c, e := s.ListVersions("b", key(i))
		if e != nil {
			t.Fatal(e)
		}
		for _, v := range h {
			rows = append(rows, hist652row{Key: key(i), Version: v.versionID, ManifestUUID: v.manifestUUID, ManifestSHA: v.manifestSHA256, Size: v.size, ETag: v.etag, ContentType: v.contentType, ArchivedAt: v.archivedAt, Reason: v.reason, Seq: v.seq})
		}
		if c != nil {
			rows = append(rows, hist652row{Key: key(i), ManifestUUID: c.manifestUUID, ManifestSHA: c.manifestSHA256, Size: c.size, ETag: c.etag, ContentType: c.contentType, Seq: c.seq, Current: true})
		}
	}
	captureOff, captureSeq := s.journalEnd()
	var entries []snapshotEntryV1
	for i, r := range rows {
		entries = append(entries, snapshotEntryV1{Key: fmt.Sprintf("history-carrier/%08d", i), ManifestUUID: r.ManifestUUID, ManifestSHA256: hex.EncodeToString(r.ManifestSHA[:]), Size: r.Size, ETag: r.ETag, ContentType: r.ContentType})
	}
	carrier := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "history-carrier", Entries: entries}
	// Ordinary explicit pruning in the disposable owned store occurs after capture
	// and before publication, while the operation is registered. The following
	// native maintenance is the positive intended writer-grace contract.
	keep := 0
	pruned := 0
	for _, prefix := range []string{"source/", "discard/"} {
		plan, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Prefix: prefix, KeepLast: &keep})
		if e != nil || plan.HistoricalSelected == 0 {
			t.Fatal("normal prune plan", e)
		}
		if e = s.ApplyHistoryPrune(&plan); e != nil || plan.VersionsPruned != plan.HistoricalSelected {
			t.Fatal("normal explicit prune", e)
		}
		pruned += plan.VersionsPruned
	}
	afterOff, afterSeq := s.journalEnd()
	if afterOff <= captureOff || afterSeq <= captureSeq {
		t.Fatal("no actual durable progress")
	}
	marked := make(chan struct{})
	var markOnce sync.Once
	oldHook := testHook
	testHook = func(point string) {
		if point == hookMaintMarked {
			markOnce.Do(func() { close(marked) })
		}
	}
	type result struct {
		r MaintReport
		e error
	}
	complete := make(chan result, 1)
	consumed := false
	defer func() {
		release()
		if !consumed {
			<-complete
		}
		testHook = oldHook
	}()
	go func() {
		o := defaultMaintOptions()
		o.RecompressRaw = false
		o.MaxSourcePacks = 64
		o.Wait = 5 * time.Second
		r, e := s.maintainOnline(t.Context(), o)
		complete <- result{r, e}
	}()
	select {
	case <-marked:
	case r := <-complete:
		consumed = true
		t.Fatal("ordinary maintenance ended before capture mark", r.e, r.r.Deferred)
	case <-time.After(3 * time.Second):
		t.Fatal("maintenance mark not reached")
	}
	// Let the ordinary pass enter its writer grace while our registered operation
	// remains open. Do not hold a maintenance test hook or bypass any native wait.
	time.Sleep(15 * time.Millisecond)
	select {
	case r := <-complete:
		consumed = true
		t.Fatal("maintenance did not wait for intended registered operation", r.e, r.r.Deferred)
	default:
	}
	e = s.publishSnapshot(carrier)
	release()
	r := <-complete
	consumed = true
	testHook = oldHook
	if e != nil || r.e != nil || !r.r.LiveSetOK || r.r.Deferred != "" || len(r.r.Issues) > 0 {
		t.Fatal("healthy ordinary publication and maintenance", e, r.e, r.r.Deferred, r.r.Issues)
	}
	if r.r.MarkSeq != afterSeq || r.r.WriterWaitMS == 0 {
		t.Fatal("actual intended writer grace", r.r.MarkSeq, afterSeq, r.r.WriterWaitMS)
	}
	actual, e := s.readSnapshot(carrier.SnapshotID)
	if e != nil || len(actual.Entries) != len(rows) {
		t.Fatal("durably published exact carrier", e)
	}
	for i, row := range rows {
		if actual.Entries[i] != entries[i] {
			t.Fatal("exact carrier row")
		}
		_, m, e := s.readBundleManifest(bundleManifestRef{row.ManifestUUID, row.ManifestSHA})
		if e != nil || m.TotalLength != row.Size {
			t.Fatal("exact captured manifest after actual mark", e)
		}
		rd := s.newAuthObjAt(m)
		body := make([]byte, m.TotalLength)
		n, e := rd.ReadAt(body, 0)
		rd.close()
		if e != nil || int64(n) != m.TotalLength {
			t.Fatal("exact captured body", e, n)
		}
		old, ok := original[sha256.Sum256(body)]
		if !ok || !bytes.Equal(body, old) {
			t.Fatal("exact original source")
		}
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("healthy native deep", e, vr.Issues)
	}
	t.Logf("registered_history_capture rows=%d pruned=%d cut_seq=%d after_prune_seq=%d actual_mark_seq=%d reconciled_seq=%d writer_wait_ms=%d reclaimed=%d net=%d", len(rows), pruned, captureSeq, afterSeq, r.r.MarkSeq, r.r.ReconciledSeq, r.r.WriterWaitMS, r.r.BytesReclaimed, r.r.NetBytesReclaimed)
}
