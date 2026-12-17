package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMA4728SignedScratchFromRemote(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df22Store(t, 12, 1200000)
	df22Init(t, dir, r, "ma4728/signed-fork")
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(dir)
	must(e)
	defer func() {
		if s != nil {
			s.Close()
		}
		closeRemoteStore(dir)
	}()
	o := DefaultRemoteOffloadOptions()
	o.Apply, o.BundleBelow, o.BundleTarget = true, 2<<20, 5<<20
	moved, e := s.remoteOffload(o)
	must(e)
	if moved.Packs < 4 || moved.VerifyBytes == 0 || moved.VerifyBytes != moved.ObjectBytes {
		t.Fatalf("remote offload not proven: %+v", moved)
	}
	s.Close()
	s = nil
	closeRemoteStore(dir)
	s, e = OpenStore(dir)
	must(e)
	must(s.CreateBucket("copy"))
	srv, signer := newTestServerAndSignerFor(t, s)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	transport := &df100CountRT{base: ts.Client().Transport, paths: map[string]int{}}
	get := func(bucket string) syncClientConfig {
		return syncClientConfig{Endpoint: ts.URL, Bucket: bucket, Region: signer.region, Creds: Credentials{AccessKeyID: signer.accessKey, SecretAccessKey: signer.secretKey}, HTTPClient: &http.Client{Transport: transport}}
	}
	rs, e := remoteStoreFor(dir)
	must(e)
	before := rs.snapshot()
	result, e := replicateNamespace(namespaceReplicateConfig{Source: get("b"), Dest: get("copy"), DestMustBeAbsent: true})
	must(e)
	during := remoteStatsDelta(rs.snapshot(), before)
	transport.mu.Lock()
	calls, plain := transport.paths[nativeBatchNamespace], transport.paths[zeros3SyncCommitPath]
	transport.mu.Unlock()
	if result.Replicated != len(bodies) || result.Failed != 0 || calls == 0 || plain != 0 || during.Gets == 0 || during.GetBytes == 0 {
		t.Fatalf("bad remote fork proof: %+v, stats %+v, batch %d plain %d", result, during, calls, plain)
	}
	for k, data := range bodies {
		status, got := doSyncRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/copy/"+k, nil)
		if status != 200 || !bytes.Equal(got, data) {
			t.Fatalf("unaligned signed readback %q %d/%d bytes: %d", k, len(data), len(got), status)
		}
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatalf("verify found damage: %+v %v", v, e)
	}
	t.Logf("MA4728 source verified signed batch=%d objects=%d during_remote_gets=%d during_remote_bytes=%d", calls, result.Replicated, during.Gets, during.GetBytes)
}
