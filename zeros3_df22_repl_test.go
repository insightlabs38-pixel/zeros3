package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// A native batch window whose transfer fails is replicated again object by
// object, so the run completes with per-object isolation instead of failing.
func TestDF22NativeWindowFallsBackPerObject(t *testing.T) {
	_, source, srcCreds, region := newSyncTestServer(t)
	_, destination, dstCreds, dstRegion := newSyncTestServer(t)
	mustOK(t, source.store.CreateBucket("b"))
	mustOK(t, destination.store.CreateBucket("b"))
	bodies := map[string][]byte{}
	for i := range 24 {
		key := fmt.Sprintf("k/%02d", i)
		bodies[key] = genRandomBytes(int64(900+i), 40<<10)
		_, err := source.store.PutObject("b", key, bodies[key], "text/plain", map[string]string{"n": fmt.Sprint(i)})
		mustOK(t, err)
	}
	var refused atomic.Int64
	st := httptest.NewServer(source)
	dt := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == nativeBatchStream {
			refused.Add(1)
			http.Error(w, "injected", http.StatusInternalServerError)
			return
		}
		destination.ServeHTTP(w, r)
	}))
	defer st.Close()
	defer dt.Close()
	var out bytes.Buffer
	cfg := namespaceReplicateConfig{Source: mustPeerConfig(st, srcCreds, region), Dest: mustPeerConfig(dt, dstCreds, dstRegion),
		NativeBatch: true, IfUnchanged: true, Workers: 2, Out: &out}
	cfg.Source.Bucket, cfg.Dest.Bucket = "b", "b"
	result, err := replicateNamespace(cfg)
	mustOK(t, err)
	if !result.OK() || result.Replicated != len(bodies) || refused.Load() == 0 || !bytes.Contains(out.Bytes(), []byte("one at a time")) {
		t.Fatalf("fallback result: %+v refused=%d out=%s", result, refused.Load(), out.String())
	}
	for key, want := range bodies {
		_, got, err := destination.store.GetObject("b", key)
		mustOK(t, err)
		if !bytes.Equal(got, want) {
			t.Fatalf("%s differs", key)
		}
	}
}
