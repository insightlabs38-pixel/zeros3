package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA334WarmWindowResidency(t *testing.T) {
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	var observe atomic.Bool
	inFlight := make(chan uint64, 1)
	host := func(dst bool) (*Store, *httptest.Server) {
		st, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		if e = st.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		impl := NewServer(st, creds, "us-east-1")
		h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if dst && r.URL.Path == nativeBatchCommit && observe.Load() {
				runtime.GC()
				var m runtime.MemStats
				runtime.ReadMemStats(&m)
				inFlight <- m.HeapAlloc
			}
			impl.ServeHTTP(w, r)
		}))
		t.Cleanup(func() { h.Close(); st.Close() })
		return st, h
	}
	_, s := host(false)
	dest, d := host(true)
	sc := syncClientConfig{Endpoint: s.URL, Creds: creds, Region: "us-east-1", Bucket: "b"}
	dc := syncClientConfig{Endpoint: d.URL, Creds: creds, Region: "us-east-1", Bucket: "b"}
	payload := []byte("native MA334 deliberately warm generated CAS body")
	sum := sha256.Sum256(payload)
	name := hex.EncodeToString(sum[:])
	for _, cfg := range []syncClientConfig{sc, dc} {
		if e := putSyncChunk(context.Background(), cfg, name, payload); e != nil {
			t.Fatal(e)
		}
	}
	n, warm := 4096, 12
	if testing.Short() {
		n, warm = 128, 4
	}
	chunks := make([]syncLocalChunk, n)
	for i := range chunks {
		chunks[i] = syncLocalChunk{SHA256: name, Length: int64(len(payload))}
	}
	plan := buildSyncPlan(chunks, int64(n*len(payload)))
	listed := make([]xmlContent, 0, warm+1)
	for i := 0; i <= warm; i++ {
		sc.Key = fmt.Sprintf("object-%03d", i)
		dc.Key = sc.Key
		if _, e := commitSyncObject(sc, plan, syncPrecondition{expectAbsent: true}); e != nil {
			t.Fatal(e)
		}
		if i < warm {
			if _, e := commitSyncObject(dc, plan, syncPrecondition{expectAbsent: true}); e != nil {
				t.Fatal(e)
			}
		}
		listed = append(listed, xmlContent{Key: sc.Key})
	}
	sd, e := discoverZeroS3Sync(sc)
	if e != nil {
		t.Fatal(e)
	}
	dd, e := discoverZeroS3Sync(dc)
	if e != nil {
		t.Fatal(e)
	}
	cfg := namespaceReplicateConfig{Source: sc, Dest: dc, NativeBatch: true, IfUnchanged: true}
	for i := 0; i <= 5; i++ {
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		observe.Store(true)
		at := time.Now()
		var result nsReplicateResult
		e := replicateNativeWindow(cfg, sd, dd, 2, listed, &result)
		duration := time.Since(at)
		observe.Store(false)
		runtime.ReadMemStats(&after)
		if e != nil || !result.OK() || result.Replicated != warm+1 || result.Stats.Unchanged != warm || result.Stats.TotalChunks != (warm+1)*n || result.Stats.UploadedBytes != 0 {
			t.Fatalf("%v %+v", e, result)
		}
		var live uint64
		select {
		case live = <-inFlight:
		default:
			t.Fatal("native commit barrier was not visited")
		}
		if e := dest.DeleteObject("b", dc.Key); e != nil {
			t.Fatal(e)
		}
		if i > 0 {
			fmt.Printf("MA334 %d %d %d %d %d %d\n", n, warm, i, duration.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, int64(live)-int64(before.HeapAlloc))
		}
	}
}
