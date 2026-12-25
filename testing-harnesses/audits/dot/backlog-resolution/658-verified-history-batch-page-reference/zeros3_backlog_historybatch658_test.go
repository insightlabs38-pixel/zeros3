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
	f, e := os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_658_TS"), v+".tgz"))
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
func TestBacklogHistoryBatchLookup658(t *testing.T) {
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
		First, Last  string
		Start, Count int
		Off, Stored  int64
		SHA          [32]byte
	}
	for _, keyLimit := range []int{128} {
		t.Run(fmt.Sprint(keyLimit), func(t *testing.T) {
			var dirRows []pg
			var payload []byte
			for at := 0; at < len(rows); {
				end := at
				groups := 0
				for end < len(rows) && groups < keyLimit {
					key := rows[end].Key
					for end < len(rows) && rows[end].Key == key {
						end++
					}
					groups++
				}
				part, e := descriptor654(rows[at:end])
				if e != nil {
					t.Fatal(e)
				}
				stored, e := gz654(part)
				if e != nil {
					t.Fatal(e)
				}
				dirRows = append(dirRows, pg{rows[at].Key, rows[end-1].Key, at, end - at, int64(len(payload)), int64(len(stored)), sha256.Sum256(stored)})
				payload = append(payload, stored...)
				at = end
			}
			dirRaw, e := json.Marshal(dirRows)
			if e != nil {
				t.Fatal(e)
			}
			directory, e := gz654(dirRaw)
			if e != nil {
				t.Fatal(e)
			}
			// Test-only exact sidecar identity; actual physical page file and directory bytes.
			directorySHA := sha256.Sum256(directory)
			side := filepath.Join(dir, fmt.Sprintf("history-pages-%d.bin", keyLimit))
			if e = os.WriteFile(side, payload, 0600); e != nil {
				t.Fatal(e)
			}
			dirPath := filepath.Join(dir, fmt.Sprintf("history-pages-%d.json.gz", keyLimit))
			if e = os.WriteFile(dirPath, directory, 0600); e != nil {
				t.Fatal(e)
			}
			f, e := os.Open(side)
			if e != nil {
				t.Fatal(e)
			}
			defer f.Close()
			view, e := openBundles([]string{path}, false)
			if e != nil {
				t.Fatal(e)
			}
			defer closeBundles(view)
			sn := view.bundles.snaps[carrier.SnapshotID]
			if sn == nil || sn.a == nil || sn.root.Base != "" || sn.root.Lines != uint64(len(rows)+1) {
				t.Fatal("actual canonical single-root carrier directory")
			}
			counter := &readCount654{r: sn.a.f}
			sn.a.f = counter
			t.Logf("paged_sidecar keys_per_page=%d pages=%d directory_bytes=%d payload_bytes=%d total=%d mono_gzip=%d", keyLimit, len(dirRows), len(directory), len(payload), len(directory)+len(payload), len(monoZ))
			for _, profile := range []string{"spread", "clustered"} {
				for round := 0; round < 2; round++ {
					for j := 0; j < 2; j++ {
						arm := (round + j) % 2
						var metaBytes int64
						var monoCache []hist654row
						var pageDirs []pg
						pageCache := map[int][]hist654row{}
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
						start, currentCPU := time.Now(), cpu654()
						for query := 0; query < 48; query++ {
							ordinal := (query*8191 + 173) % len(rows)
							if profile == "clustered" {
								ordinal = 1024 + (query*31+13)%192
							}
							expected := rows[ordinal]

							var actual hist654row
							if arm == 0 {
								// A batch can parse and verify the ordinary descriptor once.
								if monoCache == nil {
									loaded, e := view.readSnapshot(carrier.SnapshotID)
									if e != nil {
										t.Fatal(e)
									}
									raw, e := inflate654(monoZ)
									if e != nil {
										t.Fatal(e)
									}
									monoCache, e = readDescriptor654(raw, loaded.Entries)
									if e != nil {
										t.Fatal(e)
									}
									metaBytes += int64(len(monoZ))
								}
								idx := findRow654(monoCache, expected)
								if idx != ordinal {
									t.Fatal("exact stock key/version rank")
								}
								actual = monoCache[idx]

							} else {
								// Already independently verified, unchanged local test archive only.
								// Direct catalogue ordinal is a reference, not a new production proof.
								if pageDirs == nil {
									db, e := os.ReadFile(dirPath)
									if e != nil || sha256.Sum256(db) != directorySHA {
										t.Fatal("exact directory identity", e)
									}
									plain, e := inflate654(db)
									if e != nil {
										t.Fatal(e)
									}
									if e = json.Unmarshal(plain, &pageDirs); e != nil {
										t.Fatal(e)
									}
									metaBytes += int64(len(db))
								}
								rr := pageDirs

								i, ok := slices.BinarySearchFunc(rr, expected.Key, func(x pg, key string) int {
									if x.Last < key {
										return -1
									}
									if x.First > key {
										return 1
									}
									return 0
								})
								if !ok {
									t.Fatal("exact typed page membership")
								}
								page := rr[i]
								mm := pageCache[i]
								if mm == nil {
									buf := make([]byte, page.Stored)
									if _, e = f.ReadAt(buf, page.Off); e != nil || sha256.Sum256(buf) != page.SHA {
										t.Fatal("exact typed page bytes", e)
									}
									plain, e := inflate654(buf)
									if e != nil {
										t.Fatal(e)
									}
									mm, e = decodeMeta654(plain)
									if e != nil || len(mm) != page.Count {
										t.Fatal("exact typed metadata count", e)
									}
									pageCache[i] = mm
									metaBytes += page.Stored
								}

								local := findRow654(mm, expected)
								rank := page.Start + local
								if rank != ordinal {
									t.Fatal("exact selected typed key/version rank")
								}
								if local < 0 || local >= len(mm) {
									t.Fatal("exact selected row ordinal")
								}
								row := mm[local]
								carrierKey := fmt.Sprintf("history-carrier/%08d", rank)
								line, e := sn.a.line(sn.root.Line + 1 + uint64(rank))
								if e != nil {
									t.Fatal(e)
								}
								var k archiveKeyLine
								if e = json.Unmarshal(line, &k); e != nil || k.Key != carrierKey || k.T != "key" {
									t.Fatal("exact native carrier key line", e)
								}
								var entry snapshotEntryV1
								if k.Own != nil {
									entry = *k.Own
								} else {
									if k.File == nil {
										t.Fatal("missing native file line")
									}
									entry, e = view.bundles.archiveEntry(sn.a, carrierKey, uint64(*k.File))
									if e != nil {
										t.Fatal(e)
									}
								}
								sum, e := decodeHexSHA256(entry.ManifestSHA256)
								if e != nil {
									t.Fatal(e)
								}
								actual = hist654row{Key: row.Key, Version: row.Version, Reason: row.Reason, Seq: row.Seq, Current: row.Current, ArchivedAt: row.ArchivedAt, ManifestUUID: entry.ManifestUUID, ManifestSHA: sum, Size: entry.Size, ETag: entry.ETag, ContentType: entry.ContentType}
							}
							got, e := json.Marshal(actual)
							if e != nil {
								t.Fatal(e)
							}
							wantMeta, e := json.Marshal(expected)
							if e != nil || !bytes.Equal(got, wantMeta) {
								t.Fatal("exact selected original metadata", e, arm, ordinal)
							}
							_, m, e := view.readBundleManifest(bundleManifestRef{actual.ManifestUUID, actual.ManifestSHA})
							if e != nil || m.TotalLength != actual.Size {
								t.Fatal("exact native selected manifest", e)
							}
							rd := view.newAuthObjAt(m)
							out := make([]byte, m.TotalLength)
							n, e := rd.ReadAt(out, 0)
							rd.close()
							if e != nil || int64(n) != m.TotalLength {
								t.Fatal("exact selected whole original body", e)
							}
							ref, ok := want[sha256.Sum256(out)]
							if !ok || !bytes.Equal(ref, out) {
								t.Fatal("actual original source body")
							}
						}
						elapsed, cpu := time.Since(start), cpu654()-currentCPU
						runtime.ReadMemStats(&b)
						t.Logf("batch_history_lookup profile=%s keys_per_page=%d arm=%d round=%d requests=48 metadata_stored_bytes=%d page_count=%d actual_archive_read_bytes=%d actual_archive_read_calls=%d cpu=%s wall=%s alloc=%d", profile, keyLimit, arm, round, metaBytes, len(pageCache), counter.bytes.Load(), counter.calls.Load(), cpu, elapsed, b.TotalAlloc-a.TotalAlloc)
					}
				}
			}

		})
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
