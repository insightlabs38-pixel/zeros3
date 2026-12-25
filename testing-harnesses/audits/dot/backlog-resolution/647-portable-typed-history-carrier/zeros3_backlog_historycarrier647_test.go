package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func source647(t *testing.T, v string, n int) [][]byte {
	f, e := os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_647_TS"), v+".tgz"))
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

type hist647row struct {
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

func str647(b []byte, s string) []byte {
	b = binary.AppendUvarint(b, uint64(len(s)))
	return append(b, s...)
}
func descriptor647(rows []hist647row) ([]byte, error) {
	b := []byte("DOT-HISTORY-REF-v1\x00")
	b = binary.AppendUvarint(b, uint64(len(rows)))
	for at := 0; at < len(rows); {
		end := at + 1
		for end < len(rows) && rows[end].Key == rows[at].Key {
			end++
		}
		b = str647(b, rows[at].Key)
		b = binary.AppendUvarint(b, uint64(end-at))
		for _, r := range rows[at:end] {
			if r.Current {
				b = append(b, 1)
			} else {
				b = append(b, 0)
			}
			b = binary.AppendUvarint(b, r.Seq)
			b = str647(b, r.Version)
			b = str647(b, r.Reason)
			t, e := r.ArchivedAt.MarshalBinary()
			if e != nil {
				return nil, e
			}
			b = str647(b, string(t))
		}
		at = end
	}
	return b, nil
}

// Test-only reader of our own known healthy descriptor; native archive readers
// load and verify the actual manifest/content records.
func readDescriptor647(b []byte, entries []snapshotEntryV1) ([]hist647row, error) {
	magic := []byte("DOT-HISTORY-REF-v1\x00")
	if !bytes.HasPrefix(b, magic) {
		return nil, fmt.Errorf("descriptor magic")
	}
	b = b[len(magic):]
	uv := func() (uint64, bool) {
		n, k := binary.Uvarint(b)
		if k <= 0 {
			return 0, false
		}
		b = b[k:]
		return n, true
	}
	str := func() (string, bool) {
		n, ok := uv()
		if !ok || n > uint64(len(b)) {
			return "", false
		}
		s := string(b[:int(n)])
		b = b[int(n):]
		return s, true
	}
	total, ok := uv()
	if !ok || total != uint64(len(entries)) {
		return nil, fmt.Errorf("descriptor exact row count")
	}
	var rows []hist647row
	for len(rows) < len(entries) {
		key, ok := str()
		if !ok {
			return nil, fmt.Errorf("descriptor key")
		}
		n, ok := uv()
		if !ok || n == 0 || n > uint64(len(entries)-len(rows)) {
			return nil, fmt.Errorf("descriptor group")
		}
		for j := uint64(0); j < n; j++ {
			if len(b) == 0 || b[0] > 1 {
				return nil, fmt.Errorf("descriptor current")
			}
			current := b[0] == 1
			b = b[1:]
			seq, ok := uv()
			if !ok {
				return nil, fmt.Errorf("descriptor sequence")
			}
			ver, ok := str()
			if !ok {
				return nil, fmt.Errorf("descriptor version")
			}
			why, ok := str()
			if !ok {
				return nil, fmt.Errorf("descriptor reason")
			}
			ts, ok := str()
			if !ok {
				return nil, fmt.Errorf("descriptor time")
			}
			var at time.Time
			if e := at.UnmarshalBinary([]byte(ts)); e != nil {
				return nil, e
			}
			x := entries[len(rows)]
			if x.Key != fmt.Sprintf("history-carrier/%08d", len(rows)) {
				return nil, fmt.Errorf("exact carrier ordinal")
			}
			sha, e := decodeHexSHA256(x.ManifestSHA256)
			if e != nil {
				return nil, e
			}
			rows = append(rows, hist647row{Key: key, Version: ver, ManifestUUID: x.ManifestUUID, ManifestSHA: sha, Size: x.Size, ETag: x.ETag, ContentType: x.ContentType, ArchivedAt: at, Reason: why, Seq: seq, Current: current})
		}
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("descriptor full consumption")
	}
	return rows, nil
}
func gz647(b []byte) ([]byte, error) {
	var out bytes.Buffer
	g := gzip.NewWriter(&out)
	if _, e := g.Write(b); e != nil {
		return nil, e
	}
	if e := g.Close(); e != nil {
		return nil, e
	}
	return out.Bytes(), nil
}
func TestBacklogHistoryCarrier647(t *testing.T) {
	const keys = 384
	sources := [][][]byte{source647(t, "3.9.10", keys), source647(t, "4.0.8", keys), source647(t, "4.3.2", keys), source647(t, "4.3.3", keys)}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	key := func(i int) string { return fmt.Sprintf("source/%05d", i) }
	want := map[[32]byte][]byte{}
	var phases []archiveRoot
	for round, bodies := range sources {
		for i, b := range bodies {
			if round == 3 && i%10 == 0 {
				continue
			}
			want[sha256.Sum256(b)] = b
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
			if e == nil {
				_, e = s.commitIngested("b", key(i), ing, "application/octet-stream", nil, putCondition{})
			}
			done()
			if e != nil {
				t.Fatal(e)
			}
		}
		if round == 2 {
			for i := 0; i < keys; i += 5 {
				if e = s.DeleteObject("b", key(i)); e != nil {
					t.Fatal(e)
				}
			}
		}
		ent, e := s.captureSnapshotEntries("b", "source")
		if e != nil {
			t.Fatal(e)
		}
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "source", Entries: ent}
		if e = s.publishSnapshot(d); e != nil {
			t.Fatal(e)
		}
		phases = append(phases, archiveRoot{Kind: "snapshot", ID: d.SnapshotID})
	}
	var rows []hist647row
	for i := 0; i < keys; i++ {
		hist, cur, e := s.ListVersions("b", key(i))
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range hist {
			rows = append(rows, hist647row{Key: key(i), Version: r.versionID, ManifestUUID: r.manifestUUID, ManifestSHA: r.manifestSHA256, Size: r.size, ETag: r.etag, ContentType: r.contentType, ArchivedAt: r.archivedAt, Reason: r.reason, Seq: r.seq})
		}
		if cur != nil {
			rows = append(rows, hist647row{Key: key(i), ManifestUUID: cur.manifestUUID, ManifestSHA: cur.manifestSHA256, Size: cur.size, ETag: cur.etag, ContentType: cur.contentType, Seq: cur.seq, Current: true})
		}
	}
	var entries []snapshotEntryV1
	for i, r := range rows {
		entries = append(entries, snapshotEntryV1{Key: fmt.Sprintf("history-carrier/%08d", i), ManifestUUID: r.ManifestUUID, ManifestSHA256: hex.EncodeToString(r.ManifestSHA[:]), Size: r.Size, ETag: r.ETag, ContentType: r.ContentType})
	}
	carrier := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "history-carrier", Entries: entries}
	if e = s.publishSnapshot(carrier); e != nil {
		t.Fatal("test-only ordinary snapshot carrier", e)
	}
	dir := t.TempDir()
	makeArchive := func(label string, roots []archiveRoot) (string, ArchiveStats) {
		t.Helper()
		path := filepath.Join(dir, label+".tar")
		f, e := os.Create(path)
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
		vr, e := verifyArchives([]string{path})
		if e != nil || len(vr) != 1 || vr[0].ID != st.ID {
			t.Fatal("complete native archive verify", e)
		}
		return path, st
	}
	_, baseline := makeArchive("every-phase", phases)
	_, st := makeArchive("history-carrier", []archiveRoot{{Kind: "snapshot", ID: carrier.SnapshotID}})
	full, e := json.Marshal(rows)
	if e != nil {
		t.Fatal(e)
	}
	fullgz, e := gz647(full)
	if e != nil {
		t.Fatal(e)
	}
	raw, e := descriptor647(rows)
	if e != nil {
		t.Fatal(e)
	}
	encoded, e := gz647(raw)
	if e != nil {
		t.Fatal(e)
	}
	// External test wrapper metadata names exact native archive identity, root and sidecar SHA.
	type receipt647 struct {
		Kind, ArchiveFile, ArchiveID, CarrierRoot, DescriptorFile, DescriptorSHA string
		Rows                                                                     int
	}
	info, e := json.Marshal(receipt647{"DOT-HISTORY-REF-v1", "history-carrier.tar", st.ID, carrier.SnapshotID, "history-descriptor.gz", fmt.Sprintf("%x", sha256.Sum256(encoded)), len(rows)})
	if e != nil {
		t.Fatal(e)
	}
	side := filepath.Join(dir, "history-descriptor.gz")
	if e = os.WriteFile(side, encoded, 0600); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(dir, "history-reference.json"), info, 0600); e != nil {
		t.Fatal(e)
	}
	// Independently reload the wrapper receipt, verify named native archive
	// identity and exact sidecar, then resolve the carrier by receipt root.
	infoRead, e := os.ReadFile(filepath.Join(dir, "history-reference.json"))
	if e != nil {
		t.Fatal(e)
	}
	var receipt receipt647
	if e = json.Unmarshal(infoRead, &receipt); e != nil || receipt.Kind != "DOT-HISTORY-REF-v1" || receipt.ArchiveFile != "history-carrier.tar" || receipt.DescriptorFile != "history-descriptor.gz" || receipt.Rows != len(rows) {
		t.Fatal("exact wrapper receipt", e)
	}
	archived := filepath.Join(dir, receipt.ArchiveFile)
	proof, e := verifyArchives([]string{archived})
	if e != nil || len(proof) != 1 || proof[0].ID != receipt.ArchiveID {
		t.Fatal("receipt native archive identity", e)
	}
	read, e := os.ReadFile(filepath.Join(dir, receipt.DescriptorFile))
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(read)) != receipt.DescriptorSHA {
		t.Fatal("receipt sidecar identity", e)
	}

	gz, e := gzip.NewReader(bytes.NewReader(read))
	if e != nil {
		t.Fatal(e)
	}
	back, e := io.ReadAll(gz)
	if e != nil || gz.Close() != nil || !bytes.Equal(back, raw) {
		t.Fatal("exact descriptor bytes", e)
	}
	// Open only portable archive files, not the source tree's data.
	bv, e := openBundles([]string{archived}, false)
	if e != nil {
		t.Fatal(e)
	}
	defer closeBundles(bv)
	loaded, e := bv.readSnapshot(receipt.CarrierRoot)
	if e != nil || !slices.Equal(loaded.Entries, entries) {
		t.Fatal("exact portable carrier entries", e, len(loaded.Entries))
	}
	restored, e := readDescriptor647(back, loaded.Entries)
	if e != nil {
		t.Fatal(e)
	}
	restoredJSON, e := json.Marshal(restored)
	if e != nil || !bytes.Equal(restoredJSON, full) {
		t.Fatal("exact original version/current metadata order", e)
	}
	var historical, cur, deleted int
	for _, r := range restored {
		if r.Current {
			cur++
		} else {
			historical++
			if r.Reason == historyReasonDeleted {
				deleted++
			}
		}
		_, m, e := bv.readBundleManifest(bundleManifestRef{r.ManifestUUID, r.ManifestSHA})
		if e != nil || m.TotalLength != r.Size {
			t.Fatal("portable exact manifest", e)
		}
		rr := bv.newAuthObjAt(m)
		out := make([]byte, m.TotalLength)
		n, e := rr.ReadAt(out, 0)
		rr.close()
		if e != nil || int64(n) != m.TotalLength {
			t.Fatal("portable original version body", e, n)
		}
		v, ok := want[sha256.Sum256(out)]
		if !ok || !bytes.Equal(v, out) {
			t.Fatal("portable original source mismatch")
		}
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("native source deep", e, vr.Issues)
	}
	t.Logf("portable_history_reference rows=%d historical=%d current=%d deleted=%d native_every_phase_bytes=%d native_carrier_bytes=%d descriptor_json_raw=%d descriptor_json_gzip=%d typed_raw=%d typed_gzip=%d reference_info_bytes=%d complete_wrapper_bytes=%d original_metadata_sha=%x native_archive_id=%s", len(rows), historical, cur, deleted, baseline.ArchiveBytes, st.ArchiveBytes, len(full), len(fullgz), len(raw), len(encoded), len(info), st.ArchiveBytes+int64(len(encoded)+len(info)), sha256.Sum256(full), st.ID)
}
