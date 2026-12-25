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
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"

	"testing"
	"time"
)

func source654(t *testing.T, v string, n int) [][]byte {
	f, e := os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_659_TS"), v+".tgz"))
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
func TestBacklogHistorySkew659(t *testing.T) {
	const keys = 128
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
	// Genuine healthy native history: one high-version-count key and many shallow keys.
	// Source data is derived from actual package members, exact bytes retained.
	for i := 0; i < 4096; i++ {
		b := sources[i%len(sources)][(i/len(sources))%keys]
		want[sha256.Sum256(b)] = b
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", key(0), ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
		if i%1024 == 511 {
			if e = s.DeleteObject("b", key(0)); e != nil {
				t.Fatal(e)
			}
		}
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
	chronology := slices.Clone(rows)
	cmp := func(a, b hist654row) int {
		if c := strings.Compare(a.Key, b.Key); c != 0 {
			return c
		}
		return strings.Compare(a.Version, b.Version)
	}
	slices.SortFunc(rows, cmp)
	hotCount := 0
	for hotCount < len(rows) && rows[hotCount].Key == key(0) {
		hotCount++
	}
	if hotCount < 4096 || hotCount >= len(rows) {
		t.Fatal("deep native history", hotCount)
	}
	for i := 1; i < len(rows); i++ {
		if cmp(rows[i-1], rows[i]) >= 0 {
			t.Fatal("distinct exact key/version identifiers")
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
	path, st := makeArchive("history-carrier", []archiveRoot{{Kind: "snapshot", ID: carrier.SnapshotID}})
	// Carrier source and baseline native archive are genuine and complete.
	full, e := json.Marshal(rows)
	if e != nil {
		t.Fatal(e)
	}
	mono, e := descriptor654(rows)
	if e != nil {
		t.Fatal(e)
	}
	monoZ, e := gz654(mono)
	if e != nil {
		t.Fatal(e)
	}
	allBytes, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	fileSHA := sha256.Sum256(allBytes)
	allBytes = nil
	t.Logf("actual_carrier rows=%d archive=%d incomplete_every_phase=%d monolithic_typed=%d complete_metadata_sha=%x verified_file_sha=%x", len(rows), st.ArchiveBytes, baseline.ArchiveBytes, len(monoZ), sha256.Sum256(full), fileSHA)
	type pg struct {
		FirstKey, FirstVersion, LastKey, LastVersion string
		Start, Count, Raw                            int
		Off, Stored                                  int64
		SHA                                          [32]byte
	}
	for _, bounded := range []bool{false, true} {
		var d []pg
		var payload []byte
		for at := 0; at < len(rows); {
			end := at
			if bounded {
				end = min(at+512, len(rows))
			} else {
				for groups := 0; end < len(rows) && groups < 128; groups++ {
					k := rows[end].Key
					for end < len(rows) && rows[end].Key == k {
						end++
					}
				}
			}
			part, e := descriptor654(rows[at:end])
			if e != nil {
				t.Fatal(e)
			}
			for bounded && len(part) > 64<<10 && end > at+1 {
				end = at + (end-at)/2
				part, e = descriptor654(rows[at:end])
				if e != nil {
					t.Fatal(e)
				}
			}
			packed, e := gz654(part)
			if e != nil {
				t.Fatal(e)
			}
			d = append(d, pg{rows[at].Key, rows[at].Version, rows[end-1].Key, rows[end-1].Version, at, end - at, len(part), int64(len(payload)), int64(len(packed)), sha256.Sum256(packed)})
			payload = append(payload, packed...)
			at = end
		}
		raw, e := json.Marshal(d)
		if e != nil {
			t.Fatal(e)
		}
		dz, e := gz654(raw)
		if e != nil {
			t.Fatal(e)
		}
		expectedDir := sha256.Sum256(dz)
		dirPath, sidePath := filepath.Join(dir, fmt.Sprintf("skew-%t.dir", bounded)), filepath.Join(dir, fmt.Sprintf("skew-%t.pages", bounded))
		if e = os.WriteFile(dirPath, dz, 0600); e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(sidePath, payload, 0600); e != nil {
			t.Fatal(e)
		}
		db, e := os.ReadFile(dirPath)
		if e != nil || sha256.Sum256(db) != expectedDir {
			t.Fatal("exact directory", e)
		}
		raw, e = inflate654(db)
		if e != nil {
			t.Fatal(e)
		}
		var pages []pg
		if e = json.Unmarshal(raw, &pages); e != nil {
			t.Fatal(e)
		}
		f, e := os.Open(sidePath)
		if e != nil {
			t.Fatal(e)
		}
		readPage := func(p pg) []hist654row {
			data := make([]byte, p.Stored)
			if _, e = f.ReadAt(data, p.Off); e != nil || sha256.Sum256(data) != p.SHA {
				t.Fatal("exact page", e)
			}
			plain, e := inflate654(data)
			if e != nil || len(plain) != p.Raw {
				t.Fatal("page exact length", e)
			}
			mm, e := decodeMeta654(plain)
			if e != nil || len(mm) != p.Count {
				t.Fatal("exact rows", e)
			}
			return mm
		}
		var all []hist654row
		var maxRows, maxRaw int
		for _, p := range pages {
			maxRows = max(maxRows, p.Count)
			maxRaw = max(maxRaw, p.Raw)
			all = append(all, readPage(p)...)
		}
		if len(all) != len(rows) {
			t.Fatal("complete metadata row count")
		}
		for i, p := range all {
			q := rows[i]
			if p.Key != q.Key || p.Version != q.Version || p.Seq != q.Seq || p.Reason != q.Reason || p.Current != q.Current || !p.ArchivedAt.Equal(q.ArchivedAt) {
				t.Fatal("all metadata exact", i)
			}
		}
		// Version identifiers are opaque, so chronological listing sorts by captured source sequence.
		order := func(a, b hist654row) int {
			if v := strings.Compare(a.Key, b.Key); v != 0 {
				return v
			}
			if a.Seq < b.Seq {
				return -1
			}
			if a.Seq > b.Seq {
				return 1
			}
			return strings.Compare(a.Version, b.Version)
		}
		slices.SortFunc(all, order)
		copyChron := slices.Clone(chronology)
		slices.SortFunc(copyChron, order)
		for i, p := range all {
			if p.Key != copyChron[i].Key || p.Version != copyChron[i].Version || p.Seq != copyChron[i].Seq {
				t.Fatal("source chronology")
			}
		}
		view, e := openBundles([]string{path}, false)
		if e != nil {
			t.Fatal(e)
		}
		sn := view.bundles.snaps[carrier.SnapshotID]
		if sn == nil || sn.a == nil {
			t.Fatal("carrier")
		}
		for _, profile := range []string{"hot", "shallow"} {
			var metaBytes int64
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			cpu, start := cpu654(), time.Now()
			for i := 0; i < 32; i++ {
				ordinal := (i*127 + 1) % hotCount
				if profile == "shallow" {
					ordinal = hotCount + (i*13)%(len(rows)-hotCount)
				}
				expected := rows[ordinal]
				if profile == "hot" && expected.Key != key(0) {
					t.Fatal("hot fixture key")
				}
				j, ok := slices.BinarySearchFunc(pages, expected, func(p pg, k hist654row) int {
					lo, hi := hist654row{Key: p.FirstKey, Version: p.FirstVersion}, hist654row{Key: p.LastKey, Version: p.LastVersion}
					if cmp(hi, k) < 0 {
						return -1
					}
					if cmp(lo, k) > 0 {
						return 1
					}
					return 0
				})
				if !ok {
					t.Fatal("exact composite page")
				}
				pg := pages[j]
				got := readPage(pg)
				metaBytes += pg.Stored
				k, ok := slices.BinarySearchFunc(got, expected, cmp)
				if !ok || pg.Start+k != ordinal {
					t.Fatal("exact composite ordinal")
				}
				r := got[k]
				if r.Seq != expected.Seq || r.Reason != expected.Reason || r.Current != expected.Current || !r.ArchivedAt.Equal(expected.ArchivedAt) {
					t.Fatal("exact query metadata")
				}
			}
			used, wall := cpu654()-cpu, time.Since(start)
			runtime.ReadMemStats(&b)
			t.Logf("history_skew bounded=%t profile=%s pages=%d max_rows=%d max_raw=%d stored=%d directory=%d selected_read=%d cpu=%s wall=%s alloc=%d", bounded, profile, len(pages), maxRows, maxRaw, len(payload), len(dz), metaBytes, used, wall, b.TotalAlloc-a.TotalAlloc)
		}
		// Full native descriptor verification, every captured manifest identity, selected whole bodies.
		loaded, e := view.readSnapshot(carrier.SnapshotID)
		if e != nil || len(loaded.Entries) != len(rows) {
			t.Fatal("native descriptor proof", e)
		}
		for i, entry := range loaded.Entries {
			r := rows[i]
			if entry.ManifestUUID != r.ManifestUUID || entry.ManifestSHA256 != hex.EncodeToString(r.ManifestSHA[:]) || entry.Size != r.Size {
				t.Fatal("all manifest identity", i)
			}
		}
		for _, ordinal := range []int{0, 1, 31, 511, 1023, 2047, 3071, 4095, len(rows) - 1} {
			actual := rows[ordinal]
			_, m, e := view.readBundleManifest(bundleManifestRef{actual.ManifestUUID, actual.ManifestSHA})
			if e != nil || m.TotalLength != actual.Size {
				t.Fatal("native manifest", e)
			}
			rd := view.newAuthObjAt(m)
			out := make([]byte, m.TotalLength)
			n, e := rd.ReadAt(out, 0)
			rd.close()
			ref, ok := want[sha256.Sum256(out)]
			if e != nil || int64(n) != m.TotalLength || !ok || !bytes.Equal(ref, out) {
				t.Fatal("exact native source body", e)
			}
		}
		closeBundles(view)
		f.Close()
	}

	after, e := os.ReadFile(path)
	if e != nil || sha256.Sum256(after) != fileSHA {
		t.Fatal("same independently verified immutable test file", e)
	}
	v, e := verifyArchives([]string{path})
	if e != nil || len(v) != 1 || v[0].ID != st.ID {
		t.Fatal("complete native verifier again", e)
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("original native store deep", e, vr.Issues)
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
