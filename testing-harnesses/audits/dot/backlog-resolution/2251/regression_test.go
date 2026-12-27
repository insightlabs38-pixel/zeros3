package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"testing"
)

func TestBacklogStateGenerationReceipt2251(t *testing.T) {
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
	first := mk(0, 16000)
	suffix := mk(16000, 18000)
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("state2251"))
	cred := Credentials{AccessKeyID: "LOCAL2251", SecretAccessKey: "StateReceiptNative"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	c, e := newStreamClient(cfg, "s3://state2251/actual")
	must(e)
	_, e = c.append(ctx, bytes.NewReader(first), StreamAppendConfig{Rule: streamRule{Time: "t", TimeFormat: "unix_ms"}, Segment: 64 << 10, Block: 8 << 10, At: -1})
	must(e)
	st, e := newStreamStateClient(c, "receipt")
	must(e)
	state, e := st.build(ctx, StreamStateBuild{Spec: &StreamStateSpec{Kind: "latest", Key: "key", ID: "id"}})
	must(e)
	cat, e := st.catalog(ctx)
	must(e)
	old := cat.newest()
	if old == nil || old.End != int64(len(first)) || old.Source != fmt.Sprintf("%x", sha256.Sum256(first)) {
		t.Fatal("actual state prefix", state)
	}
	scat, e := c.catalog(ctx)
	must(e)
	if len(scat.segs) < 3 {
		t.Fatal("closed actual stream")
	}
	var out bytes.Buffer
	after := old.Start
	q := StreamQuery{After: &after, Every: 1, Progress: func(pt StreamPoint) error { return nil }}
	must(c.readFrom(ctx, &out, &q, scat))
	if q.reach.Offset != old.End || !bytes.Equal(out.Bytes(), first) {
		t.Fatal("native receipt boundary", q.reach, old.End, len(out.Bytes()))
	}
	cur := &StreamCursor{Version: streamCursorVersion, Stream: scat.ID, StreamPoint: q.reach, Delivery: "at-least-once"}
	_, e = c.prove(ctx, scat, cur, nil)
	must(e)
	_, e = c.append(ctx, bytes.NewReader(suffix), StreamAppendConfig{At: -1})
	must(e)
	scat, e = c.catalog(ctx)
	must(e)
	var check *streamCheck
	_, e = c.prove(ctx, scat, cur, &check)
	must(e)
	var next bytes.Buffer
	after = old.End
	q = StreamQuery{After: &after, Every: 1, check: check, Progress: func(pt StreamPoint) error { return nil }}
	must(c.readFrom(ctx, &next, &q, scat))
	if !bytes.Equal(next.Bytes(), suffix) || q.reach.Offset != int64(len(first)+len(suffix)) {
		t.Fatal("proven suffix")
	}
	hash := sha256.New()
	saved, e := base64.StdEncoding.DecodeString(old.HashState)
	must(e)
	must(hash.(encoding.BinaryUnmarshaler).UnmarshalBinary(saved))
	hash.Write(next.Bytes())
	newState, e := st.build(ctx, StreamStateBuild{})
	must(e)
	cat, e = st.catalog(ctx)
	must(e)
	newer := cat.newest()
	if newer == nil || newer.Source != hex.EncodeToString(hash.Sum(nil)) || newer.End != q.reach.Offset {
		t.Fatal("exact new state receipt", newState)
	}
	verified, e := st.verify(ctx, newer.Gen)
	must(e)
	if !verified.Rebuilt || len(verified.Problems) != 0 {
		t.Fatal("native state rebuild", verified)
	}
	newCur := &StreamCursor{Version: streamCursorVersion, Stream: scat.ID, StreamPoint: q.reach, Delivery: "at-least-once"}
	keep := scat.end - newCur.Proof.Base
	if keep < 0 {
		keep = 0
	}
	ret, e := c.retain(ctx, nil, keep, false)
	must(e)
	afterCat, e := c.catalog(ctx)
	must(e)
	if afterCat.start <= old.Start || afterCat.start > newCur.Offset {
		t.Fatal("retained source geometry", ret)
	}
	if _, e = c.prove(ctx, afterCat, newCur, nil); e != nil {
		t.Fatal("current receipt after prior retention", e)
	}
	v, e := st.verify(ctx, newer.Gen)
	must(e)
	if v.Rebuilt || len(v.Problems) == 0 {
		t.Fatal("no false full historical rebuild", v)
	}
	t.Logf("actual native first=%d suffix=%d receipt old=%d new=%d retained start=%d exact state Source continuation; full rebuild refused after retention", len(first), len(suffix), old.End, newer.End, afterCat.start)
}
