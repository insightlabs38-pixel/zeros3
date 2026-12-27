package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogMirrorSourceIdentity2253(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	const bucket = "mirror2253"
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	second, e := OpenStore(t.TempDir())
	must(e)
	defer second.Close()
	must(s.CreateBucket(bucket))
	must(second.CreateBucket(bucket))
	cred := Credentials{AccessKeyID: "LOCAL2253", SecretAccessKey: "MirrorSourceBinding2253"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	srv2 := httptest.NewServer(NewServer(second, cred, "us-east-1"))
	defer srv2.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard}
	cfg2 := cfg
	cfg2.Endpoint = srv2.URL
	cfg2.HTTPClient = srv2.Client()
	put := func(c syncClientConfig, k string, b []byte) {
		r, _, e := c.signAndDo(ctx, http.MethodPut, "/"+bucket+"/"+k, b, nil)
		must(e)
		if r.StatusCode != 200 {
			t.Fatal("put", r.StatusCode)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	put(cfg, "engine-a", raw[14000:22000])
	put(cfg2, "engine-b", raw[28000:36000])
	d := t.TempDir()
	m := &changesMirror{src: changesFrom(cfg), get: changesS3Get(cfg), dir: d}
	must(m.load(bucket, ""))
	must(m.resync(ctx))
	if m.st.Store != s.formatSnapshot().StoreID || len(m.st.Objects) != 1 {
		t.Fatal("snapshot identity", m.st.Store)
	}
	old, e := os.ReadFile(m.statePath())
	must(e)
	m2 := &changesMirror{dir: d, src: changesFrom(cfg2), get: changesS3Get(cfg2)}
	must(m2.load(bucket, ""))
	if e := m2.run(ctx, 0, 1); e == nil {
		t.Fatal("wrong endpoint accepted")
	}
	after, e := os.ReadFile(m.statePath())
	must(e)
	if !bytes.Equal(old, after) || m2.report.Fetched != 0 {
		t.Fatal("original backup changed")
	}
	initial := m.st.Objects["engine-a"]
	if initial.SHA256 != fmt.Sprintf("%x", sha256.Sum256(raw[14000:22000])) {
		t.Fatal("body digest")
	}
	actual, e := os.ReadFile(filepath.Join(d, "blobs", initial.SHA256))
	must(e)
	if !bytes.Equal(actual, raw[14000:22000]) {
		t.Fatal("prior body")
	}
	put(cfg, "engine-a", raw[45000:56000])
	must(m.run(ctx, 0, 0))
	must(m.resync(ctx))
	if m.st.Store != s.formatSnapshot().StoreID || m.st.Objects["engine-a"].SHA256 != fmt.Sprintf("%x", sha256.Sum256(raw[45000:56000])) {
		t.Fatal("normal same source")
	}
	// A previously enabled empty bucket may be deleted and recreated ordinary.
	const life = "mirrorlife2253"
	must(s.CreateBucket(life))
	must(s.KeepVersions(life))
	lc := &changesMirror{src: changesFrom(cfg), get: changesS3Get(cfg), dir: t.TempDir()}
	must(lc.load(life, ""))
	must(lc.run(ctx, 0, 0))
	if !lc.st.Versioned {
		t.Fatal("initial enabled")
	}
	must(s.DeleteBucket(life))
	must(s.CreateBucket(life))
	r, _, e := cfg.signAndDo(ctx, http.MethodPut, "/"+life+"/new", raw[500:4096], nil)
	must(e)
	if r.StatusCode != 200 {
		t.Fatal("life put", r.StatusCode)
	}
	must(lc.run(ctx, 0, 0))
	if lc.st.Versioned || len(lc.st.Objects) != 1 || lc.st.Objects["new"].SHA256 != fmt.Sprintf("%x", sha256.Sum256(raw[500:4096])) {
		t.Fatal("recreated ordinary bucket", lc.st.Versioned, lc.st.Objects)
	}
	// Explicit resync independently recomputes the versioning mode from snapshot.
	lc.st.Versioned = true
	must(lc.resync(ctx))
	if lc.st.Versioned {
		t.Fatal("snapshot retained previous mode")
	}
	t.Log("actual signed snapshot binds source at first durable save; mistaken endpoint leaves exact checkpoint and body unchanged; same-store update/recovery and recreated ordinary bucket exact")
}
