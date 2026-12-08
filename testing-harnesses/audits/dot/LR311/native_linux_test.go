package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLR311NativePendingPage(t *testing.T) {
	useProductionLayout(t)
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("remote-packs"))
	payload := genRandomBytes(311, int(4*remotePageBytes))
	mustPutObject(t, s, "remote-packs", "scratch311/owned", payload, "application/octet-stream", nil)
	srv, signer := newTestServerAndSignerFor(t, s)
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", signer.accessKey)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", signer.secretKey)
	entered, unblock := make(chan struct{}), make(chan struct{})
	var calls atomic.Int64
	var once sync.Once
	release := func() { once.Do(func() { close(unblock) }) }
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			close(entered)
			<-unblock
		}
		srv.ServeHTTP(w, r)
	}))
	defer h.Close()
	defer release()
	c := newRemoteStore(remoteConfig{Endpoint: h.URL, Bucket: "remote-packs", StoreID: "scratch311", Region: "us-east-1"})
	defer c.http.CloseIdleConnections()
	const N = 9
	type result struct {
		b   []byte
		err error
	}
	out := make(chan result, N)
	read := func() {
		b := make([]byte, 192)
		e := c.readAt("owned", int64(len(payload)), b, 71, true)
		out <- result{b, e}
	}
	go read()
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("first request did not reach the signed backend")
	}
	for j := 1; j < N; j++ {
		go read()
	}
	until := time.Now().Add(3 * time.Second)
	for c.stats.Waits.Load() < N-1 && time.Now().Before(until) {
		time.Sleep(time.Millisecond)
	}
	if c.stats.Waits.Load() != N-1 || c.stats.PageMisses.Load() != 1 || c.stats.PageHits.Load() != 0 || calls.Load() != 1 {
		t.Fatalf("wrong pending distribution: waits=%d misses=%d hits=%d backend=%d", c.stats.Waits.Load(), c.stats.PageMisses.Load(), c.stats.PageHits.Load(), calls.Load())
	}
	release()
	for j := 0; j < N; j++ {
		select {
		case got := <-out:
			mustOK(t, got.err)
			if !bytes.Equal(got.b, payload[71:263]) {
				t.Fatal("delayed read returned different bytes")
			}
		case <-time.After(3 * time.Second):
			t.Fatal("reader stopped settling")
		}
	}
	read()
	got := <-out
	mustOK(t, got.err)
	if !bytes.Equal(got.b, payload[71:263]) || calls.Load() != 1 || c.stats.GetBytes.Load() != remotePageBytes || c.stats.PageHits.Load() != 1 {
		t.Fatalf("ready and pending accounting mismatch: backend=%d bytes=%d hits=%d", calls.Load(), c.stats.GetBytes.Load(), c.stats.PageHits.Load())
	}
	t.Logf("LR311 backend=%d returnedBytes=%d wait=%d miss=%d ready=%d exact=true", calls.Load(), c.stats.GetBytes.Load(), c.stats.Waits.Load(), c.stats.PageMisses.Load(), c.stats.PageHits.Load())
}
