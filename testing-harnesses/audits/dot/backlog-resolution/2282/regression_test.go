package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBacklogNativeEmptyStateVerify2282(t *testing.T) {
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
	must(s.CreateBucket("state2282"))
	cred := Credentials{AccessKeyID: "LOCAL2282", SecretAccessKey: "NativeEmptyStateEquality"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	for _, kind := range []string{"latest", "window"} {
		t.Run(kind, func(t *testing.T) {
			c, e := newStreamClient(cfg, "s3://state2282/"+kind)
			must(e)
			_, e = c.append(ctx, bytes.NewReader(nil), StreamAppendConfig{Rule: streamRule{Time: "t", TimeFormat: "unix_ms"}, Segment: 64 << 10, Block: 8 << 10, At: -1})
			must(e)
			st, e := newStreamStateClient(c, "actual")
			must(e)
			sp := &StreamStateSpec{Kind: kind, Key: "key", ID: "id"}
			if kind == "window" {
				sp.Width = 1000
			}
			empty, e := st.build(ctx, StreamStateBuild{Spec: sp})
			must(e)
			if empty.End != 0 || empty.Source != fmt.Sprintf("%x", sha256.Sum256(nil)) {
				t.Fatal("empty source exact", empty)
			}
			v, e := st.verify(ctx, empty.Generation)
			must(e)
			if !v.Rebuilt || v.Entries != 0 || len(v.Problems) != 0 {
				t.Fatal("empty full verification", v)
			}
			skipped := []byte("{\"id\":\"none\",\"t\":1000,\"value\":2}\n")
			_, e = c.append(ctx, bytes.NewReader(skipped), StreamAppendConfig{At: -1})
			must(e)
			noRows, e := st.build(ctx, StreamStateBuild{})
			must(e)
			v, e = st.verify(ctx, noRows.Generation)
			must(e)
			if !v.Rebuilt || v.Entries != 0 || len(v.Problems) != 0 || noRows.Source != fmt.Sprintf("%x", sha256.Sum256(skipped)) {
				t.Fatal("nonempty source, zero entries", v, noRows)
			}
			data := []byte("{\"id\":\"valid\",\"key\":\"actual\",\"t\":2000,\"value\":3}\n")
			_, e = c.append(ctx, bytes.NewReader(data), StreamAppendConfig{At: -1})
			must(e)
			nonzero, e := st.build(ctx, StreamStateBuild{})
			must(e)
			v, e = st.verify(ctx, nonzero.Generation)
			must(e)
			if !v.Rebuilt || v.Entries != 1 || len(v.Problems) != 0 {
				t.Fatal("nonempty ordinary comparison", v)
			}
			// Exact negative source check for an actual empty generation stored in
			// a separate scratch state catalog, not any running source state.
			cat, e := st.catalog(ctx)
			must(e)
			bad, e := newStreamStateClient(c, "scratch")
			must(e)
			g := *cat.gen(empty.Generation)
			g.Source = fmt.Sprintf("%064x", 1)
			b := append(streamLine(cat.stateHeader), streamLine(stateRow{Gen: &g})...)
			resp, _, e := cfg.signAndDo(ctx, http.MethodPut, syncObjectPath(bad.s.cfg.Bucket, bad.prefix+"catalog"), b, nil)
			must(e)
			if resp.StatusCode != 200 {
				t.Fatal(resp.StatusCode)
			}
			v, e = bad.verify(ctx, g.Gen)
			must(e)
			if v.Rebuilt || len(v.Problems) == 0 {
				t.Fatal("bad source accepted", v)
			}
			t.Logf("actual %s empty/zero-entry/nonempty and source-digest refusal", kind)
		})
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
