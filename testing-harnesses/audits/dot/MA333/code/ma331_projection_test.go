package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type ma331CountWriter struct {
	http.ResponseWriter
	bytes int64
}

func (w *ma331CountWriter) Write(b []byte) (int, error) {
	n, e := w.ResponseWriter.Write(b)
	w.bytes += int64(n)
	return n, e
}

func TestMA331IdentityProjection(t *testing.T) {
	st, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	if e = st.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	impl := NewServer(st, creds, "us-east-1")
	delivered := make(chan int64, 4)
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != zeros3SyncObjectPath {
			impl.ServeHTTP(w, r)
			return
		}
		cw := &ma331CountWriter{ResponseWriter: w}
		impl.ServeHTTP(cw, r)
		delivered <- cw.bytes
	}))
	defer h.Close()
	cfg := syncClientConfig{Endpoint: h.URL, Creds: creds, Region: "us-east-1", Bucket: "b", Metadata: map[string]string{"label": "a value"}}
	body := []byte("ZeroS3 test payload for signed identity projection")
	sum := sha256.Sum256(body)
	digest := hex.EncodeToString(sum[:])
	if e = putSyncChunk(context.Background(), cfg, digest, body); e != nil {
		t.Fatal(e)
	}
	sizes := []int{0, 256, 16384}
	if testing.Short() {
		sizes = []int{0, 256}
	}
	for _, n := range sizes {
		cfg.Key = fmt.Sprintf("test/exotic%%?#-%d", n)
		rows := make([]syncLocalChunk, n)
		for i := range rows {
			rows[i] = syncLocalChunk{SHA256: digest, Length: int64(len(body))}
		}
		plan := buildSyncPlan(rows, int64(len(body))*int64(n))
		if _, e = commitSyncObject(cfg, plan, syncPrecondition{expectAbsent: true}); e != nil {
			t.Fatal(n, e)
		}
		full, e := requestSyncDescriptor(cfg, false, false, "")
		if e != nil || len(full.Chunks) != n {
			t.Fatal(n, e, len(full.Chunks))
		}
		<-delivered
		want := full
		want.Chunks = []syncChunkDescriptor{}
		proj := func(v bool) (syncObjectDescriptor, error) {
			return requestSyncDescriptorProjected331(context.Background(), cfg, false, false, "", v)
		}
		closure, e := requestSyncDescriptorProjected331(context.Background(), cfg, true, false, "", true)
		if e != nil || !reflect.DeepEqual(closure.Chunks, full.Chunks) {
			t.Fatal(n, e, "closure was projected")
		}
		<-delivered
		exists, etag, id, e := describeSyncDestination(cfg)
		if e != nil || !exists || etag != full.ETag || !reflect.DeepEqual(id, descriptorIdentity(full)) {
			t.Fatal(n, e, exists, etag)
		}
		<-delivered
		for i := 0; i < 5; i++ {
			for j := 0; j < 3; j++ {
				arm := (i + j) % 3
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				got, e := proj(arm == 1)
				ns := time.Since(at).Nanoseconds()
				wire := <-delivered
				runtime.ReadMemStats(&b)
				expected := full
				if arm == 1 {
					expected = want
				}
				if e != nil || !reflect.DeepEqual(got, expected) {
					t.Fatal(n, arm, e, len(got.Chunks))
				}
				fmt.Printf("MA331 %d %d %d %d %d %d\n", n, i, arm, ns, b.TotalAlloc-a.TotalAlloc, wire)
			}
		}
	}
	cfg.Key = "missing"
	if yes, _, _, e := describeSyncDestination(cfg); e != nil || yes {
		t.Fatal("missing", yes, e)
	}
}
