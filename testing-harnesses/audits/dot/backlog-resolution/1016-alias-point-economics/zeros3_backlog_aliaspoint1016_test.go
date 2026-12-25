package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func alloc1013(dir string) (logical, physical int64, e error) {
	e = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		f, e := d.Info()
		if e != nil {
			return e
		}
		if f.Mode().IsRegular() {
			logical += f.Size()
			if st, ok := f.Sys().(*syscall.Stat_t); ok {
				physical += st.Blocks * 512
			}
		}
		return nil
	})
	return
}
func manifestRaw1013(s *Store, r snapshotEntryV1) ([]byte, error) {
	sum, e := decodeHexSHA256(r.ManifestSHA256)
	if e != nil {
		return nil, e
	}
	b, _, e := s.loadManifestBytesV(r.ManifestUUID, sum, nil)
	if e != nil {
		return nil, e
	}
	if sha256.Sum256(b) != sum {
		return nil, fmt.Errorf("manifest identity")
	}
	return b, nil
}
func delta1013(src, dst []byte) []byte {
	var sparse []byte
	if len(src) == len(dst) {
		sparse = append(sparse, 0)
		sparse = binary.AppendUvarint(sparse, uint64(len(dst)))
		at := 0
		for i := 0; i < len(dst); {
			if src[i] == dst[i] {
				i++
				continue
			}
			j := i + 1
			for j < len(dst) && src[j] != dst[j] {
				j++
			}
			sparse = binary.AppendUvarint(sparse, uint64(i-at))
			sparse = binary.AppendUvarint(sparse, uint64(j-i))
			sparse = append(sparse, dst[i:j]...)
			at = j
			i = j
		}
	}
	full := binary.AppendUvarint([]byte{1}, uint64(len(dst)))
	full = append(full, dst...)
	if sparse != nil && len(sparse) < len(full) {
		return sparse
	}
	return full
}
func pull1013(b *[]byte) (uint64, error) {
	v, n := binary.Uvarint(*b)
	if n <= 0 {
		return 0, fmt.Errorf("varint")
	}
	*b = (*b)[n:]
	return v, nil
}
func take1013(b *[]byte, n uint64) ([]byte, error) {
	if n > uint64(len(*b)) {
		return nil, fmt.Errorf("short")
	}
	out := (*b)[:int(n)]
	*b = (*b)[int(n):]
	return out, nil
}
func replayDelta1013(src, b []byte) ([]byte, error) {
	if len(b) == 0 {
		return nil, fmt.Errorf("empty")
	}
	mode := b[0]
	b = b[1:]
	n, e := pull1013(&b)
	if e != nil {
		return nil, e
	}
	if mode == 1 {
		if n != uint64(len(b)) {
			return nil, fmt.Errorf("length")
		}
		return bytes.Clone(b), nil
	}
	if mode != 0 || n != uint64(len(src)) {
		return nil, fmt.Errorf("delta geometry")
	}
	out := bytes.Clone(src)
	at := 0
	for len(b) > 0 {
		skip, e := pull1013(&b)
		if e != nil || skip > uint64(len(out)-at) {
			return nil, fmt.Errorf("skip")
		}
		at += int(skip)
		n, e := pull1013(&b)
		if e != nil || n == 0 || n > uint64(len(out)-at) {
			return nil, fmt.Errorf("run")
		}
		run, e := take1013(&b, n)
		if e != nil {
			return nil, e
		}
		copy(out[at:], run)
		at += int(n)
	}
	return out, nil
}

type row1013 struct {
	key, uuid       string
	sha             [32]byte
	delta, expected []byte
}
type group1013 struct {
	start, count int
	rawlen       int
	sha          [32]byte
	zip          []byte
}

func groupEncode1013(rows []row1013, start int, level int) (group1013, error) {
	var raw []byte
	for _, r := range rows {
		raw = binary.AppendUvarint(raw, uint64(len(r.uuid)))
		raw = append(raw, r.uuid...)
		raw = append(raw, r.sha[:]...)
		raw = binary.AppendUvarint(raw, uint64(len(r.delta)))
		raw = append(raw, r.delta...)
	}
	var b bytes.Buffer
	w, e := flate.NewWriter(&b, level)
	if e != nil {
		return group1013{}, e
	}
	if _, e = w.Write(raw); e != nil {
		w.Close()
		return group1013{}, e
	}
	if e = w.Close(); e != nil {
		return group1013{}, e
	}
	return group1013{start, len(rows), len(raw), sha256.Sum256(raw), b.Bytes()}, nil
}
func verifyGroup1013(s *Store, g group1013, src []snapshotEntryV1, rows []row1013) error {
	r := flate.NewReader(bytes.NewReader(g.zip))
	b, e := io.ReadAll(r)
	ce := r.Close()
	if e != nil || ce != nil || len(b) != g.rawlen || sha256.Sum256(b) != g.sha {
		return fmt.Errorf("group integrity")
	}
	for i := g.start; i < g.start+g.count; i++ {
		n, e := pull1013(&b)
		if e != nil {
			return e
		}
		id, e := take1013(&b, n)
		if e != nil {
			return e
		}
		h, e := take1013(&b, 32)
		if e != nil {
			return e
		}
		n, e = pull1013(&b)
		if e != nil {
			return e
		}
		delta, e := take1013(&b, n)
		if e != nil {
			return e
		}
		row := rows[i]
		if src[i].Key != row.key || string(id) != row.uuid || [32]byte(h) != row.sha {
			return fmt.Errorf("row identity")
		}
		base, e := manifestRaw1013(s, src[i])
		if e != nil {
			return e
		}
		got, e := replayDelta1013(base, delta)
		if e != nil || !bytes.Equal(got, row.expected) || sha256.Sum256(got) != row.sha {
			return fmt.Errorf("exact manifest reconstruction %d %v", i, e)
		}
		var man manifestV1
		if isBinaryManifest(got) {
			man, _, e = expandManifest(got, true, true, nil, s.listNodeStored(nil), nil)
		} else {
			e = json.Unmarshal(got, &man)
		}
		if e != nil || man.ManifestUUID != row.uuid {
			return fmt.Errorf("decoded manifest identity")
		}
	}
	if len(b) != 0 {
		return fmt.Errorf("tail")
	}
	return nil
}
func TestBacklogAliasPoint1016(t *testing.T) {
	root := os.Getenv("ZEROS3_ALIAS1016_ROOT")
	b, e := os.ReadFile(filepath.Join(root, "f49-measure/data/HDFS_2k.log"))
	if e != nil {
		t.Fatal(e)
	}
	raw := bytes.Split(bytes.TrimSpace(b), []byte{'\n'})
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	s.writeBinaryManifests = true
	for _, name := range []string{"src", "fork1", "fork2"} {
		if e = s.CreateBucket(name); e != nil {
			t.Fatal(e)
		}
	}
	for i, p := range raw {
		alias119Put(t, s, "src", fmt.Sprintf("logs/%05d", i), p)
	}
	p, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	alias119Put(t, s, "src", "source.go", p)
	entries, e := s.captureSnapshotEntries("src", "")
	if e != nil {
		t.Fatal(e)
	}
	desc := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "src", Entries: entries}
	if e = s.publishSnapshot(desc); e != nil {
		t.Fatal(e)
	}
	frame, e := os.ReadFile(s.snapshotPath(desc.SnapshotID))
	if e != nil {
		t.Fatal(e)
	}
	frameSHA := sha256.Sum256(frame)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	baseL, baseP, e := alloc1013(dir)
	if e != nil {
		t.Fatal(e)
	}
	type forkData struct {
		rows  []row1013
		files []sidecar1015
		dest  string
	}
	var forks []forkData
	for _, dest := range []string{"fork1", "fork2"} {
		creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
		srv := httptest.NewServer(NewServer(s, creds, defaultRegion))
		cfg := func(b string) syncClientConfig {
			return syncClientConfig{Endpoint: srv.URL, Bucket: b, Creds: creds, Region: defaultRegion, HTTPClient: srv.Client()}
		}
		rep, e := replicateNamespace(namespaceReplicateConfig{Source: cfg("src"), Dest: cfg(dest), DestMustBeAbsent: true})
		srv.Close()
		if e != nil || rep.Failed != 0 || rep.Replicated != len(entries) {
			t.Fatal("native fork", e, rep)
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		nowL, nowP, e := alloc1013(dir)
		if e != nil {
			t.Fatal(e)
		}
		actual, e := s.captureSnapshotEntries(dest, "")
		if e != nil || len(actual) != len(entries) {
			t.Fatal("actual dest", e)
		}
		rows := make([]row1013, len(entries))
		var rawBytes, deltaBytes, fallback int
		for i, src := range entries {
			dst := actual[i]
			if src.Key != dst.Key || src.Size != dst.Size || src.ETag != dst.ETag || src.ContentType != dst.ContentType || src.ManifestUUID == dst.ManifestUUID {
				t.Fatal("distinct native identity", i)
			}
			a, e := manifestRaw1013(s, src)
			if e != nil {
				t.Fatal(e)
			}
			b, e := manifestRaw1013(s, dst)
			if e != nil {
				t.Fatal(e)
			}
			patch := delta1013(a, b)
			if patch[0] == 1 {
				fallback++
			}
			rawBytes += len(b)
			deltaBytes += len(patch)
			rows[i] = row1013{src.Key, dst.ManifestUUID, sha256.Sum256(b), patch, b}
		}
		var retained []sidecar1015
		for _, capn := range []int{1, 16, 64, 256} {
			// Actual framed sidecar reference includes source snapshot ID/hash,
			// destination bucket, total entries and per-group digest and lengths.
			blob := append([]byte("alias1013-test"), frameSHA[:]...)
			blob = binary.AppendUvarint(blob, uint64(len(desc.SnapshotID)))
			blob = append(blob, desc.SnapshotID...)
			blob = binary.AppendUvarint(blob, uint64(len(dest)))
			blob = append(blob, dest...)
			blob = binary.AppendUvarint(blob, uint64(len(rows)))
			var groups []group1013
			at := time.Now()
			for i := 0; i < len(rows); i += capn {
				g, e := groupEncode1013(rows[i:min(i+capn, len(rows))], i, flate.BestSpeed)
				if e != nil {
					t.Fatal(e)
				}
				groups = append(groups, g)
				blob = binary.AppendUvarint(blob, uint64(g.start))
				blob = binary.AppendUvarint(blob, uint64(g.count))
				blob = binary.AppendUvarint(blob, uint64(g.rawlen))
				blob = binary.AppendUvarint(blob, uint64(len(g.zip)))
				blob = append(blob, g.sha[:]...)
				blob = append(blob, g.zip...)
			}
			encWall := time.Since(at)
			at = time.Now()
			for _, g := range groups {
				if e = verifyGroup1013(s, g, entries, rows); e != nil {
					t.Fatal(e)
				}
			}
			wall := time.Since(at)
			path := filepath.Join(t.TempDir(), "sidecar")
			if e = os.WriteFile(path, blob, 0644); e != nil {
				t.Fatal(e)
			}
			l, p, e := alloc1013(filepath.Dir(path))
			if e != nil || l != int64(len(blob)) {
				t.Fatal("actual sidecar bytes", e)
			}
			t.Logf("aliasidentity1013 dest=%s rows=%d cap=%d native_added_logical=%d native_added_physical=%d raw_manifest_bytes=%d delta_bytes=%d fallback=%d sidecar_bytes=%d sidecar_alloc=%d groups=%d encode_ns=%d verify_ns=%d", dest, len(rows), capn, nowL-baseL, nowP-baseP, rawBytes, deltaBytes, fallback, l, p, len(groups), encWall.Nanoseconds(), wall.Nanoseconds())
			retained = append(retained, sidecar1015{path, sha256.Sum256(blob), capn})

		}
		forks = append(forks, forkData{rows, retained, dest})
		baseL, baseP = nowL, nowP
	}
	// Actual source and destination mutations and restart; base snapshot still
	// identifies original source manifests; exact materialized fork identity
	// reconstruction remains unchanged for every original destination row.
	for i := 0; i < 32; i++ {
		alias119Put(t, s, "src", fmt.Sprintf("logs/%05d", i), []byte("source later"))
	}
	for _, f := range forks {
		for i := 0; i < 32; i++ {
			alias119Put(t, s, f.dest, fmt.Sprintf("logs/%05d", i), []byte("fork later"))
			if e = s.DeleteObject(f.dest, fmt.Sprintf("logs/%05d", i+32)); e != nil {
				t.Fatal(e)
			}
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	sourceSnap, e := s.readSnapshot(desc.SnapshotID)
	if e != nil || len(sourceSnap.Entries) != len(entries) {
		t.Fatal("snapshot reopen", e)
	}
	for _, f := range forks {
		// Check the actual native original destination manifest again after
		// source/destination mutation and reopen, not just a cached baseline.
		for _, row := range f.rows {
			ref := snapshotEntryV1{ManifestUUID: row.uuid, ManifestSHA256: fmt.Sprintf("%x", row.sha)}
			got, e := manifestRaw1013(s, ref)
			if e != nil || !bytes.Equal(got, row.expected) {
				t.Fatal("fresh native original destination identity", e)
			}
		}
		for _, file := range f.files {
			at := time.Now()
			idx, e := parseSidecar1015(file, desc.SnapshotID, frameSHA, f.dest, len(f.rows))
			if e != nil {
				t.Fatal(e)
			}
			indexWall := time.Since(at)
			h, e := os.Open(file.path)
			if e != nil {
				t.Fatal(e)
			}
			for _, g := range idx {
				x, e := readGroup1015(h, g)
				if e != nil {
					t.Fatal(e)
				}
				if e = verifyGroup1013(s, x, sourceSnap.Entries, f.rows); e != nil {
					t.Fatal("persisted bytes after reopen", e)
				}
			}
			for _, trace := range []string{"random", "cluster"} {
				for trial := 0; trial < 3; trial++ {
					var ns [3]int64
					var read [3]int64
					var hits [3]int
					var expectedBytes int64
					for i := 0; i < 128; i++ {
						ordinal := ordinal1016(i, len(f.rows), trace)
						expectedBytes += int64(len(f.rows[ordinal].expected))
					}
					for j := 0; j < 3; j++ {
						arm := (j + trial) % 3
						var cache []byte
						last := -1
						at := time.Now()
						for i := 0; i < 128; i++ {
							ordinal := ordinal1016(i, len(f.rows), trace)
							row := f.rows[ordinal]
							var got []byte
							if arm == 0 {
								got, e = manifestRaw1013(s, snapshotEntryV1{ManifestUUID: row.uuid, ManifestSHA256: fmt.Sprintf("%x", row.sha)})
							} else {
								gidx := ordinal / file.cap
								g := idx[gidx]
								var raw []byte
								if arm == 2 && last == gidx {
									raw = cache
									hits[arm]++
								} else {
									x, er := readGroup1015(h, g)
									if er != nil {
										t.Fatal(er)
									}
									read[arm] += int64(g.bytes)
									raw, er = verifiedRaw1016(x)
									if er != nil {
										t.Fatal(er)
									}
									if arm == 2 {
										last = gidx
										cache = raw
									}
								}
								var id string
								var hash [32]byte
								got, id, hash, e = pointRow1016(s, raw, g, sourceSnap.Entries, ordinal)
								if e == nil && (id != row.uuid || hash != row.sha) {
									t.Fatal("independent row identity")
								}
							}
							if e != nil || !bytes.Equal(got, row.expected) {
								t.Fatal("exact point", e)
							}
						}
						ns[arm] = time.Since(at).Nanoseconds()
					}
					t.Logf("aliaspoint1016 dest=%s cap=%d trace=%s trial=%d index_ns=%d native_target_bytes=%d native_ns=%d cold_group_ns=%d memo_group_ns=%d cold_group_bytes=%d memo_group_bytes=%d cache_hits=%d", f.dest, file.cap, trace, trial, indexWall.Nanoseconds(), expectedBytes, ns[0], ns[1], ns[2], read[1], read[2], hits[2])
				}
			}
			h.Close()
		}
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("native deep", e, vr.Issues)
	}
	t.Logf("aliasidentity1013 reopened exact original identities=%d snapshot_sha=%x", 2*len(entries), frameSHA)
}

// Reference-owned on-disk sidecar only. Reconstruct the header and group
// index from actual persisted bytes, verify file SHA and all group coverage,
// then read group payloads through file offsets. No production format.
type sidecar1015 struct {
	path string
	sha  [32]byte
	cap  int
}
type groupIndex1015 struct {
	start, count, rawlen, bytes int
	sha                         [32]byte
	offset                      int64
}

func parseSidecar1015(file sidecar1015, snapshot string, frame [32]byte, dest string, count int) ([]groupIndex1015, error) {
	blob, e := os.ReadFile(file.path)
	if e != nil || sha256.Sum256(blob) != file.sha {
		return nil, fmt.Errorf("sidecar identity %v", e)
	}
	b := blob
	prefix := []byte("alias1013-test")
	if !bytes.HasPrefix(b, prefix) {
		return nil, fmt.Errorf("magic")
	}
	b = b[len(prefix):]
	h, e := take1013(&b, 32)
	if e != nil || [32]byte(h) != frame {
		return nil, fmt.Errorf("frame")
	}
	n, e := pull1013(&b)
	if e != nil {
		return nil, e
	}
	v, e := take1013(&b, n)
	if e != nil || string(v) != snapshot {
		return nil, fmt.Errorf("snapshot")
	}
	n, e = pull1013(&b)
	if e != nil {
		return nil, e
	}
	v, e = take1013(&b, n)
	if e != nil || string(v) != dest {
		return nil, fmt.Errorf("destination")
	}
	n, e = pull1013(&b)
	if e != nil || n != uint64(count) {
		return nil, fmt.Errorf("count")
	}
	var idx []groupIndex1015
	next := 0
	for len(b) > 0 {
		st, e := pull1013(&b)
		if e != nil || st != uint64(next) {
			return nil, fmt.Errorf("group coverage")
		}
		c, e := pull1013(&b)
		if e != nil || c == 0 || c > uint64(file.cap) || c > uint64(count-next) || c != uint64(min(file.cap, count-next)) {
			return nil, fmt.Errorf("group count")
		}
		raw, e := pull1013(&b)
		if e != nil || raw > 1<<28 {
			return nil, fmt.Errorf("group raw size")
		}
		z, e := pull1013(&b)
		if e != nil || z > uint64(len(b)) {
			return nil, fmt.Errorf("group encoded size")
		}
		h, e := take1013(&b, 32)
		if e != nil {
			return nil, e
		}
		off := len(blob) - len(b)
		if _, e = take1013(&b, z); e != nil {
			return nil, e
		}
		idx = append(idx, groupIndex1015{next, int(c), int(raw), int(z), [32]byte(h), int64(off)})
		next += int(c)
	}
	if next != count {
		return nil, fmt.Errorf("final coverage")
	}
	return idx, nil
}
func readGroup1015(f *os.File, g groupIndex1015) (group1013, error) {
	b := make([]byte, g.bytes)
	n, e := f.ReadAt(b, g.offset)
	if e != nil || n != len(b) {
		return group1013{}, fmt.Errorf("point read %v", e)
	}
	return group1013{g.start, g.count, g.rawlen, g.sha, b}, nil
}

func ordinal1016(i, n int, trace string) int {
	if trace == "cluster" {
		return (i/32*613 + i%32 + 11) % n
	}
	return (i*137 + 11) % n
}
func verifiedRaw1016(g group1013) ([]byte, error) {
	r := flate.NewReader(bytes.NewReader(g.zip))
	b, e := io.ReadAll(r)
	ce := r.Close()
	if e != nil || ce != nil || len(b) != g.rawlen || sha256.Sum256(b) != g.sha {
		return nil, fmt.Errorf("verified group identity")
	}
	return b, nil
}

// Read-only reference: verify the complete compact group's bytes and row
// boundaries, but reconstruct only the requested source record. Expected
// native destination bytes are deliberately absent from this function.
func pointRow1016(s *Store, b []byte, g groupIndex1015, src []snapshotEntryV1, ordinal int) ([]byte, string, [32]byte, error) {
	if ordinal < g.start || ordinal >= g.start+g.count {
		return nil, "", [32]byte{}, fmt.Errorf("point outside")
	}
	var id string
	var sum [32]byte
	var delta []byte
	for i := g.start; i < g.start+g.count; i++ {
		n, e := pull1013(&b)
		if e != nil {
			return nil, "", sum, e
		}
		u, e := take1013(&b, n)
		if e != nil {
			return nil, "", sum, e
		}
		h, e := take1013(&b, 32)
		if e != nil {
			return nil, "", sum, e
		}
		n, e = pull1013(&b)
		if e != nil {
			return nil, "", sum, e
		}
		p, e := take1013(&b, n)
		if e != nil {
			return nil, "", sum, e
		}
		if i == ordinal {
			id = string(u)
			sum = [32]byte(h)
			delta = p
		}
	}
	if len(b) != 0 || id == "" {
		return nil, "", sum, fmt.Errorf("row coverage")
	}
	srcRaw, e := manifestRaw1013(s, src[ordinal])
	if e != nil {
		return nil, "", sum, e
	}
	got, e := replayDelta1013(srcRaw, delta)
	if e != nil || sha256.Sum256(got) != sum {
		return nil, "", sum, fmt.Errorf("point manifest identity")
	}
	var man manifestV1
	if isBinaryManifest(got) {
		man, _, e = expandManifest(got, true, true, nil, s.listNodeStored(nil), nil)
	} else {
		e = json.Unmarshal(got, &man)
	}
	if e != nil || man.ManifestUUID != id {
		return nil, "", sum, fmt.Errorf("point decoded identity")
	}
	return got, id, sum, nil
}
