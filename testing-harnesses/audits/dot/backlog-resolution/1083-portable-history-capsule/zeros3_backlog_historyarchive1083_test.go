package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

type historyRow1083 struct {
	Alias, Key, Version, Manifest, ETag, Type, Reason string
	SHA                                               [32]byte
	Size                                              int64
	Seq                                               uint64
	ArchivedAt                                        time.Time
	Current                                           bool
	Body                                              [32]byte
}

func TestBacklogHistoryArchive1083(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1083_ROOT")
	source, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(filepath.Join(dir, "source"))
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
	wants := map[[32]byte][]byte{}
	key := func(i int) string { return fmt.Sprintf("source/%03d", i) }
	var phase []archiveRoot
	for epoch := 0; epoch < 4; epoch++ {
		for i := 0; i < 64; i++ {
			if epoch == 3 && i%5 == 0 {
				continue
			}
			off := (epoch*64 + i) * 8192
			body := source[off : off+8192]
			wants[sha256.Sum256(body)] = body
			if _, e = s.PutObject("b", key(i), body, "application/octet-stream", map[string]string{"phase": fmt.Sprint(epoch)}); e != nil {
				t.Fatal(e)
			}
		}
		if epoch == 2 {
			for i := 0; i < 64; i += 5 {
				if e = s.DeleteObject("b", key(i)); e != nil {
					t.Fatal(e)
				}
			}
		}
		d, e := s.captureSnapshotEntries("b", "source")
		if e != nil {
			t.Fatal(e)
		}
		id := newUUIDv7()
		if e = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "source", Entries: d}); e != nil {
			t.Fatal(e)
		}
		phase = append(phase, archiveRoot{Kind: "snapshot", ID: id})
	}
	var rows []historyRow1083
	var entries []snapshotEntryV1
	add := func(r historyRow1083) {
		m, e := s.readVerifiedManifest(r.Manifest, r.SHA)
		if e != nil || m.TotalLength != r.Size {
			t.Fatal("manifest", e)
		}
		rd := s.newAuthObjAt(m)
		b := make([]byte, r.Size)
		n, e := rd.ReadAt(b, 0)
		rd.close()
		if e != nil || n != len(b) {
			t.Fatal("body", e, n)
		}
		r.Body = sha256.Sum256(b)
		if !bytes.Equal(wants[r.Body], b) {
			t.Fatal("source bytes")
		}
		r.Alias = fmt.Sprintf("versions/%08d", len(rows))
		rows = append(rows, r)
		entries = append(entries, snapshotEntryV1{Key: r.Alias, ManifestUUID: r.Manifest, ManifestSHA256: hex.EncodeToString(r.SHA[:]), Size: r.Size, ETag: r.ETag, ContentType: r.Type})
	}
	for i := 0; i < 64; i++ {
		hist, cur, e := s.ListVersions("b", key(i))
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range hist {
			add(historyRow1083{Key: key(i), Version: r.versionID, Manifest: r.manifestUUID, SHA: r.manifestSHA256, Size: r.size, ETag: r.etag, Type: r.contentType, ArchivedAt: r.archivedAt, Reason: r.reason, Seq: r.seq})
		}
		if cur != nil {
			add(historyRow1083{Key: key(i), Manifest: cur.manifestUUID, SHA: cur.manifestSHA256, Size: cur.size, ETag: cur.etag, Type: cur.contentType, Seq: cur.seq, Current: true})
		}
	}
	raw, e := json.Marshal(rows)
	if e != nil {
		t.Fatal(e)
	}
	cat, e := s.PutObject("b", "catalog", raw, "application/json", nil)
	if e != nil {
		t.Fatal(e)
	}
	entries = append([]snapshotEntryV1{{Key: "catalog", ManifestUUID: cat.manifestUUID, ManifestSHA256: hex.EncodeToString(cat.manifestSHA256[:]), Size: cat.size, ETag: cat.etag, ContentType: cat.contentType}}, entries...)
	id := newUUIDv7()
	if e = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}); e != nil {
		t.Fatal(e)
	}
	export := func(name string, roots []archiveRoot) (string, ArchiveStats) {
		p := filepath.Join(dir, name+".tar")
		f, e := os.Create(p)
		if e != nil {
			t.Fatal(e)
		}
		st, e := writeArchive(s, nil, roots, f, archiveOptions{codec: archGzip, workers: 1})
		if e != nil {
			t.Fatal(e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
		v, e := verifyArchives([]string{p})
		if e != nil || len(v) != 1 || v[0].ID != st.ID {
			t.Fatal("archive proof", e)
		}
		return p, st
	}
	_, phaseStats := export("phases", phase)
	path, capsuleStats := export("capsule", []archiveRoot{{Kind: "snapshot", ID: id}})
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("source deep", v, e)
	}
	s.Close()
	s = nil
	// Only the native archive is supplied to the reader; no source store path.
	reader, e := openBundles([]string{path}, true)
	if e != nil {
		t.Fatal(e)
	}
	defer closeBundles(reader)
	read := func(k string, n int64) []byte {
		r, e := reader.SnapshotOpenFile(id, k)
		if e != nil || r.Size != n {
			t.Fatal("archive alias", k, e)
		}
		b := make([]byte, n)
		got, e := r.ReadAt(b, 0)
		if e != nil || int64(got) != n {
			t.Fatal("read", got, e)
		}
		return b
	}
	back := read("catalog", int64(len(raw)))
	var decoded []historyRow1083
	if !bytes.Equal(back, raw) || json.Unmarshal(back, &decoded) != nil || !reflect.DeepEqual(rows, decoded) {
		t.Fatal("exact portable history descriptor")
	}
	var reasons, current, deleted int
	var idsMatch int
	d, e := reader.readSnapshot(id)
	if e != nil || len(d.Entries) != len(entries) {
		t.Fatal("snapshot aliases", e)
	}
	for i, r := range rows {
		if r.Current {
			current++
		} else {
			reasons++
			if r.Reason == historyReasonDeleted {
				deleted++
			}
		}
		b := read(r.Alias, r.Size)
		if sha256.Sum256(b) != r.Body || !bytes.Equal(b, wants[r.Body]) {
			t.Fatal("exact portable body", r.Alias)
		}
		if d.Entries[i+1].ManifestUUID == r.Manifest && d.Entries[i+1].ManifestSHA256 == hex.EncodeToString(r.SHA[:]) {
			idsMatch++
		}
	}
	if reasons == 0 || deleted == 0 || current == 0 {
		t.Fatal("coverage")
	}
	t.Logf("historyarchive1083 rows=%d historical=%d deleted=%d current=%d companion_bytes=%d exact_native_manifest_ids=%d phase_archive=%d capsule_archive=%d phase_records=%d capsule_records=%d", len(rows), reasons, deleted, current, len(raw), idsMatch, phaseStats.ArchiveBytes, capsuleStats.ArchiveBytes, phaseStats.Records, capsuleStats.Records)
}
