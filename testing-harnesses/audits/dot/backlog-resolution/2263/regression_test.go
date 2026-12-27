package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogNativeMirrorCheck2263(t *testing.T) {
	const bucket = "mirror2263"
	if d := os.Getenv("Z3_MIRROR_CHECK_2263"); d != "" {
		runChanges([]string{"mirror-check", "-dir", d, "-bucket", bucket})
		return
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket(bucket))
	cred := Credentials{AccessKeyID: "LOCAL2263", SecretAccessKey: "NativeMirrorCheck"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard}
	src, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	for i := 0; i < 100; i++ {
		at := i % 10 * 4096
		r, _, e := cfg.signAndDo(ctx, http.MethodPut, fmt.Sprintf("/%s/key-%03d", bucket, i), src[at:at+4096], nil)
		must(e)
		if r.StatusCode != 200 {
			t.Fatal("actual source put", r.StatusCode)
		}
	}
	d := t.TempDir()
	m := &changesMirror{dir: d, src: changesFrom(cfg), get: changesS3Get(cfg)}
	must(m.load(bucket, ""))
	must(m.run(ctx, 0, 0))
	original, e := os.ReadFile(m.statePath())
	must(e)
	check := &changesMirror{dir: d, readOnly: true}
	must(check.load(bucket, ""))
	// No endpoint or fetch callback is configured on this checker.
	good, e := check.check(ctx)
	must(e)
	if !good.Complete || good.Objects != 100 || good.Unique != 10 || good.Verified != 10 || good.Bytes != 40960 {
		t.Fatal("exact duplicate body accounting", good)
	}
	invoke := func(fail bool) {
		cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeMirrorCheck2263$")
		cmd.Env = append(os.Environ(), "Z3_MIRROR_CHECK_2263="+d)
		out, e := cmd.CombinedOutput()
		if fail != (e != nil) || !strings.Contains(string(out), "complete") {
			t.Fatal("actual CLI", e, string(out))
		}
	}
	invoke(false)
	p1 := filepath.Join(d, "blobs", check.st.Objects["key-000"].SHA256)
	p2 := filepath.Join(d, "blobs", check.st.Objects["key-001"].SHA256)
	a, e := os.ReadFile(p1)
	must(e)
	b, e := os.ReadFile(p2)
	must(e)
	must(os.WriteFile(p1, bytes.Repeat([]byte{7}, len(a)), 0600))
	must(os.Remove(p2))
	broken, e := check.check(ctx)
	must(e)
	if broken.Complete || broken.Verified != 8 || broken.Unique != 10 || len(broken.Problems) != 2 {
		t.Fatal("actual missing/damaged", broken)
	}
	invoke(true)
	must(os.WriteFile(p1, a, 0600))
	must(os.WriteFile(p2, b, 0600))
	good, e = check.check(ctx)
	must(e)
	if !good.Complete {
		t.Fatal("restored exact", good)
	}
	check.st.Pending = []string{"pending-object"}
	pending, e := check.check(ctx)
	must(e)
	if pending.Complete || pending.Pending != 1 {
		t.Fatal("pending treated complete", pending)
	}
	check.st.Pending = nil
	old := check.st.Objects["key-000"]
	bad := old
	bad.SHA256 = "not-a-digest"
	check.st.Objects["key-000"] = bad
	invalid, e := check.check(ctx)
	must(e)
	if invalid.Complete || len(invalid.Problems) != 1 {
		t.Fatal("invalid metadata", invalid)
	}
	check.st.Objects["key-000"] = old
	ctx2, cancel := context.WithCancel(ctx)
	cancel()
	if _, e = check.check(ctx2); e == nil {
		t.Fatal("cancellation")
	}
	after, e := os.ReadFile(m.statePath())
	must(e)
	if !bytes.Equal(original, after) {
		t.Fatal("read-only scrub mutated checkpoint")
	}
	absent := filepath.Join(t.TempDir(), "absent")
	missing := &changesMirror{dir: absent, readOnly: true}
	if e = missing.load(bucket, ""); e == nil {
		t.Fatal("nonexistent backup accepted")
	}
	if _, e = os.Stat(absent); !os.IsNotExist(e) {
		t.Fatal("read-only created backup")
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
	t.Log("actual signed mirror 100 objects / 10 unique exact bodies; offline read-only scrub verifies each once, CLI pass/fail, missing/damaged/pending/invalid controls, exact restored bodies")
}
