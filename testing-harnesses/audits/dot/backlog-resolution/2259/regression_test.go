package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"
)

func TestBacklogNativeStateReceipt2259(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	lines := bytes.Split(raw, []byte{10})
	mk := func(a, b int) []byte {
		var out bytes.Buffer
		for i := a; i < b; i++ {
			v, e := json.Marshal(map[string]any{"t": i + 1000, "key": fmt.Sprintf("source-%d", i%5000), "id": fmt.Sprintf("id-%d", i), "value": string(lines[i%len(lines)])})
			must(e)
			out.Write(v)
			out.WriteByte(10)
		}
		return out.Bytes()
	}
	first, suffix, third := mk(0, 16000), mk(16000, 18000), mk(18000, 20000)
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("state2259"))
	cred := Credentials{AccessKeyID: "LOCAL2259", SecretAccessKey: "StateReceiptV2Native"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	c, e := newStreamClient(cfg, "s3://state2259/actual")
	must(e)
	_, e = c.append(ctx, bytes.NewReader(first), StreamAppendConfig{Rule: streamRule{Time: "t", TimeFormat: "unix_ms"}, Segment: 64 << 10, Block: 8 << 10, At: -1})
	must(e)
	scat, e := c.catalog(ctx)
	must(e)
	st, e := newStreamStateClient(c, "receipt")
	must(e)
	spec := &StreamStateSpec{Kind: "latest", Key: "key", ID: "id"}
	old, e := st.build(ctx, StreamStateBuild{Spec: spec})
	must(e)
	cat, e := st.catalog(ctx)
	must(e)
	if cat.Version != 2 || old.SourceReceipt == nil || cat.newest().Receipt == nil || old.End != int64(len(first)) || old.Source != fmt.Sprintf("%x", sha256.Sum256(first)) {
		t.Fatal("new v2 exact initial", old, cat.Version)
	}
	// An exact v1 header is initialized through the native conditional catalog API.
	legacy, e := newStreamStateClient(c, "legacy")
	must(e)
	_, e = c.extend(ctx, legacy.prefix+"catalog", 0, "", streamLine(stateHeader{Version: 1, Stream: scat.ID, Spec: *spec}))
	must(e)
	l1, e := legacy.build(ctx, StreamStateBuild{})
	must(e)
	lc, e := legacy.catalog(ctx)
	must(e)
	if lc.Version != 1 || l1.SourceReceipt != nil || l1.Source != old.Source || l1.End != old.End {
		t.Fatal("legacy first", l1, lc.Version)
	}
	no, e := st.build(ctx, StreamStateBuild{})
	must(e)
	if no.Generation != old.Generation || !reflect.DeepEqual(no.SourceReceipt, old.SourceReceipt) {
		t.Fatal("idle v2 changed", no)
	}
	_, e = c.append(ctx, bytes.NewReader(suffix), StreamAppendConfig{At: -1})
	must(e)
	newer, e := st.build(ctx, StreamStateBuild{})
	must(e)
	l2, e := legacy.build(ctx, StreamStateBuild{})
	must(e)
	whole := append(append([]byte(nil), first...), suffix...)
	if newer.SourceReceipt == nil || newer.End != int64(len(whole)) || newer.Source != fmt.Sprintf("%x", sha256.Sum256(whole)) || newer.Source != l2.Source || l2.SourceReceipt != nil {
		t.Fatal("new and legacy continuation", newer, l2)
	}
	a, _, _, e := st.query(ctx, StateQuery{Generation: newer.Generation, Deleted: true})
	must(e)
	b, _, _, e := legacy.query(ctx, StateQuery{Generation: l2.Generation, Deleted: true})
	must(e)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("old and new row meanings changed")
	}
	v, e := st.verify(ctx, newer.Generation)
	must(e)
	if !v.Rebuilt || len(v.Problems) > 0 || v.SourceReceipt == "" {
		t.Fatal("native full rebuild", v)
	}
	scat, e = c.catalog(ctx)
	must(e)
	keep := max(int64(0), scat.end-newer.SourceReceipt.Base)
	_, e = c.retain(ctx, nil, keep, false)
	must(e)
	retained, e := c.catalog(ctx)
	must(e)
	if retained.start <= old.Start || retained.start > newer.End {
		t.Fatal("retention")
	}
	v, e = st.verify(ctx, newer.Generation)
	must(e)
	if v.Rebuilt || len(v.Problems) == 0 || v.SourceReceipt == "" || v.SourceReceipt == "expired" {
		t.Fatal("receipt versus full history", v)
	}
	_, e = c.append(ctx, bytes.NewReader(third), StreamAppendConfig{At: -1})
	must(e)
	last, e := st.build(ctx, StreamStateBuild{})
	must(e)
	whole = append(whole, third...)
	if last.SourceReceipt == nil || last.End != int64(len(whole)) || last.Source != fmt.Sprintf("%x", sha256.Sum256(whole)) {
		t.Fatal("resumed after retention", last)
	}
	cat, e = st.catalog(ctx)
	must(e)
	g := *cat.newest()
	// Explicit version and receipt grammar. Test in private serialized copies only.
	missing := g
	missing.Receipt = nil
	if _, e = parseStateCatalog(append(streamLine(cat.stateHeader), streamLine(stateRow{Gen: &missing})...)); e == nil {
		t.Fatal("missing v2 receipt")
	}
	bad := g
	proof := *bad.Receipt
	proof.Base = bad.End + 1
	bad.Receipt = &proof
	if _, e = parseStateCatalog(append(streamLine(cat.stateHeader), streamLine(stateRow{Gen: &bad})...)); e == nil {
		t.Fatal("invalid boundary")
	}
	h := cat.stateHeader
	h.Version = 1
	if _, e = parseStateCatalog(append(streamLine(h), streamLine(stateRow{Gen: &g})...)); e == nil {
		t.Fatal("v1 unexpected receipt")
	}
	// Stored source/hash-state consistency is a separate exact continuation invariant, including old v1.
	lc, e = legacy.catalog(ctx)
	must(e)
	badLegacy := *lc.newest()
	badLegacy.Source = fmt.Sprintf("%064x", 1)
	badBytes := append(streamLine(lc.stateHeader), streamLine(stateRow{Gen: &badLegacy})...)
	resp, _, e := cfg.signAndDo(ctx, http.MethodPut, syncObjectPath(cfg.Bucket, legacy.prefix+"catalog"), badBytes, nil)
	must(e)
	if resp.StatusCode != 200 {
		t.Fatal("scratch control", resp.StatusCode)
	}
	if _, e = legacy.build(ctx, StreamStateBuild{SkipGap: true}); e == nil {
		t.Fatal("inconsistent saved source accepted")
	}
	original, e := legacy.catalog(ctx)
	must(e)
	if original.newest().Gen != badLegacy.Gen {
		t.Fatal("bad input advanced state")
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
	t.Logf("actual native v2 %d->%d->%d, v1 compatible rows, retained boundary %d, receipt=%s independently verified, exact source and old-format negative controls", old.End, newer.End, last.End, retained.start, v.SourceReceipt)
}
