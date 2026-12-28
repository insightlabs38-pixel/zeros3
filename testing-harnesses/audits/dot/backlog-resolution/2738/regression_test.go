package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
)

type countedBody2738 struct {
	io.ReadCloser
	n *atomic.Int64
}

func (b countedBody2738) Read(p []byte) (int, error) {
	n, e := b.ReadCloser.Read(p)
	b.n.Add(int64(n))
	return n, e
}

type transport2738 struct {
	next http.RoundTripper
	n    *atomic.Int64
}

func (t transport2738) RoundTrip(r *http.Request) (*http.Response, error) {
	v, e := t.next.RoundTrip(r)
	if e == nil {
		v.Body = countedBody2738{v.Body, t.n}
	}
	return v, e
}

type testResponse2738 struct {
	n    *atomic.Int64
	body []byte
	size int64
}

func (t testResponse2738) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, ContentLength: t.size, Header: make(http.Header), Body: countedBody2738{io.NopCloser(bytes.NewReader(t.body)), t.n}}, nil
}
func TestBacklogManifestDiagnostic2738(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("fixture"))
	src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	_, e = s.PutObject("fixture", "original", src[:64<<10], "", nil)
	must(e)
	ent, e := s.lookupObject("fixture", "original")
	must(e)
	raw, e := s.loadManifestBytes(ent.manifestUUID, ent.manifestSHA256)
	must(e)
	cred := Credentials{AccessKeyID: "LOCAL2738", SecretAccessKey: "OwnedManifestFixture"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard}
	a, e := fetchRepairManifestStock2738(t.Context(), cfg, ent.manifestUUID, ent.manifestSHA256)
	must(e)
	b, e := fetchRepairManifest(t.Context(), cfg, ent.manifestUUID, ent.manifestSHA256)
	must(e)
	if !bytes.Equal(a, raw) || !bytes.Equal(b, raw) {
		t.Fatal("exact native manifest")
	}
	errorSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write(src)
	}))
	defer errorSrv.Close()
	var stock, alt atomic.Int64
	cfg.Endpoint = errorSrv.URL
	cfg.HTTPClient = &http.Client{Transport: transport2738{http.DefaultTransport, &stock}}
	_, e1 := fetchRepairManifestStock2738(t.Context(), cfg, ent.manifestUUID, ent.manifestSHA256)
	cfg.HTTPClient = &http.Client{Transport: transport2738{http.DefaultTransport, &alt}}
	_, e2 := fetchRepairManifest(t.Context(), cfg, ent.manifestUUID, ent.manifestSHA256)
	if e1 == nil || e2 == nil || e1.Error() != e2.Error() {
		t.Fatal("exact same diagnostic", e1, e2)
	}
	if stock.Load() != int64(len(src)) || alt.Load() != 512 {
		t.Fatal("exact diagnostic read ceiling", stock.Load(), alt.Load())
	}
	t.Logf("actual signed local non-200 source bytes read stock=%d candidate=%d exact diagnostic", stock.Load(), alt.Load())
	var oversized atomic.Int64
	cfg.HTTPClient = &http.Client{Transport: testResponse2738{&oversized, raw, maxManifestBin + 1}}
	if _, e = fetchRepairManifest(t.Context(), cfg, ent.manifestUUID, ent.manifestSHA256); e == nil || oversized.Load() != 0 {
		t.Fatal("explicit oversized length should refuse without read", e, oversized.Load())
	}
	cfg.HTTPClient = &http.Client{Transport: testResponse2738{&oversized, raw, -1}}
	got, e := fetchRepairManifest(t.Context(), cfg, ent.manifestUUID, ent.manifestSHA256)
	must(e)
	if !bytes.Equal(got, raw) {
		t.Fatal("exact unknown length response")
	}
	if _, e = fetchRepairManifest(t.Context(), cfg, ent.manifestUUID, sha256.Sum256([]byte("other"))); e == nil {
		t.Fatal("fresh digest still required")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
