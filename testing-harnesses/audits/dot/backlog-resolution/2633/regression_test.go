package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func journalManifestCoverage2633(s *Store) (live, found, missing int, error error) {
	end, _ := s.journalEnd()
	roots, _, e := s.journalRoots(0, end, 0)
	if e != nil {
		return 0, 0, 0, e
	}
	known := map[string]string{}
	for _, r := range roots {
		if r.ManifestUUID != "" {
			known[r.ManifestUUID] = r.ManifestSHA256
		}
	}
	rows, e := s.liveManifests()
	if e != nil {
		return 0, 0, 0, e
	}
	for _, r := range rows {
		live++
		if known[r.man.ManifestUUID] == hex.EncodeToString(r.hash[:]) {
			found++
		} else {
			missing++
		}
	}
	return live, found, missing, nil
}
func TestBacklogJournalManifestLiveness2633(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "v1")
	t.Setenv("ZEROS3_JOURNAL_FOLD", "auto")
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("source pin")
	}
	dir := t.TempDir()
	srcPath := filepath.Join(dir, "source")
	s, e := OpenStore(srcPath)
	must(e)
	must(s.CreateBucket("fixture"))
	const keys = 64
	for i := 0; i < keys; i++ {
		_, e = s.PutObject("fixture", fmt.Sprintf("item-%03d", i), raw[i*4096:(i+1)*4096], "", nil)
		must(e)
	}
	snap, e := s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "fixture"}, s.publishSnapshotData)
	must(e)
	l, f, m, e := journalManifestCoverage2633(s)
	must(e)
	if l != keys || f != keys || m != 0 {
		t.Fatal("initial actual scope", l, f, m)
	}
	t.Logf("initial original native snapshot live manifests=%d journal introduced exact=%d missing=%d", l, f, m)
	// Export actual immutable snapshot and import only it, independent of any current namespace.
	archive := filepath.Join(dir, "snapshot.tar")
	w, e := os.Create(archive)
	must(e)
	root := []archiveRoot{{Kind: "snapshot", ID: snap.SnapshotID}}
	_, e = writeArchive(s, nil, root, w, archiveOptions{codec: archGzip, workers: 2})
	must(e)
	must(w.Close())
	v, e := openBundles([]string{archive}, false)
	must(e)
	destPath := filepath.Join(dir, "recipient")
	dst, e := OpenStore(destPath)
	must(e)
	_, e = dst.importArchives(v, root)
	must(e)
	must(closeBundles(v))
	must(dst.Close())
	dst, e = OpenStore(destPath)
	must(e)
	defer dst.Close()
	l, f, m, e = journalManifestCoverage2633(dst)
	must(e)
	if l != keys || f != 0 || m != keys {
		t.Fatal("snapshot-only import journal coverage", l, f, m)
	}
	for i := 0; i < keys; i++ {
		f, e := dst.SnapshotOpenFile(snap.SnapshotID, fmt.Sprintf("item-%03d", i))
		must(e)
		data := make([]byte, 4096)
		n, e := f.ReadAt(data, 0)
		must(e)
		if n != len(data) || !bytes.Equal(data, raw[i*4096:(i+1)*4096]) {
			t.Fatal("recipient exact bytes")
		}
	}
	verify, e := dst.Verify(true)
	must(e)
	if !verify.OK() {
		t.Fatal(verify.Issues)
	}
	t.Logf("recipient snapshot-only actual live manifests=%d journal introduced exact=%d missing=%d; all original bytes and deep exact", l, f, m)
	for epoch := 0; epoch < 5; epoch++ {
		for i := 0; i < keys; i++ {
			off := ((epoch+1)*keys + i) * 4096
			_, e = s.PutObject("fixture", fmt.Sprintf("item-%03d", i), raw[off:off+4096], "", nil)
			must(e)
		}
		keep := 0
		prune, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "fixture", KeepLast: &keep})
		must(e)
		must(s.ApplyHistoryPrune(&prune))
		end, seq := s.journalEnd()
		seal, e := s.sealJournal(sealOptions{limit: end, limitSeq: int64(seq), min: 1, fold: true})
		must(e)
		if seal.Fold != nil && seal.Fold.Error != "" {
			t.Fatal(seal.Fold.Error)
		}
		status, e := s.ChangesStatus()
		must(e)
		l, f, m, e = journalManifestCoverage2633(s)
		must(e)
		t.Logf("epoch=%d pruned=%d live=%d exact retained journal=%d missing=%d actual fold cut=%d segments=%d", epoch, len(prune.Versions), l, f, m, status.Folded, seal.Segments)
	}
	must(s.Close())
	s, e = OpenStore(srcPath)
	must(e)
	defer s.Close()
	l, f, m, e = journalManifestCoverage2633(s)
	must(e)
	for i := 0; i < keys; i++ {
		f, e := s.SnapshotOpenFile(snap.SnapshotID, fmt.Sprintf("item-%03d", i))
		must(e)
		data := make([]byte, 4096)
		n, e := f.ReadAt(data, 0)
		must(e)
		if n != len(data) || !bytes.Equal(data, raw[i*4096:(i+1)*4096]) {
			t.Fatal("source retained snapshot original bytes")
		}
	}
	verify, e = s.Verify(true)
	must(e)
	if !verify.OK() {
		t.Fatal(verify.Issues)
	}
	t.Logf("actual reopened source live=%d journal exact=%d missing=%d old snapshot all64 original and deep exact", l, f, m)
}
