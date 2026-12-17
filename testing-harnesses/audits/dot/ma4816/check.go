package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA4816ExistingSignedRestore(t *testing.T) {
	old := restoreCompactInventoryMA4816
	restoreCompactInventoryMA4816 = true
	defer func() { restoreCompactInventoryMA4816 = old }()
	t.Run("remote-ordered-conflict-and-delete", TestDF89RestorePipelineMatchesSequential)
	t.Run("current-inline-witness", TestDF100RestoreCommitWitness)
	t.Run("same-store-native-batches", TestDF121RestoreDifferential)
	t.Run("snapshot-session-compatibility", TestDF121RestoreSnapshotReads)
}
func TestMA4816LateTypedErrorAndRetry(t *testing.T) {
	old := restoreCompactInventoryMA4816
	defer func() { restoreCompactInventoryMA4816 = old }()
	c := Credentials{AccessKeyID: "MA4816FIXTURE", SecretAccessKey: "MA4816LocalFixtureSecret123456789"}
	var mutate, requests atomic.Int32
	dst := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { mutate.Add(1); w.WriteHeader(500) }))
	defer dst.Close()
	late := `{"snapshot_id":"id","entries":[{"key":"first","size":19},{"key":"last","size":"bad"}]}`
	src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != zeros3SnapshotShowPath || r.URL.Query().Get("entries") != "1" {
			t.Error("unexpected request after invalid whole inventory", r.Method, r.URL.Path)
			w.WriteHeader(404)
			return
		}
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, late)
	}))
	defer src.Close()
	var failure string
	cfg := restoreNamespaceConfig{Snapshot: syncClientConfig{Endpoint: src.URL, Creds: c, Region: "us-east-1", HTTPClient: src.Client()},
		SnapshotID: "id", Dest: syncClientConfig{Endpoint: dst.URL, Bucket: "out", Creds: c, Region: "us-east-1", HTTPClient: dst.Client()}}
	for _, alternative := range []bool{false, true} {
		restoreCompactInventoryMA4816 = alternative
		_, err := restoreNamespace(cfg)
		if err == nil || mutate.Load() != 0 {
			t.Fatalf("invalid whole response caused publication: %v requests=%d", err, mutate.Load())
		}
		if failure == "" {
			failure = err.Error()
		} else if err.Error() != failure {
			t.Fatal("late typed error changed", err, failure)
		}
	}
	if requests.Load() != 2 {
		t.Fatalf("typed error triggered a retry or different fetch: %d", requests.Load())
	}
	for _, alternative := range []bool{false, true} {
		restoreCompactInventoryMA4816 = alternative
		var attempts atomic.Int32
		control := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body := `{"snapshot_id":"id","object_count":1,"entries":[{"key":"one","size":19}]}`
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Content-Length", strconv.Itoa(len(body)))
			if attempts.Add(1) == 1 {
				body = body[:len(body)-4]
			}
			io.WriteString(w, body)
		}))
		v, err := readRestoreInventoryMA4816(syncClientConfig{Endpoint: control.URL, Creds: c, Region: "us-east-1", HTTPClient: control.Client()}, "id")
		control.Close()
		if err != nil || attempts.Load() != 2 || v.count() != 1 || v.keyAt(0) != "one" {
			t.Fatalf("short-body replay changed: %d %d %v", attempts.Load(), v.count(), err)
		}
	}
}

var ma4816ViewSink restoreInventoryViewMA4816

func TestMA4816RealSignedInventory(t *testing.T) {
	old := restoreCompactInventoryMA4816
	defer func() { restoreCompactInventoryMA4816 = old; ma4816ViewSink = restoreInventoryViewMA4816{} }()
	for _, paged := range []bool{false, true} {
		t.Run(fmt.Sprintf("paged=%v", paged), func(t *testing.T) {
			srcSrv, _, cfg, closeFn := newSnapshotTestServer(t, "b")
			defer closeFn()
			s := srcSrv.store
			if paged {
				mustOK(t, s.enableSnapshotPages())
			}
			seed := []byte("pinned-real-fixture-payload")
			_, err := s.PutObject("b", "seed", seed, "text/plain", nil)
			mustOK(t, err)
			actual, err := s.captureSnapshotEntries("b", "seed")
			mustOK(t, err)
			if len(actual) != 1 {
				actual, err = s.captureSnapshotEntries("b", "")
				mustOK(t, err)
			}
			if len(actual) != 1 {
				t.Fatal("missing captured manifest", len(actual))
			}
			for _, n := range []int{64, 24000} {
				rows := make([]snapshotEntryV1, n)
				for i := range rows {
					rows[i] = actual[0]
					rows[i].Key = fmt.Sprintf("p/%08d-é<&", i)
				}
				id := newUUIDv7()
				mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
					CreatedAt: time.Unix(1712340123, 11).UTC(), SourceBucket: "b", SourcePrefix: "p", Entries: rows}))
				var expected [32]byte
				for round := range 3 {
					for k := range 3 {
						arm := (round + k) % 3
						restoreCompactInventoryMA4816 = arm == 1
						ma4816ViewSink = restoreInventoryViewMA4816{}
						runtime.GC()
						var a, b, c runtime.MemStats
						runtime.ReadMemStats(&a)
						begin := time.Now()
						got, err := readRestoreInventoryMA4816(cfg, id)
						elapsed := time.Since(begin).Nanoseconds()
						if err != nil {
							t.Fatal(err)
						}
						if got.count() != n || got.SourceBucket != "b" || got.SnapshotID != id || got.SourcePrefix != "p" || got.ObjectCount != n {
							t.Fatalf("signed inventory shape changed: %v n=%d", got.snapshotSummary, got.count())
						}
						ma4816ViewSink = got
						runtime.ReadMemStats(&b)
						h := sha256.New()
						for i, want := range rows {
							if got.keyAt(i) != want.Key {
								t.Fatal("key order changed", i)
							}
							io.WriteString(h, got.keyAt(i))
							io.WriteString(h, "\n")
						}
						var sum [32]byte
						copy(sum[:], h.Sum(nil))
						if expected == [32]byte{} {
							expected = sum
						}
						if sum != expected {
							t.Fatal(errors.New("different signed inventory digest"))
						}
						got = restoreInventoryViewMA4816{}
						runtime.GC()
						runtime.ReadMemStats(&c)
						t.Logf("MA4816 paged=%t n=%d round=%d arm=%d ns=%d process_alloc=%d retained=%d", paged, n, round, arm,
							elapsed, b.TotalAlloc-a.TotalAlloc, int64(c.HeapAlloc)-int64(a.HeapAlloc))
						runtime.KeepAlive(ma4816ViewSink)
					}
				}
			}
		})
	}
}
