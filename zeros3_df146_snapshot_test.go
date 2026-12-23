package main

// DF146: a snapshot created under a caller's ID is its own receipt. Transplanted from the accepted audit patch
// 080 (origin/audit/dot a89bc48b), with the age limit of absent IDs added.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func df146SnapshotPut(t *testing.T, s *Store, key string, b []byte) {
	t.Helper()
	defer s.beginOp()()
	ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.commitIngested("snap", key, ing, "application/octet-stream", nil, putCondition{}); e != nil {
		t.Fatal(e)
	}
}
func TestDF146SnapshotCreateID(t *testing.T) {
	for _, paged := range []bool{false, true} {
		t.Run(fmt.Sprint(paged), func(t *testing.T) { df146SnapshotLifecycle(t, paged) })
	}
}
func df146SnapshotLifecycle(t *testing.T, paged bool) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("snap"); e != nil {
		t.Fatal(e)
	}
	if paged {
		if e = s.enableSnapshotPages(); e != nil {
			t.Fatal(e)
		}
	}
	df146SnapshotPut(t, s, "prefix/one", []byte("first revision"))
	df146SnapshotPut(t, s, "prefix/two", []byte("second object"))
	creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
	var lost atomic.Bool
	var armed atomic.Bool
	var responses atomic.Int64
	makeServer := func(failFirst bool) *httptest.Server {
		inner := NewServer(s, creds, defaultRegion)
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if failFirst && armed.Load() && r.URL.Path == zeros3SnapshotCreateIDPath && lost.CompareAndSwap(false, true) {
				// The actual signed native request completes. The local response is
				// lost after durable publication, rather than faking a success.
				rec := httptest.NewRecorder()
				inner.ServeHTTP(rec, r)
				if rec.Code != http.StatusOK {
					t.Errorf("first response status %d", rec.Code)
				}
				hj, ok := w.(http.Hijacker)
				if !ok {
					t.Error("owned local fixture has no hijacker")
					return
				}
				c, _, err := hj.Hijack()
				if err != nil {
					t.Error(err)
					return
				}
				c.Close()
				return
			}
			if r.URL.Path == zeros3SnapshotCreateIDPath {
				responses.Add(1)
			}
			inner.ServeHTTP(w, r)
		}))
	}
	ts := makeServer(true)
	defer ts.Close()
	cfg := syncClientConfig{Endpoint: ts.URL, Region: defaultRegion, Creds: creds}
	caps, e := discoverZeroS3Sync(cfg)
	if e != nil || !caps.SnapshotCreateID {
		t.Fatal("capability", e)
	}
	oldInner := NewServer(s, creds, defaultRegion)
	old := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == zeros3SnapshotCreateIDPath {
			http.NotFound(w, r)
			return
		}
		oldInner.ServeHTTP(w, r)
	}))
	oldCfg := cfg
	oldCfg.Endpoint = old.URL
	if _, e = createSnapshotRemoteID(oldCfg, "snap", "prefix", newUUIDv7()); e == nil {
		t.Fatal("old endpoint accepted ID")
	}
	old.Close()
	if ss, e := listSnapshotsRemote(cfg); e != nil || len(ss) != 0 {
		t.Fatal("old route mutated snapshots", e)
	}
	absent := newUUIDv7()
	raw, _ := json.Marshal(snapshotCreateIDRequest{SnapshotID: absent, Bucket: "snap", Prefix: "prefix", RetryOnly: true})
	res, _, e := cfg.signAndDo(t.Context(), http.MethodPost, zeros3SnapshotCreateIDPath, raw, map[string]string{"Content-Type": "application/json"})
	if e != nil || res.StatusCode != http.StatusConflict {
		t.Fatal("absent retry-only may create", e)
	}
	if ss, e := listSnapshotsRemote(cfg); e != nil || len(ss) != 0 {
		t.Fatal("absent retry-only mutated snapshots", e)
	}
	// The first actual lost-reply request must still be selected by fixture.
	lost.Store(false)
	responses.Store(0)
	armed.Store(true)

	id := newUUIDv7()
	sum, e := createSnapshotRemoteID(cfg, "snap", "/prefix/", id)
	if e != nil || sum.SnapshotID != id || sum.ObjectCount != 2 || !lost.Load() || responses.Load() != 1 {
		t.Fatalf("lost reply recovery %v %+v %d", e, sum, responses.Load())
	}
	if paged {
		raw, e := os.ReadFile(s.snapshotPath(id))
		if e != nil || !bytes.HasPrefix(raw, []byte(snapshotPagesMagic)) {
			t.Fatal("paged representation not exercised", e)
		}
	}
	original, e := s.readSnapshot(id)
	if e != nil {
		t.Fatal(e)
	}
	df146SnapshotPut(t, s, "prefix/one", []byte("new revision"))
	df146SnapshotPut(t, s, "prefix/three", []byte("new third"))
	again, e := createSnapshotRemoteID(cfg, "snap", "prefix", id)
	if e != nil || again != sum {
		t.Fatalf("retry captured new state %v %+v", e, again)
	}
	now, e := s.readSnapshot(id)
	if e != nil || !bytes.Equal(df146SnapshotBytes(t, original), df146SnapshotBytes(t, now)) {
		t.Fatal("descriptor changed", e)
	}
	if _, e = createSnapshotRemoteID(cfg, "snap", "other", id); e == nil {
		t.Fatal("scope conflict accepted")
	}
	if _, e = createSnapshotRemoteID(cfg, "snap", "prefix", id[:14]+"4"+id[15:]); e == nil {
		t.Fatal("non-v7 ID accepted")
	}
	if _, e = createSnapshotRemoteID(cfg, "snap", "prefix", df146ID(operationWindow+time.Minute)); e == nil || !strings.Contains(e.Error(), "CommitOutcomeUnknown") {
		t.Fatalf("an old ID made a new snapshot: %v", e)
	}
	// Concurrent equal requests should all name one durable descriptor.
	cid := newUUIDv7()
	var wg sync.WaitGroup
	ch := make(chan snapshotSummary, 8)
	for range 8 {
		wg.Go(func() {
			v, e := createSnapshotRemoteID(cfg, "snap", "prefix", cid)
			if e != nil {
				t.Error(e)
				return
			}
			ch <- v
		})
	}
	wg.Wait()
	close(ch)
	var first snapshotSummary
	count := 0
	for v := range ch {
		if count == 0 {
			first = v
		} else if v != first {
			t.Error("concurrent summaries differ")
		}
		count++
	}
	if count != 8 || first.ObjectCount != 3 {
		t.Fatal("concurrent count")
	}
	list, e := listSnapshotsRemote(cfg)
	if e != nil || len(list) != 2 {
		t.Fatalf("duplicate snapshots: %d %v", len(list), e)
	}
	// Legacy API remains ordinary random-ID creation.
	legacy, e := createSnapshotRemote(cfg, "snap", "prefix")
	if e != nil || legacy.SnapshotID == cid || legacy.SnapshotID == id {
		t.Fatal("legacy compatibility", e)
	}
	ts.Close()
	s.Close()
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	ts2 := makeServer(false)
	defer ts2.Close()
	cfg.Endpoint = ts2.URL
	after, e := createSnapshotRemoteID(cfg, "snap", "prefix", id)
	if e != nil || after != sum {
		t.Fatal("restart retry", e)
	}
	list, e = listSnapshotsRemote(cfg)
	if e != nil || len(list) != 3 {
		t.Fatalf("restart list: %d %v", len(list), e)
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatalf("deep verify %v %v", e, v.Issues)
	}
	t.Logf("lost response reconciled, repeated after mutation and restart exactly, 8 simultaneous requests create 1 descriptor; legacy path distinct, total=%d", len(list))
}
func df146SnapshotBytes(t *testing.T, d snapshotDescriptorV1) []byte {
	t.Helper()
	b, e := encodeSnapshotDescriptor(d)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
