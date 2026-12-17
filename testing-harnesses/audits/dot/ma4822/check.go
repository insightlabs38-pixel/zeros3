package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA4822WideNativeRestore(t *testing.T) {
	src, _, cfg, closeFn := newSnapshotTestServer(t, "b", "d")
	defer closeFn()
	s := src.store
	payload := []byte("real manifest and payload restored through a wide snapshot inventory")
	_, err := s.PutObject("b", "seed", payload, "text/plain", nil)
	mustOK(t, err)
	original, err := s.captureSnapshotEntries("b", "")
	mustOK(t, err)
	if len(original) != 1 {
		t.Fatal("missing seed")
	}
	if err = s.enableSnapshotPages(); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{8, 512} {
		rows := make([]snapshotEntryV1, n)
		for i := range rows {
			rows[i] = original[0]
			rows[i].Key = fmt.Sprintf("src/%05d-é", i)
		}
		id := newUUIDv7()
		mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
			CreatedAt: time.Unix(1712340123, 11).UTC(), SourceBucket: "b", SourcePrefix: "src", Entries: rows}))
		v, err := readRestoreInventory(cfg, id)
		mustOK(t, err)
		if v.count() != n || (v.keys != nil) != (n == 512) {
			t.Fatalf("unexpected inventory selection at %d", n)
		}
		if n == 8 {
			continue
		}
		counts := &df121RT{base: cfg.HTTPClient.Transport, paths: make(map[string]int)}
		cfg.HTTPClient = &http.Client{Transport: counts}
		dest := cfg
		dest.Bucket = "d"
		save := nsBatchWidth
		nsBatchWidth = 24
		result, err := restoreNamespace(restoreNamespaceConfig{Snapshot: cfg, SnapshotID: id, Dest: dest, DestPrefix: "out"})
		nsBatchWidth = save
		if err != nil || result.Replicated != n || result.Failed != 0 {
			t.Fatalf("wide signed restore: result=%+v err=%v", result, err)
		}
		counts.mu.Lock()
		nativeBatches, individual := counts.paths[nativeBatchNamespace], counts.paths[zeros3SyncCommitPath]
		counts.mu.Unlock()
		if nativeBatches == 0 || individual != 0 {
			t.Fatalf("wide restore did not use native namespace batches: %d native, %d individual", nativeBatches, individual)
		}
		p, err := s.ListObjectsV2("d", "out/", "", "", 1000)
		if err != nil || len(p.contents) != n {
			t.Fatalf("restored namespace count: %d %v", len(p.contents), err)
		}
		for _, i := range []int{0, 1, n / 2, n - 2, n - 1} {
			path := fmt.Sprintf("/d/out/%05d-%%C3%%A9", i)
			resp, body, err := cfg.signAndDo(t.Context(), http.MethodGet, path, nil, nil)
			if err != nil || resp.StatusCode != http.StatusOK || !bytes.Equal(body, payload) {
				t.Fatalf("signed restored read %d: response=%v err=%v body=%q", i, resp, err, body)
			}
		}
	}
}
func TestMA4822WideLateErrorMatchesStock(t *testing.T) {
	reply := `{"snapshot_id":"id","ignored":"` + strings.Repeat("p", restoreCompactInventoryMin) +
		`","entries":[{"key":"first","size":7},{"key":"last","size":"bad"}]}`
	var calls, writes atomic.Int32
	src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, reply)
	}))
	defer src.Close()
	dst := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { writes.Add(1); w.WriteHeader(500) }))
	defer dst.Close()
	cred := Credentials{AccessKeyID: "MA4822FIXTURE", SecretAccessKey: "MA4822LocalFixtureSecret0123456789"}
	cfg := syncClientConfig{Endpoint: src.URL, Creds: cred, Region: "us-east-1", HTTPClient: src.Client()}
	_, stock := showSnapshotRemote(cfg, "id", true)
	_, candidate := restoreNamespace(restoreNamespaceConfig{Snapshot: cfg, SnapshotID: "id", Dest: syncClientConfig{Endpoint: dst.URL,
		Creds: cred, Region: "us-east-1", HTTPClient: dst.Client(), Bucket: "d"}})
	if stock == nil || candidate == nil || candidate.Error() != "restore: "+stock.Error() || writes.Load() != 0 || calls.Load() != 2 {
		t.Fatalf("wide whole reply acceptance changed: stock=%v candidate=%v writes=%d calls=%d", stock, candidate, writes.Load(), calls.Load())
	}
}
