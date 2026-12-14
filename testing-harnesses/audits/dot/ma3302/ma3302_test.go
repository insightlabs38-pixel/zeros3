package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestMA3302NoStubsKeepOriginalBarrier(t *testing.T) {
	if remoteBodyCount.Load() != 0 {
		t.Fatal("isolated control already has stubs")
	}
	d := t.TempDir()
	r := newDF22Remote(t)
	mustOK(t, RemoteInit(d, remoteConfig{Endpoint: r.url, Bucket: r.bucket, Prefix: "unused-control", Region: "us-east-1"}))
	s, e := OpenStore(d)
	mustOK(t, e)
	defer s.Close()
	rs, e := remoteStoreFor(d)
	mustOK(t, e)
	x, ok := rs.fills.startBG()
	if !ok {
		t.Fatal("failed to admit isolated hold")
	}
	defer rs.fills.doneBG(x)
	done := make(chan error, 1)
	go func() {
		v, e := s.Verify(true)
		if e == nil && !v.OK() {
			e = fmt.Errorf("local verification issues: %v", v.Issues)
		}
		done <- e
	}()
	select {
	case e := <-done:
		mustOK(t, e)
	case <-time.After(3 * time.Second):
		t.Fatal("Verify waited despite no registered stubs")
	}
	t.Log("MA3302 exact no-stub guard does not wait on the existing held fill")
}

func TestMA3302LazyPlannerAndExistingBarrier(t *testing.T) {
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	rd, rBodies := df22Store(t, 2, 2<<20)
	remote := newDF22Remote(t)
	mustOK(t, RemoteInit(rd, remoteConfig{Endpoint: remote.url, Bucket: remote.bucket, Prefix: "peer", Region: "us-east-1"}))
	q, e := OpenStore(rd)
	mustOK(t, e)
	defer q.Close()
	op := DefaultRemoteOffloadOptions()
	op.Apply = true
	rep, e := q.remoteOffload(op)
	mustOK(t, e)
	if rep.Packs == 0 || !q.hasRemoteBodies() {
		t.Fatal("fixture has no genuine peer stub")
	}
	ld, lBodies := df22Store(t, 2, 2<<20)
	mustOK(t, RemoteInit(ld, remoteConfig{Endpoint: remote.url, Bucket: remote.bucket, Prefix: "inactive", Region: "us-east-1"}))
	s, e := OpenStore(ld)
	mustOK(t, e)
	defer s.Close()
	read := func(s *Store, data map[string][]byte) {
		api, sign := newTestServerAndSignerFor(t, s)
		front := httptest.NewServer(api)
		defer front.Close()
		for key, w := range data {
			for _, span := range []bool{false, true} {
				req := mustSignedRequest(t, sign, "GET", front.URL+"/b/"+key, nil)
				status, want := http.StatusOK, w
				if span {
					req.Header.Set("Range", "bytes=13312-17407")
					status, want = http.StatusPartialContent, w[13312:17408]
				}
				r, e := front.Client().Do(req)
				mustOK(t, e)
				body, e := io.ReadAll(r.Body)
				r.Body.Close()
				mustOK(t, e)
				if r.StatusCode != status || !bytes.Equal(body, want) {
					t.Fatal("signed bytes", span, r.StatusCode, len(body))
				}
			}
		}
	}
	read(s, lBodies)
	v, e := s.Verify(true)
	mustOK(t, e)
	if !v.OK() || activeRemoteStore(ld) != nil {
		t.Fatal("unused configured client started during local reads or verify", v.Issues)
	}
	t.Log("MA3302 exact local with remote peer: no new client")

	closeRemoteStore(rd)
	if activeRemoteStore(rd) != nil || remoteCachedAhead(rd) != remoteAheadBytes {
		t.Fatal("cold ahead was not default")
	}
	read(q, rBodies)
	st := activeRemoteStore(rd)
	if st == nil {
		t.Fatal("actual offloaded read did not initialize peer")
	}
	st.fills.settle()
	st.link.mu.Lock()
	st.link.rtt, st.link.bw = .25, 64<<20
	st.link.mu.Unlock()
	if remoteCachedAhead(rd) != 16<<20 {
		t.Fatal("adaptive warm ahead changed")
	}
	token, ok := st.fills.startBG()
	if !ok {
		t.Fatal("could not admit preexisting fill")
	}
	var once sync.Once
	doneBG := func() { once.Do(func() { st.fills.doneBG(token) }) }
	defer doneBG()
	done := make(chan error, 1)
	go func() {
		v, e := q.Verify(true)
		if e == nil && !v.OK() {
			e = fmt.Errorf("deep verify issues: %v", v.Issues)
		}
		done <- e
	}()
	until := time.After(8 * time.Second)
	interval := time.NewTicker(time.Millisecond)
	defer interval.Stop()
	for {
		st.fills.mu.Lock()
		advanced := st.fills.epoch > token
		st.fills.mu.Unlock()
		if advanced {
			break
		}
		select {
		case e := <-done:
			t.Fatal("verify escaped the existing wait", e)
		case <-until:
			t.Fatal("verify did not reach its admitted fill barrier")
		case <-interval.C:
		}
	}
	select {
	case e := <-done:
		t.Fatal("verify failed to wait", e)
	default:
	}
	doneBG()
	select {
	case e := <-done:
		mustOK(t, e)
	case <-time.After(8 * time.Second):
		t.Fatal("verify did not finish after release")
	}
	t.Log("MA3302 exact cold peer initialized; warm ahead and preexisting fill barrier preserved")
}
