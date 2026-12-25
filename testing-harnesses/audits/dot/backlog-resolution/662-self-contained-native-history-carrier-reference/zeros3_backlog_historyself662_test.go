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
	"strings"
	"sync/atomic"
	"syscall"

	"testing"
	"time"
)

func source654(t *testing.T, v string, n int) [][]byte {
	f, e := os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_662_TS"), v+".tgz"))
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

type hist654row struct {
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

func str654(b []byte, s string) []byte {
	b = binary.AppendUvarint(b, uint64(len(s)))
	return append(b, s...)
}
func descriptor654(rows []hist654row) ([]byte, error) {
	b := []byte("DOT-HISTORY-REF-v1\x00")
	b = binary.AppendUvarint(b, uint64(len(rows)))
	for at := 0; at < len(rows); {
		end := at + 1
		for end < len(rows) && rows[end].Key == rows[at].Key {
			end++
		}
		b = str654(b, rows[at].Key)
		b = binary.AppendUvarint(b, uint64(end-at))
		for _, r := range rows[at:end] {
			if r.Current {
				b = append(b, 1)
			} else {
				b = append(b, 0)
			}
			b = binary.AppendUvarint(b, r.Seq)
			b = str654(b, r.Version)
			b = str654(b, r.Reason)
			t, e := r.ArchivedAt.MarshalBinary()
			if e != nil {
				return nil, e
			}
			b = str654(b, string(t))
		}
		at = end
	}
	return b, nil
}

// Test-only reader of our own known healthy descriptor; native archive readers
// load and verify the actual manifest/content records.
func readDescriptor654(b []byte, entries []snapshotEntryV1) ([]hist654row, error) {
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
	var rows []hist654row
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
			rows = append(rows, hist654row{Key: key, Version: ver, ManifestUUID: x.ManifestUUID, ManifestSHA: sha, Size: x.Size, ETag: x.ETag, ContentType: x.ContentType, ArchivedAt: at, Reason: why, Seq: seq, Current: current})
		}
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("descriptor full consumption")
	}
	return rows, nil
}
func gz654(b []byte) ([]byte, error) {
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
func TestBacklogHistorySelfContained662(t *testing.T) {
	const keys = 384
	sources := [][][]byte{source654(t, "3.9.10", keys), source654(t, "4.0.8", keys), source654(t, "4.3.2", keys), source654(t, "4.3.3", keys)}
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
	var rows []hist654row
	for i := 0; i < keys; i++ {
		hist, cur, e := s.ListVersions("b", key(i))
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range hist {
			rows = append(rows, hist654row{Key: key(i), Version: r.versionID, ManifestUUID: r.manifestUUID, ManifestSHA: r.manifestSHA256, Size: r.size, ETag: r.etag, ContentType: r.contentType, ArchivedAt: r.archivedAt, Reason: r.reason, Seq: r.seq})
		}
		if cur != nil {
			rows = append(rows, hist654row{Key: key(i), ManifestUUID: cur.manifestUUID, ManifestSHA: cur.manifestSHA256, Size: cur.size, ETag: cur.etag, ContentType: cur.contentType, Seq: cur.seq, Current: true})
		}
	}
	var entries []snapshotEntryV1
	for i, r := range rows {
		entries = append(entries, snapshotEntryV1{Key: fmt.Sprintf("history-carrier/%08d", i), ManifestUUID: r.ManifestUUID, ManifestSHA256: hex.EncodeToString(r.ManifestSHA[:]), Size: r.Size, ETag: r.ETag, ContentType: r.ContentType})
	}
	rawMeta, e := descriptor654(rows)
	if e != nil {
		t.Fatal(e)
	}
	meta, e := gz654(rawMeta)
	if e != nil {
		t.Fatal(e)
	}
	metaKey := "history-carrier/!typed-index"
	plainCarrier := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "history-carrier", Entries: slices.Clone(entries)}
	if e = s.publishSnapshot(plainCarrier); e != nil {
		t.Fatal("ordinary bodies-only control", e)
	}
	// One ordinary immutable manifest, no live namespace entry. Existing writer
	// grace spans chunk/manifest staging and ordinary snapshot root publication.
	done := s.beginOp()
	defer func() {
		if done != nil {
			done()
		}
	}()
	ing, e := s.ingestStream(bytes.NewReader(meta), true, ingestOptions{size: int64(len(meta)), overlapFlush: true})
	if e != nil {
		t.Fatal(e)
	}
	man := buildManifestV1FromRefs(ing.chunks, ing.size, ing.objSHA256, hex.EncodeToString(ing.etagMD5[:]), "application/vnd.zeros3.history-index+gzip", nil)
	man.resume = ing.resume
	id, sum, e := s.publishManifestJoined(man, &ing)
	if e != nil {
		t.Fatal("native ordinary metadata manifest", e)
	}
	if e = ing.finishIngest(); e != nil {
		t.Fatal("joined metadata ingest", e)
	}
	metaEntry := snapshotEntryV1{Key: metaKey, ManifestUUID: id, ManifestSHA256: hex.EncodeToString(sum[:]), Size: int64(len(meta)), ETag: man.ETag, ContentType: man.ContentType}
	allEntries := append([]snapshotEntryV1{metaEntry}, entries...)
	carrier := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "history-carrier", Entries: allEntries}
	if e = s.publishSnapshot(carrier); e != nil {
		t.Fatal("self-contained ordinary snapshot carrier", e)
	}
	done()
	done = nil
	if _, e = s.lookupObject("b", metaKey); e != errNoSuchKey {
		t.Fatal("no synthetic live object", e)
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
	_, incomplete := makeArchive("every-phase", phases)
	_, baseline := makeArchive("body-only", []archiveRoot{{Kind: "snapshot", ID: plainCarrier.SnapshotID}})
	path, st := makeArchive("self-contained-history", []archiveRoot{{Kind: "snapshot", ID: carrier.SnapshotID}})
	t.Logf("self_contained rows=%d source_typed=%d gzip=%d bodies_only=%d incomplete=%d self_archive=%d extra=%d", len(rows), len(rawMeta), len(meta), baseline.ArchiveBytes, incomplete.ArchiveBytes, st.ArchiveBytes, st.ArchiveBytes-baseline.ArchiveBytes)
	verifyRows := func(label string, view *Store, bundle bool) {
		t.Helper()
		loaded, e := view.readSnapshot(carrier.SnapshotID)
		if e != nil || len(loaded.Entries) != len(rows)+1 {
			t.Fatal(label, "native root descriptor proof", e)
		}
		first := loaded.Entries[0]
		if first.Key != metaKey || first.ManifestSHA256 != metaEntry.ManifestSHA256 || first.ManifestUUID != metaEntry.ManifestUUID {
			t.Fatal(label, "named metadata body identity")
		}
		read := func(entry snapshotEntryV1) []byte {
			digest, e := decodeHexSHA256(entry.ManifestSHA256)
			if e != nil {
				t.Fatal(label, e)
			}
			var m manifestV1
			if bundle {
				_, m, e = view.readBundleManifest(bundleManifestRef{entry.ManifestUUID, digest})
			} else {
				m, e = view.readVerifiedManifest(entry.ManifestUUID, digest)
			}
			if e != nil || m.TotalLength != entry.Size {
				t.Fatal(label, "native manifest", e)
			}
			r := view.newAuthObjAt(m)
			out := make([]byte, m.TotalLength)
			n, e := r.ReadAt(out, 0)
			r.close()
			if e != nil || int64(n) != m.TotalLength {
				t.Fatal(label, "native whole body", e)
			}
			return out
		}
		recovered := read(first)
		if !bytes.Equal(recovered, meta) {
			t.Fatal(label, "native metadata exact body")
		}
		decoded, e := inflate654(recovered)
		if e != nil || !bytes.Equal(decoded, rawMeta) {
			t.Fatal(label, "typed descriptor exact bytes", e)
		}
		actual, e := readDescriptor654(decoded, loaded.Entries[1:])
		if e != nil || len(actual) != len(rows) {
			t.Fatal(label, "typed metadata grammar", e)
		}
		for i, r := range actual {
			a, _ := json.Marshal(r)
			b, _ := json.Marshal(rows[i])
			if !bytes.Equal(a, b) {
				t.Fatal(label, "exact original metadata", i)
			}
			out := read(loaded.Entries[i+1])
			ref, ok := want[sha256.Sum256(out)]
			if !ok || !bytes.Equal(ref, out) {
				t.Fatal(label, "exact original body", i)
			}
		}
		t.Logf("self_contained_verified label=%s versions=%d descriptor_sha=%x", label, len(actual), sha256.Sum256(recovered))
	}
	// Independent portable ordinary archive, no sidecar or source access.
	bundle, e := openBundles([]string{path}, false)
	if e != nil {
		t.Fatal(e)
	}
	verifyRows("portable", bundle, true)
	closeBundles(bundle)
	// Existing ordinary archive importer verifies the records and publishes root
	// only after dependencies; no namespace history installation is claimed.
	dest := t.TempDir()
	result, e := importArchiveFiles(dest, []string{path}, nil)
	if e != nil || len(result.Imported) != 1 {
		t.Fatal("native archive import", e, result)
	}
	s2, e := OpenStore(dest)
	if e != nil {
		t.Fatal(e)
	}
	defer s2.Close()
	verifyRows("imported", s2, false)
	vr, e := s2.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("native imported deep", e, vr.Issues)
	}
	vr, e = s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("source native deep", e, vr.Issues)
	}
}

func cpu654() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

type readCount654 struct {
	r            io.ReaderAt
	bytes, calls atomic.Int64
}

func (c *readCount654) ReadAt(p []byte, off int64) (int, error) {
	n, e := c.r.ReadAt(p, off)
	c.bytes.Add(int64(n))
	c.calls.Add(1)
	return n, e
}
func inflate654(b []byte) ([]byte, error) {
	r, e := gzip.NewReader(bytes.NewReader(b))
	if e != nil {
		return nil, e
	}
	defer r.Close()
	return io.ReadAll(r)
}
func decodeMeta654(b []byte) ([]hist654row, error) {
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
	if !ok || total > 1<<20 {
		return nil, fmt.Errorf("descriptor row count")
	}
	var rows []hist654row
	for len(rows) < int(total) {
		key, ok := str()
		if !ok {
			return nil, fmt.Errorf("key")
		}
		n, ok := uv()
		if !ok || n == 0 || n > total-uint64(len(rows)) {
			return nil, fmt.Errorf("group")
		}
		for j := uint64(0); j < n; j++ {
			if len(b) == 0 || b[0] > 1 {
				return nil, fmt.Errorf("current")
			}
			current := b[0] == 1
			b = b[1:]
			seq, ok := uv()
			if !ok {
				return nil, fmt.Errorf("seq")
			}
			ver, ok := str()
			if !ok {
				return nil, fmt.Errorf("version")
			}
			reason, ok := str()
			if !ok {
				return nil, fmt.Errorf("reason")
			}
			ts, ok := str()
			if !ok {
				return nil, fmt.Errorf("time")
			}
			var at time.Time
			if e := at.UnmarshalBinary([]byte(ts)); e != nil {
				return nil, e
			}
			rows = append(rows, hist654row{Key: key, Seq: seq, Current: current, Version: ver, Reason: reason, ArchivedAt: at})
		}
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("descriptor exact consumption")
	}
	return rows, nil
}

func findRow654(rows []hist654row, want hist654row) int {
	at, _ := slices.BinarySearchFunc(rows, want.Key, func(r hist654row, k string) int { return strings.Compare(r.Key, k) })
	for i := at; i < len(rows) && rows[i].Key == want.Key; i++ {
		if rows[i].Current == want.Current && rows[i].Version == want.Version {
			return i
		}
	}
	return -1
}
