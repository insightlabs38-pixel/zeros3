package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBacklogRef74Lifecycle(t *testing.T) {
	corpus := os.Getenv("ZEROS3_REF74_LIFECYCLE")
	if corpus == "" {
		t.Fatal("supply cert-manager source collection")
	}
	oldSeg := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = oldSeg }()
	oldOn := packRefPresetOn
	defer func() { packRefPresetOn = oldOn }()
	var paths []string
	e := filepath.WalkDir(corpus, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() {
			paths = append(paths, p)
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	slices.Sort(paths)
	objs := map[string][]byte{}
	descs := map[string][]syncChunkDescriptor{}
	rec := map[[32]byte][]byte{}
	var batch []compactCandidate
	for i, p := range paths {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if len(b) == 0 {
			continue
		}
		key := fmt.Sprintf("k%04d", i)
		objs[key] = b
		ch := newCDCChunker(bytes.NewReader(b))
		for {
			v, e := ch.nextView()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatal(e)
			}
			sum := sha256.Sum256(v)
			if _, ok := rec[sum]; !ok {
				rec[sum] = bytes.Clone(v)
				batch = append(batch, compactCandidate{sum: sum, size: int64(len(v))})
			}
			descs[key] = append(descs[key], syncChunkDescriptor{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(v))})
		}
		ch.release()
	}
	read := func(sum [32]byte) ([]byte, error) {
		b, ok := rec[sum]
		if !ok {
			return nil, fmt.Errorf("not found")
		}
		return b, nil
	}
	keys := df132Keys(objs)
	for arm := 0; arm < 2; arm++ {
		t.Run(fmt.Sprint(arm), func(t *testing.T) {
			packRefPresetOn = arm == 1
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			p, es, e := s.stagePack(tierHot, batch, read, func(_ compactCandidate, e error) error { return e }, newPackCompressor())
			mustOK(t, e)
			np := 0
			for _, r := range es {
				if r.codec == packCodecRefPreset {
					np++
				}
			}
			if (np > 0) != (arm == 1) {
				t.Fatalf("expected ordinary/candidate page variant, got %d", np)
			}
			_, e = s.publishPack(tierHot, p, es)
			mustOK(t, e)
			srv := NewServer(s, Credentials{}, "us-east-1")
			for _, key := range keys {
				sum := sha256.Sum256(objs[key])
				req := syncCommitRequest{Protocol: zeros3SyncProtocolVersion, CDC: zeros3SyncCDCFormat, Hash: zeros3SyncHashAlgorithm, Bucket: "b", Key: key, Chunks: descs[key], ObjectSHA256: hex.EncodeToString(sum[:])}
				func() {
					defer s.beginOp()()
					w := httptest.NewRecorder()
					srv.commitSyncRequest(w, req)
					if w.Code != 200 {
						t.Fatalf("commit %d %s", w.Code, w.Body.String())
					}
				}()
			}
			b5CheckAll(t, s, objs)
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatalf("verify %v %+v", e, v.Issues)
			}
			entries, e := s.captureSnapshotEntries("b", "")
			mustOK(t, e)
			snap := newUUIDv7()
			mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snap, CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}))
			mustOK(t, s.Close())
			out, dst := filepath.Join(t.TempDir(), "b.zs3b"), filepath.Join(t.TempDir(), "dst")
			_, e = exportBundleFile(dir, snap, out, true)
			mustOK(t, e)
			_, e = importBundleFile(dst, out)
			mustOK(t, e)
			s, e = OpenStore(dst)
			mustOK(t, e)
			desc, e := s.readSnapshot(snap)
			mustOK(t, e)
			if len(desc.Entries) != len(objs) {
				t.Fatal("snapshot entries differ")
			}
			for _, entry := range desc.Entries {
				sum, e := decodeHexSHA256(entry.ManifestSHA256)
				mustOK(t, e)
				if !bytes.Equal(df35ReadManifest(t, s, entry.ManifestUUID, sum), objs[entry.Key]) {
					t.Fatal("bundle bytes differ")
				}
			}
			mustOK(t, s.Close())
			_, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
			mustOK(t, e)
			remote := newDF22Remote(t)
			s = df23Offload(t, dir, remote, "")
			mustOK(t, s.Close())
			df132Reset()
			s, rs := df23Restart(t, dir)
			defer s.Close()
			// Same actual source order and range choices for both arms; report
			// loopback remote fetches independently of native proof qualification.
			before := rs.snapshot()
			at := time.Now()
			for _, key := range keys {
				_, b, e := s.GetObject("b", key)
				if e != nil || !bytes.Equal(b, objs[key]) {
					t.Fatalf("remote whole %v", e)
				}
			}
			elapsed := time.Since(at)
			stats := remoteStatsDelta(rs.snapshot(), before)
			t.Logf("arm=%d preset=%d actual_objects=%d remote whole GETs=%d bytes=%d elapsed=%s", arm, np, len(keys), stats.Gets, stats.GetBytes, elapsed)
			b5CheckAll(t, s, objs)
			v, e = s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatalf("remote deep verify %v %+v", e, v.Issues)
			}
		})
	}
}
