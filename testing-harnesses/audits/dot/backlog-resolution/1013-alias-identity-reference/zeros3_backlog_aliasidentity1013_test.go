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
func TestBacklogAliasIdentity1013(t *testing.T) {
	root := os.Getenv("ZEROS3_ALIAS1013_ROOT")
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
		rows   []row1013
		groups []group1013
		dest   string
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
		var retained []group1013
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
			if capn == 64 {
				retained = groups
			}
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
		for _, g := range f.groups {
			if e = verifyGroup1013(s, g, sourceSnap.Entries, f.rows); e != nil {
				t.Fatal("after mutation", e)
			}
		}
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("native deep", e, vr.Issues)
	}
	t.Logf("aliasidentity1013 reopened exact original identities=%d snapshot_sha=%x", 2*len(entries), frameSHA)
}
