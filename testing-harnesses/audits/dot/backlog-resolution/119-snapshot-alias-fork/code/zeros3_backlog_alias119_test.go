package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

func alias119Put(t *testing.T, s *Store, b, k string, p []byte) {
	t.Helper()
	done := s.beginOp()
	ing, e := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p)), overlapFlush: true})
	if e == nil {
		_, e = s.commitIngested(b, k, ing, "text/plain", nil, putCondition{})
	}
	done()
	if e != nil {
		t.Fatal(e)
	}
}
func alias119Read(t *testing.T, s *Store, e snapshotEntryV1) []byte {
	t.Helper()
	id, err := decodeHexSHA256(e.ManifestSHA256)
	if err != nil {
		t.Fatal(err)
	}
	sm, err := s.servedManifest(e.ManifestUUID, id)
	if err != nil {
		t.Fatal(err)
	}
	if sm.man.TotalLength != e.Size {
		t.Fatal("manifest length")
	}
	if e.Size == 0 {
		return nil
	}
	r := s.openBodyReaderFor(sm, byteRange{0, e.Size - 1}, false)
	defer r.close()
	var out []byte
	for {
		p, err := r.next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, p...)
	}
	if int64(len(out)) != e.Size {
		t.Fatal("body length")
	}
	return out
}

type alias119Ref struct {
	SnapshotID   string
	FrameSHA     [32]byte
	Source, Dest string
	Updates      []snapshotEntryV1
	Deleted      []string
}

func TestBacklogAlias119(t *testing.T) {
	root := os.Getenv("ZEROS3_ALIAS119_ROOT")
	b, e := os.ReadFile(filepath.Join(root, "f49-measure/data/HDFS_2k.log"))
	if e != nil {
		t.Fatal(e)
	}
	raw := bytes.Split(bytes.TrimSpace(b), []byte{'\n'})
	if len(raw) < 1900 {
		t.Fatal("log entries")
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	for _, b := range []string{"src", "fork1", "fork2"} {
		if e = s.CreateBucket(b); e != nil {
			t.Fatal(e)
		}
	}
	s.writeBinaryManifests = true
	for i, p := range raw {
		alias119Put(t, s, "src", fmt.Sprintf("logs/%05d", i), p)
	}
	// A shared real large value as mixed object-size control.
	p, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	alias119Put(t, s, "src", "source.go", p)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	baseLogical, basePhysical, e := heat93Allocation(dir)
	if e != nil {
		t.Fatal(e)
	}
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
	afterSnapshotLogical, afterSnapshotPhysical, e := heat93Allocation(dir)
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("snapshot entries=%d actual_added_logical=%d actual_added_allocated=%d frame=%d SHA=%x", len(entries), afterSnapshotLogical-baseLogical, afterSnapshotPhysical-basePhysical, len(frame), frameSHA)
	prevLogical, prevPhysical := afterSnapshotLogical, afterSnapshotPhysical
	for _, dest := range []string{"fork1", "fork2"} {
		creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
		srv := httptest.NewServer(NewServer(s, creds, defaultRegion))
		cfg := func(b string) syncClientConfig {
			return syncClientConfig{Endpoint: srv.URL, Bucket: b, Creds: creds, Region: defaultRegion, HTTPClient: srv.Client()}
		}
		at, cpu := time.Now(), heat93CPU()
		r, e := replicateNamespace(namespaceReplicateConfig{Source: cfg("src"), Dest: cfg(dest), DestMustBeAbsent: true})
		srv.Close()
		if e != nil || r.Failed != 0 || r.Replicated != len(entries) {
			t.Fatal("native full fork", e, r)
		}
		used, wall := heat93CPU()-cpu, time.Since(at)
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		afterLogical, afterPhysical, e := heat93Allocation(dir)
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("fork=%s keys=%d native_added_logical=%d native_added_allocated=%d CPU=%s wall=%s", dest, len(entries), afterLogical-prevLogical, afterPhysical-prevPhysical, used, wall)
		prevLogical, prevPhysical = afterLogical, afterPhysical
	}
	// Independently change source after the native snapshot and real forks.
	for i := 0; i < 20; i++ {
		alias119Put(t, s, "src", fmt.Sprintf("logs/%05d", i), []byte("source later"))
	}
	snap, e := s.readSnapshot(desc.SnapshotID)
	if e != nil || len(snap.Entries) != len(entries) {
		t.Fatal("native immutable snapshot", e)
	}
	original := map[string]snapshotEntryV1{}
	for _, x := range snap.Entries {
		original[x.Key] = x
	}
	for j, dest := range []string{"fork1", "fork2"} {
		count := 20
		if j == 1 {
			count = 200
		}
		changed := map[string]bool{}
		deleted := map[string]bool{}
		for i := 0; i < count; i++ {
			k := fmt.Sprintf("logs/%05d", i*2)
			alias119Put(t, s, dest, k, []byte(fmt.Sprintf("fork %s %d", dest, i)))
			changed[k] = true
			k = fmt.Sprintf("logs/%05d", i*2+1)
			if e = s.DeleteObject(dest, k); e != nil {
				t.Fatal(e)
			}
			deleted[k] = true
			k = fmt.Sprintf("new/%05d", i)
			alias119Put(t, s, dest, k, []byte(fmt.Sprintf("new %s %d", dest, i)))
			changed[k] = true
		}
		actual, e := s.captureSnapshotEntries(dest, "")
		if e != nil {
			t.Fatal(e)
		}
		a := alias119Ref{SnapshotID: desc.SnapshotID, FrameSHA: frameSHA, Source: "src", Dest: dest}
		for k := range deleted {
			a.Deleted = append(a.Deleted, k)
		}
		sort.Strings(a.Deleted)
		clone := map[string]snapshotEntryV1{}
		for k, v := range original {
			clone[k] = v
		}
		for _, k := range a.Deleted {
			delete(clone, k)
		}
		for _, row := range actual {
			if changed[row.Key] {
				a.Updates = append(a.Updates, row)
				clone[row.Key] = row
			}
		}
		if len(clone) != len(actual) {
			t.Fatal("overlay key count")
		}
		var differentIDs int
		for _, row := range actual {
			from, ok := clone[row.Key]
			if !ok || from.Key != row.Key || from.Size != row.Size || from.ETag != row.ETag || from.ContentType != row.ContentType {
				t.Fatal("visible alias metadata", row.Key)
			}
			if from.ManifestUUID != row.ManifestUUID || from.ManifestSHA256 != row.ManifestSHA256 {
				differentIDs++
			}
			if !bytes.Equal(alias119Read(t, s, from), alias119Read(t, s, row)) {
				t.Fatal("visible alias content", row.Key)
			}
		}
		blob, e := json.Marshal(a)
		if e != nil {
			t.Fatal(e)
		}
		path := filepath.Join(t.TempDir(), "alias.json")
		if e = os.WriteFile(path, blob, 0644); e != nil {
			t.Fatal(e)
		}
		var parsed alias119Ref
		by, e := os.ReadFile(path)
		if e != nil || json.Unmarshal(by, &parsed) != nil || parsed.FrameSHA != frameSHA || parsed.SnapshotID != desc.SnapshotID || len(parsed.Updates) != len(a.Updates) || len(parsed.Deleted) != len(a.Deleted) {
			t.Fatal("alias serialized identity")
		}
		t.Logf("alias=%s actual_keys=%d overlay_updates=%d tombstones=%d simulated_bytes=%d simulated_allocated=%d different_manifest_identities=%d", dest, len(actual), len(a.Updates), len(a.Deleted), len(blob), allocatedBytes(path), differentIDs)
	}
	heat93Verify(t, s)
}
