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

var backlogHistoryBlock670 bool
var backlogHistoryChunks670 map[[32]byte]bool

func source654(t *testing.T, v string, n int) [][]byte {
	f, e := os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_670_TS"), v+".tgz"))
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
func TestBacklogNativeHistoryBlocks670(t *testing.T) {
	const keys = 2048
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
	// Actual ordinary immutable index body: native manifest and the same snapshot
	// root bind all directory and page data. No separate sidecar proof oracle.
	type pg struct {
		First, Last       string
		Start, Count, Raw int
		Off, Stored       int64
		SHA               [32]byte
	}
	rawMeta, e := descriptor654(rows)
	if e != nil {
		t.Fatal(e)
	}
	mono, e := gz654(rawMeta)
	if e != nil {
		t.Fatal(e)
	}
	var pages []pg
	var payload []byte
	for at := 0; at < len(rows); {
		end := at
		for groups := 0; end < len(rows) && groups < 128; groups++ {
			k := rows[end].Key
			for end < len(rows) && rows[end].Key == k {
				end++
			}
		}
		raw, e := descriptor654(rows[at:end])
		if e != nil {
			t.Fatal(e)
		}
		data, e := gz654(raw)
		if e != nil {
			t.Fatal(e)
		}
		pages = append(pages, pg{rows[at].Key, rows[end-1].Key, at, end - at, len(raw), int64(len(payload)), int64(len(data)), sha256.Sum256(data)})
		payload = append(payload, data...)
		at = end
	}
	draw, e := json.Marshal(pages)
	if e != nil {
		t.Fatal(e)
	}
	dz, e := gz654(draw)
	if e != nil {
		t.Fatal(e)
	}
	packed := binary.LittleEndian.AppendUint64(nil, uint64(len(dz)))
	packed = append(packed, dz...)
	packed = append(packed, payload...)
	stage := func(meta []byte, kind string) snapshotDescriptorV1 {
		done := s.beginOp()
		defer done()
		ing, e := s.ingestStream(bytes.NewReader(meta), true, ingestOptions{size: int64(len(meta)), overlapFlush: true})
		if e != nil {
			t.Fatal(e)
		}
		if kind == "paged" {
			backlogHistoryChunks670 = map[[32]byte]bool{}
			for _, c := range ing.chunks {
				h, e := decodeHexSHA256(c.SHA256)
				if e != nil {
					t.Fatal(e)
				}
				backlogHistoryChunks670[h] = true
			}
		}
		man := buildManifestV1FromRefs(ing.chunks, ing.size, ing.objSHA256, hex.EncodeToString(ing.etagMD5[:]), "application/vnd.zeros3.history-"+kind, nil)
		man.resume = ing.resume
		id, sum, e := s.publishManifestJoined(man, &ing)
		if e != nil {
			t.Fatal(e)
		}
		first := snapshotEntryV1{Key: "history-carrier/!typed-index", ManifestUUID: id, ManifestSHA256: hex.EncodeToString(sum[:]), Size: int64(len(meta)), ETag: man.ETag, ContentType: man.ContentType}
		carrier := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "history-carrier", Entries: append([]snapshotEntryV1{first}, entries...)}
		if e = s.publishSnapshot(carrier); e != nil {
			t.Fatal(e)
		}
		return carrier
	}
	_ = stage(mono, "monolithic")
	pagedroot := stage(packed, "paged")
	defer func() { backlogHistoryBlock670 = false; backlogHistoryChunks670 = nil }()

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

	path0, st0 := makeArchive("paged-stock", []archiveRoot{{Kind: "snapshot", ID: pagedroot.SnapshotID}})
	backlogHistoryBlock670 = true
	path1, st1 := makeArchive("paged-isolated", []archiveRoot{{Kind: "snapshot", ID: pagedroot.SnapshotID}})
	backlogHistoryBlock670 = false
	recordDigest := func(path string) [32]byte {
		f, e := os.Open(path)
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		tr := tar.NewReader(f)
		for {
			h, e := tr.Next()
			if e != nil {
				t.Fatal("exact records member", e)
			}
			if strings.HasSuffix(h.Name, "/records.bin") {
				hash := sha256.New()
				if _, e = io.Copy(hash, tr); e != nil {
					t.Fatal(e)
				}
				return [32]byte(hash.Sum(nil))
			}
		}
	}
	if recordDigest(path0) != recordDigest(path1) {
		t.Fatal("canonical record list changed")
	}
	t.Logf("history_block_isolation rows=%d index_chunks=%d index_body=%d stock_archive=%d isolated_archive=%d record_digest=%x", len(rows), len(backlogHistoryChunks670), len(packed), st0.ArchiveBytes, st1.ArchiveBytes, recordDigest(path0))

	for arm, root := range []snapshotDescriptorV1{pagedroot, pagedroot} {
		path := []string{path0, path1}[arm]
		view, e := openBundles([]string{path}, false)
		if e != nil {
			t.Fatal(e)
		}
		loaded, e := view.readSnapshot(root.SnapshotID)
		if e != nil || len(loaded.Entries) != len(rows)+1 {
			t.Fatal("native complete root proof", e)
		}
		// Same fully verified ordinary root membership in both arms; no direct ordinal catalogue bypass.
		first := loaded.Entries[0]
		digest, e := decodeHexSHA256(first.ManifestSHA256)
		if e != nil {
			t.Fatal(e)
		}
		sn := view.bundles.snaps[root.SnapshotID]
		counter := &readCount654{r: sn.a.f}
		sn.a.f = counter
		for _, profile := range []string{"spread", "clustered"} {
			var appBytes, physical, calls int64
			var cpu, wall time.Duration
			var alloc uint64
			for q := 0; q < 24; q++ {
				ordinal := (q*8191 + 173) % len(rows)
				if profile == "clustered" {
					ordinal = 1024 + (q*31+13)%192
				}
				expected := rows[ordinal]
				view.bundles.loadMu.Lock()
				view.bundles.loaded = nil
				view.bundles.loadMu.Unlock()
				sn.a.mu.Lock()
				sn.a.cache = nil
				sn.a.text = nil
				sn.a.mu.Unlock()
				counter.bytes.Store(0)
				counter.calls.Store(0)
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start, at := time.Now(), cpu654()
				_, m, e := view.readBundleManifest(bundleManifestRef{first.ManifestUUID, digest})
				if e != nil || m.TotalLength != first.Size {
					t.Fatal("native immutable metadata manifest", e)
				}
				r := view.newAuthObjAt(m)
				read := func(off, n int64) []byte {
					out := make([]byte, n)
					k, e := r.ReadAt(out, off)
					if e != nil || int64(k) != n {
						t.Fatal("exact verified native metadata range", e, k, n)
					}
					appBytes += n
					return out
				}
				var got hist654row
				{
					length := int64(binary.LittleEndian.Uint64(read(0, 8)))
					if length <= 0 || length > m.TotalLength-8 {
						t.Fatal("native index directory length")
					}
					d, e := inflate654(read(8, length))
					if e != nil {
						t.Fatal(e)
					}
					var pp []pg
					if e = json.Unmarshal(d, &pp); e != nil {
						t.Fatal(e)
					}
					i, ok := slices.BinarySearchFunc(pp, expected.Key, func(x pg, key string) int {
						if x.Last < key {
							return -1
						}
						if x.First > key {
							return 1
						}
						return 0
					})
					if !ok {
						t.Fatal("selected page")
					}
					p := pp[i]
					if p.Off < 0 || p.Stored < 0 || p.Off > m.TotalLength-8-length || p.Stored > m.TotalLength-8-length-p.Off {
						t.Fatal("native index page span")
					}
					z := read(8+length+p.Off, p.Stored)
					if sha256.Sum256(z) != p.SHA {
						t.Fatal("exact selected page identity")
					}
					plain, e := inflate654(z)
					if e != nil || len(plain) != p.Raw {
						t.Fatal("exact page length", e)
					}
					mm, e := decodeMeta654(plain)
					if e != nil || len(mm) != p.Count {
						t.Fatal("exact page rows", e)
					}
					k := findRow654(mm, expected)
					if k < 0 || p.Start+k != ordinal {
						t.Fatal("exact composite selected ordinal")
					}
					row := mm[k]
					entry := loaded.Entries[1+ordinal]
					sum, e := decodeHexSHA256(entry.ManifestSHA256)
					if e != nil {
						t.Fatal(e)
					}
					got = hist654row{Key: row.Key, Version: row.Version, Reason: row.Reason, Seq: row.Seq, Current: row.Current, ArchivedAt: row.ArchivedAt, ManifestUUID: entry.ManifestUUID, ManifestSHA: sum, Size: entry.Size, ETag: entry.ETag, ContentType: entry.ContentType}
				}
				r.close()
				a1, _ := json.Marshal(got)
				a2, _ := json.Marshal(expected)
				if !bytes.Equal(a1, a2) {
					t.Fatal("native exact typed metadata", q)
				}
				cpu += cpu654() - at
				wall += time.Since(start)
				runtime.ReadMemStats(&b)
				alloc += b.TotalAlloc - a.TotalAlloc
				physical += counter.bytes.Load()
				calls += counter.calls.Load()
				// Original source body proof after timing, same native original root and manifest.
				_, body, e := view.readBundleManifest(bundleManifestRef{got.ManifestUUID, got.ManifestSHA})
				if e != nil {
					t.Fatal(e)
				}
				rd := view.newAuthObjAt(body)
				data := make([]byte, body.TotalLength)
				n, e := rd.ReadAt(data, 0)
				rd.close()
				ref, ok := want[sha256.Sum256(data)]
				if e != nil || int64(n) != body.TotalLength || !ok || !bytes.Equal(data, ref) {
					t.Fatal("exact original body", e)
				}
			}
			t.Logf("native_history_page arm=%d profile=%s requests=24 app_read_bytes=%d physical_archive_bytes=%d physical_archive_calls=%d cpu=%s wall=%s alloc=%d", arm, profile, appBytes, physical, calls, cpu, wall, alloc)
		}
		closeBundles(view)
		v, e := verifyArchives([]string{path})
		if e != nil || len(v) != 1 {
			t.Fatal("native full archive verifier after", e)
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native source deep", e, v.Issues)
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
