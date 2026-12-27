package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"testing"
)

type chainAnchor2255 struct {
	From, Through int64
	SHA           [32]byte
}

func startChain2255(c *streamCatalog) chainAnchor2255 {
	h, e := json.Marshal(c.streamHeader)
	if e != nil {
		panic(e)
	}
	buf := append([]byte("Z3_STREAM_PREFIX_CHAIN_V1\x00"), h...)
	var n [8]byte
	binary.BigEndian.PutUint64(n[:], uint64(c.start))
	buf = append(buf, n[:]...)
	return chainAnchor2255{c.start, c.start, sha256.Sum256(buf)}
}
func extendChain2255(c *streamCatalog, a chainAnchor2255, through int64) (chainAnchor2255, error) {
	if a.Through < c.start || a.Through > through || through > c.end || a.From > a.Through {
		return a, fmt.Errorf("anchor not covered")
	}
	for _, s := range c.segs {
		if s.Base < a.Through {
			continue
		}
		if s.Base >= through {
			break
		}
		if s.Base != a.Through || s.Size <= 0 || s.Size > through-a.Through {
			return a, fmt.Errorf("noncontiguous scope")
		}
		sum, e := hex.DecodeString(s.Index)
		if e != nil || len(sum) != 32 {
			return a, fmt.Errorf("index identity")
		}
		var payload [80]byte
		copy(payload[:32], a.SHA[:])
		binary.BigEndian.PutUint64(payload[32:40], uint64(s.Base))
		binary.BigEndian.PutUint64(payload[40:48], uint64(s.Size))
		copy(payload[48:], sum)
		a.SHA = sha256.Sum256(payload[:])
		a.Through += s.Size
	}
	if a.Through != through {
		return a, fmt.Errorf("missing segment")
	}
	return a, nil
}
func TestBacklogRetainedStreamAnchor2255(t *testing.T) {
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
	for i := 0; i < 24000; i++ {
		b, e := json.Marshal(map[string]any{"t": i + 1000, "key": fmt.Sprintf("source-%d", i), "body": string(lines[i])})
		must(e)
		input.Write(b)
		input.WriteByte(10)
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("anchor2255"))
	cred := Credentials{AccessKeyID: "LOCAL2255", SecretAccessKey: "NativeStreamAnchor"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	c, e := newStreamClient(cfg, "s3://anchor2255/source")
	must(e)
	_, e = c.append(ctx, bytes.NewReader(input.Bytes()), StreamAppendConfig{Rule: streamRule{Time: "t", TimeFormat: "unix_ms"}, Segment: 64 << 10, Block: 8 << 10, At: -1})
	must(e)
	cat, e := c.catalog(ctx)
	must(e)
	if len(cat.segs) < 10 {
		t.Fatal("insufficient closed segments")
	}
	origin := startChain2255(cat)
	older := origin
	target := cat.segs[len(cat.segs)-2].Base
	want, e := extendChain2255(cat, origin, target)
	must(e)
	cut1 := cat.segs[3].Base
	cut2 := cat.segs[7].Base
	for _, cut := range []int64{cut1, cut2} {
		a, e := extendChain2255(cat, older, cut)
		must(e)
		ret, e := c.retain(ctx, nil, cat.end-cut, false)
		must(e)
		cat, e = c.catalog(ctx)
		must(e)
		if cat.start != cut {
			t.Fatal("retention start", ret, cat.start, cut)
		}
		got, e := extendChain2255(cat, a, target)
		must(e)
		if got != want {
			t.Fatal("chain changed across retained boundary")
		}
		if _, e = extendChain2255(cat, origin, target); e == nil {
			t.Fatal("unavailable earlier bytes accepted")
		}
		distinct, e := extendChain2255(cat, startChain2255(cat), target)
		must(e)
		if distinct == want || distinct.From != cut {
			t.Fatal("new scope misreported")
		}
		older = a
	}
	deep, e := s.Verify(true)
	must(e)
	t.Logf("actual signed %d source bytes, retained start %d->%d, exact closed prefix %d/%x survives two actual rotations with separately held prior anchors; new partial scope differs; native deep verification=%+v", input.Len(), cut1, cut2, target, want.SHA, deep)
}
