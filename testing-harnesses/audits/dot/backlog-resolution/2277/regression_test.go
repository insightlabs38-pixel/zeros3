package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"testing"
)

func TestBacklogNativeStateReceiptGap2277(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	lines := bytes.Split(raw, []byte{10})
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("state2277"))
	cred := Credentials{AccessKeyID: "LOCAL2277", SecretAccessKey: "OwnedStateReceiptGap"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	c, e := newStreamClient(cfg, "s3://state2277/source")
	must(e)
	_, e = c.append(ctx, bytes.NewReader(nil), StreamAppendConfig{Rule: streamRule{Time: "t", TimeFormat: "unix_ms"}, Segment: 64 << 10, Block: 8 << 10, At: -1})
	must(e)
	st, e := newStreamStateClient(c, "latest")
	must(e)
	spec := &StreamStateSpec{Kind: "latest", Key: "key", ID: "id"}
	z, e := st.build(ctx, StreamStateBuild{Spec: spec})
	must(e)
	if z.SourceReceipt == nil || z.End != 0 || z.Source != fmt.Sprintf("%x", sha256.Sum256(nil)) {
		t.Fatal("empty exact", z)
	}
	v, e := st.verify(ctx, z.Generation)
	must(e)
	if !v.Rebuilt || len(v.Problems) > 0 || v.SourceReceipt != "start" {
		t.Fatal("empty verify", v)
	}
	makeRows := func(a, b int) []byte {
		var out bytes.Buffer
		for i := a; i < b; i++ {
			p, e := json.Marshal(map[string]any{"t": 100000 + i, "key": fmt.Sprintf("key-%d", i), "id": fmt.Sprintf("id-%d", i), "value": string(lines[i%len(lines)])})
			must(e)
			out.Write(p)
			out.WriteByte(10)
		}
		return out.Bytes()
	}
	first := makeRows(0, 1000)
	rest := makeRows(1000, 22000)
	_, e = c.append(ctx, bytes.NewReader(first), StreamAppendConfig{At: -1})
	must(e)
	before, e := st.build(ctx, StreamStateBuild{})
	must(e)
	if before.End != int64(len(first)) || before.SourceReceipt == nil {
		t.Fatal("initial")
	}
	_, e = c.append(ctx, bytes.NewReader(rest), StreamAppendConfig{At: -1})
	must(e)
	_, e = c.retain(ctx, nil, 128<<10, false)
	must(e)
	retained, e := c.catalog(ctx)
	must(e)
	if retained.start <= before.End {
		t.Fatal("expected true gap", retained.start, before.End)
	}
	v, e = st.verify(ctx, before.Generation)
	must(e)
	if v.SourceReceipt != "expired" || v.Rebuilt {
		t.Fatal("expired historical receipt", v)
	}
	if _, e = st.build(ctx, StreamStateBuild{}); !errors.Is(e, errStateGap) {
		t.Fatal("default gap refusal", e)
	}
	after, e := st.build(ctx, StreamStateBuild{SkipGap: true})
	must(e)
	full := append(bytes.Clone(first), rest...)
	observed := append(bytes.Clone(first), full[retained.start:]...)
	if after.Gap != retained.start-before.End || after.End != int64(len(full)) || after.Source != fmt.Sprintf("%x", sha256.Sum256(observed)) || after.SourceReceipt == nil {
		t.Fatal("exact gap and observed-only hash", after)
	}
	v, e = st.verify(ctx, after.Generation)
	must(e)
	if v.Rebuilt || v.SourceReceipt == "" || v.SourceReceipt == "expired" || len(v.Problems) == 0 {
		t.Fatal("gap is not full history", v)
	}
	final := makeRows(22000, 23000)
	_, e = c.append(ctx, bytes.NewReader(final), StreamAppendConfig{At: -1})
	must(e)
	next, e := st.build(ctx, StreamStateBuild{})
	must(e)
	observed = append(observed, final...)
	if next.Gap != after.Gap || next.Source != fmt.Sprintf("%x", sha256.Sum256(observed)) || next.End != after.End+int64(len(final)) {
		t.Fatal("exact next continuation", next)
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
	t.Logf("actual empty, lag %d, retention %d, skipped %d; observed SHA exact through %d, history remains explicitly incomplete", before.End, retained.start, next.Gap, next.End)
}
