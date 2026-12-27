package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"slices"
	"testing"
)

type prefixReceipt2245 struct {
	From, Base int64
	SHA        string
}

func streamPrefix2245(c *streamCatalog, from, base int64) (prefixReceipt2245, error) {
	p := prefixReceipt2245{From: from, Base: base}
	if from < c.start {
		return p, fmt.Errorf("prefix unavailable before retained start")
	}
	if from > base || base > c.end {
		return p, fmt.Errorf("prefix geometry")
	}
	h := sha256.New()
	header, e := json.Marshal(c.streamHeader)
	if e != nil {
		return p, e
	}
	fmt.Fprintf(h, "Z3_STREAM_CLOSED_PREFIX_V1\n%s\n%d\n", header, from)
	at := from
	for _, s := range c.segs {
		if s.Base < from {
			continue
		}
		if s.Base >= base {
			break
		}
		if s.Base != at || s.Size <= 0 || s.Size > base-at || len(s.Index) != 64 {
			return p, fmt.Errorf("prefix not contiguous")
		}
		fmt.Fprintf(h, "%d %d %s\n", s.Base, s.Size, s.Index)
		at += s.Size
	}
	if at != base {
		return p, fmt.Errorf("missing prefix rows")
	}
	fmt.Fprintf(h, "end %d\n", base)
	p.SHA = fmt.Sprintf("%x", h.Sum(nil))
	return p, nil
}
func verifyStreamPrefix2245(c *streamCatalog, p prefixReceipt2245) error {
	got, e := streamPrefix2245(c, p.From, p.Base)
	if e != nil {
		return e
	}
	if got != p {
		return fmt.Errorf("prefix differs")
	}
	return nil
}
func TestBacklogClosedStreamPrefix2245(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	lines := bytes.Split(src, []byte{10})
	var input bytes.Buffer
	for i := 0; i < 12000; i++ {
		b, e := json.Marshal(map[string]any{"t": i + 1000, "key": fmt.Sprintf("source-%d", i), "body": string(lines[i])})
		must(e)
		input.Write(b)
		input.WriteByte(10)
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("prefix2245"))
	cred := Credentials{AccessKeyID: "LOCAL2245", SecretAccessKey: "NativeStreamPrefix"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	c, e := newStreamClient(cfg, "s3://prefix2245/actual")
	must(e)
	_, e = c.append(ctx, bytes.NewReader(input.Bytes()), StreamAppendConfig{Rule: streamRule{Time: "t", TimeFormat: "unix_ms"}, Segment: 64 << 10, Block: 8 << 10, At: -1})
	must(e)
	cat, e := c.catalog(ctx)
	must(e)
	if len(cat.segs) < 4 {
		t.Fatal("actual closed history", len(cat.segs))
	}
	late := cat.segs[len(cat.segs)-2]
	pt, ok := cat.rowPoint(late.Base + late.Size)
	if !ok {
		t.Fatal("actual late point")
	}
	cur := &StreamCursor{Version: streamCursorVersion, Stream: cat.ID, StreamPoint: pt, Delivery: "at-least-once"}
	p, e := streamPrefix2245(cat, cat.start, pt.Proof.Base)
	must(e)
	must(verifyStreamPrefix2245(cat, p))
	_, e = c.prove(ctx, cat, cur, nil)
	must(e)
	// Pure in-memory semantic alternate: keep late containing segment identical
	// and change one earlier row. Current cursor's documented scope is later row.
	alt := *cat
	alt.segs = slices.Clone(cat.segs)
	alt.segs[0].Index = fmt.Sprintf("%x", sha256.Sum256([]byte("different earlier reference row")))
	if _, e = c.prove(ctx, &alt, cur, nil); e != nil {
		t.Fatal("documented segment-only baseline changed", e)
	}
	if verifyStreamPrefix2245(&alt, p) == nil {
		t.Fatal("earlier prefix difference not detected")
	}
	// Actual retention, no operator data (owned scratch stream). Keep at least
	// the receipt's containing segment and one later segment.
	keep := cat.end - late.Base
	ret, e := c.retain(ctx, nil, keep, false)
	must(e)
	after, e := c.catalog(ctx)
	must(e)
	if after.start <= p.From || after.start > pt.Offset {
		t.Fatal("retention window", ret, after.start)
	}
	if _, e = c.prove(ctx, after, cur, nil); e != nil {
		t.Fatal("legacy segment proof", e)
	}
	if verifyStreamPrefix2245(after, p) == nil {
		t.Fatal("unavailable old prefix accepted")
	}
	q, e := streamPrefix2245(after, after.start, pt.Proof.Base)
	must(e)
	must(verifyStreamPrefix2245(after, q))
	if q.From == p.From {
		t.Fatal("anchor not updated")
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
	t.Logf("actual source bytes=%d closed=%d receipt=%d prefix anchor=%d->%d native segment proof retained, earlier reference row difference detected, old missing prefix explicit", input.Len(), len(cat.segs), pt.Offset, p.From, q.From)
}
