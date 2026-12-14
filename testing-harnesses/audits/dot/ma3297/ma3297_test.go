package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"
)

func TestMA3297UnrelatedRemoteConfigLookups(t *testing.T) {
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	local, localBodies := df22Store(t, 2, 2<<20)
	s, e := OpenStore(local)
	mustOK(t, e)
	defer s.Close()
	srv, sign := newTestServerAndSignerFor(t, s)
	front := httptest.NewServer(srv)
	defer front.Close()
	var keys []string
	for k := range localBodies {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	defer ma3297On.Store(false)
	defer ma3297Watch.Store(nil)
	read := func(t *testing.T, origin *httptest.Server, sign testSigner, k string, body []byte, span bool) {
		// The signer is supplied by the production-compatible fixture below.
		req := mustSignedRequest(t, sign, "GET", origin.URL+"/b/"+k, nil)
		expect := http.StatusOK
		if span {
			req.Header.Set("Range", "bytes=13440-17535")
			body = body[13440:17536]
			expect = http.StatusPartialContent
		}
		r, e := origin.Client().Do(req)
		mustOK(t, e)
		defer r.Body.Close()
		got, e := io.ReadAll(r.Body)
		mustOK(t, e)
		if r.StatusCode != expect || !bytes.Equal(got, body) {
			t.Fatalf("signed range=%t status=%d bytes=%d", span, r.StatusCode, len(got))
		}
	}
	measure := func(mask, trial bool) int64 {
		ma3297On.Store(trial)
		ma3297Opens.Store(0)
		ma3297Watch.Store(&s.root)
		defer ma3297Watch.Store(nil)
		for i := range 8 {
			k := keys[i%len(keys)]
			read(t, front, sign, k, localBodies[k], i%2 != 0)
		}
		signed := ma3297Opens.Load()
		a, e := s.Verify(true)
		mustOK(t, e)
		if !a.OK() {
			t.Fatal(a.Issues)
		}
		n := ma3297Opens.Load()
		if !mask && n != 0 || mask && trial && (signed != 0 || n != 1) ||
			mask && !trial && (signed == 0 || n-signed != 2) {
			t.Fatal("unexpected signed/verify config-open count", mask, trial, signed, n-signed)
		}
		t.Logf("MA3297 exact local peer=%t trial=%t probe=%d signed_probe=%d verify_probe=%d signed=8", mask, trial, n, signed, n-signed)
		return n
	}
	if s.hasRemoteBodies() {
		t.Fatal("local fixture is not local")
	}
	measure(false, false)
	remote, body := df22Store(t, 2, 2<<20)
	r := newDF22Remote(t)
	mustOK(t, RemoteInit(remote, remoteConfig{Endpoint: r.url, Bucket: r.bucket, Prefix: "ma3297", Region: "us-east-1"}))
	q, e := OpenStore(remote)
	mustOK(t, e)
	defer q.Close()
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	rep, e := q.remoteOffload(opt)
	mustOK(t, e)
	if rep.Packs == 0 || !q.hasRemoteBodies() {
		t.Fatal("no actual offloaded peer", rep)
	}
	measure(true, false)
	measure(true, true)
	measure(true, false)
	qt, qs := newTestServerAndSignerFor(t, q)
	qf := httptest.NewServer(qt)
	defer qf.Close()
	key := keys[0]
	for _, trial := range []bool{false, true, false} {
		ma3297On.Store(trial)
		closeRemoteStore(remote)
		if _, ok := remoteStores.Load(remote); ok {
			t.Fatal("peer client not cold")
		}
		ma3297Opens.Store(0)
		ma3297Watch.Store(&q.root)
		read(t, qf, qs, key, body[key], true)
		read(t, qf, qs, key, body[key], false)
		n := ma3297Opens.Load()
		ma3297Watch.Store(nil)
		if n != 1 {
			t.Fatalf("cold peer initialized %d times", n)
		}
		st, e := remoteStoreFor(remote)
		mustOK(t, e)
		st.fills.settle()
		st.link.mu.Lock()
		st.link.rtt, st.link.bw = .25, 64<<20
		st.link.mu.Unlock()
		if got := ma3297Ahead(remote); got != 16<<20 {
			t.Fatal(fmt.Sprint("warm adaptive window ", got))
		}
		t.Logf("MA3297 exact peer trial=%t probe=%d signed=2 warm=%d", trial, n, ma3297Ahead(remote))
	}
}
