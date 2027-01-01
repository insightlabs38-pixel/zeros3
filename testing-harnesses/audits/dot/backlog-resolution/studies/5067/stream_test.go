package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestGenuine(t *testing.T) {
	for _, d := range []struct {
		p    string
		k    []string
		want string
		rows int64
	}{
		{"fixtures/pypi4979/events.jsonl.gz", []string{"project", "t", "v", "not-present"}, "2c6fc6e64b343ae7a169cb163ae128e93798ab0245fd0aae651183f60b8763c2", 21559},
		{"fixtures/sqlite5003/base.jsonl.gz", []string{"key", "missing"}, "9dfc6822c0c3b68b858ea5a3c2834bafc62565af63161f27d8f3c290f467aa95", 16000},
		{"fixtures/sidecar5015/base.jsonl.gz", []string{"key", "value"}, "7498fd85b14e0c70a925f3105f34b7748ff57210d2636c7bc8c7345d878b8818", 8000},
	} {
		f, e := os.Open(os.Getenv("ZS_ROOT") + "/" + d.p)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.New()
		got, e := projectJSONL(context.Background(), f, h, "gzip", d.k, projectionLimits{RecordBytes: 4 << 20})
		f.Close()
		if e != nil || got.Rows != d.rows || hex.EncodeToString(h.Sum(nil)) != d.want {
			t.Fatal(d.p, got, e)
		}
		t.Logf("actual %s rows=%d decoded=%d output=%d sha=%x", d.p, got.Rows, got.Decoded, got.Output, h.Sum(nil))
	}
}
func gzipBytes(s string) []byte {
	var b bytes.Buffer
	g := gzip.NewWriter(&b)
	g.Write([]byte(s))
	g.Close()
	return b.Bytes()
}

type shortWriter struct{}

func (shortWriter) Write(b []byte) (int, error) { return len(b) - 1, nil }

type cancelWriter struct {
	cancel context.CancelFunc
	w      io.Writer
}

func (c cancelWriter) Write(b []byte) (int, error) { n, e := c.w.Write(b); c.cancel(); return n, e }
func TestBoundaries(t *testing.T) {
	line := "{\"a\":\"" + strings.Repeat("x", 131072) + "\"}"
	for _, d := range []struct {
		name, content string
		limit         projectionLimits
		wantErr       bool
		rows          int64
	}{
		{"empty", "", projectionLimits{RecordBytes: 1}, false, 0},
		{"exact", line, projectionLimits{RecordBytes: len(line), DecodedBytes: int64(len(line)), OutputBytes: int64(len(line) + 1)}, false, 1},
		{"exactLF", line + "\n", projectionLimits{RecordBytes: len(line), DecodedBytes: int64(len(line) + 1)}, false, 1},
		{"oneLess", line + "\n", projectionLimits{RecordBytes: len(line) - 1}, true, 0},
		{"decodedOneLess", line + "\n", projectionLimits{RecordBytes: len(line), DecodedBytes: int64(len(line))}, true, 0},
		{"outputOneLess", line, projectionLimits{RecordBytes: len(line), OutputBytes: int64(len(line))}, true, 0},
		{"crlf", "{\"a\":1}\r\n{\"a\":null}", projectionLimits{RecordBytes: 16}, false, 2},
		{"blank", "{\"a\":1}\n\n", projectionLimits{RecordBytes: 16}, true, 1},
		{"badLate", "{\"a\":1}\n{\"a\":", projectionLimits{RecordBytes: 16}, true, 1},
	} {
		var out bytes.Buffer
		c, e := projectJSONL(context.Background(), strings.NewReader(d.content), &out, "none", []string{"a"}, d.limit)
		if (e != nil) != d.wantErr || c.Rows != d.rows {
			t.Fatal(d.name, c, e)
		}
		t.Log(d.name, c, e)
	}
	g := gzipBytes("{\"a\":1}\n")
	conc := append(bytes.Clone(g), gzipBytes("{\"a\":2}\n")...)
	var out bytes.Buffer
	c, e := projectJSONL(context.Background(), bytes.NewReader(conc), &out, "gzip", []string{"a"}, projectionLimits{RecordBytes: 16})
	if e != nil || c.Rows != 2 || out.String() != "{\"a\":1}\n{\"a\":2}\n" {
		t.Fatal(c, e, out.String())
	}
	bad := bytes.Clone(conc)
	bad[len(bad)-7] ^= 1
	for i, b := range [][]byte{bad, conc[:len(conc)-3], append(bytes.Clone(g), []byte("junk")...)} {
		c, e := projectJSONL(context.Background(), bytes.NewReader(b), io.Discard, "gzip", []string{"a"}, projectionLimits{RecordBytes: 16})
		if e == nil {
			t.Fatal("bad gzip accepted", i, c)
		}
		t.Log("bad gzip", i, c, e)
	}
	c, e = projectJSONL(context.Background(), strings.NewReader("{\"a\":1}\n"), shortWriter{}, "none", []string{"a"}, projectionLimits{RecordBytes: 16})
	if !errors.Is(e, io.ErrShortWrite) || c.Rows != 0 {
		t.Fatal(c, e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	c, e = projectJSONL(ctx, strings.NewReader("{\"a\":1}\n{\"a\":2}\n"), cancelWriter{cancel, io.Discard}, "none", []string{"a"}, projectionLimits{RecordBytes: 16})
	if !errors.Is(e, context.Canceled) || c.Rows != 1 {
		t.Fatal(c, e)
	}
	for _, keys := range [][]string{{"a", "a"}, {string([]byte{0xff})}} {
		if _, e := projectJSONL(context.Background(), strings.NewReader("{\"a\":1}"), io.Discard, "none", keys, projectionLimits{RecordBytes: 16}); e == nil {
			t.Fatal("invalid selector accepted")
		}
	}
	fmt.Println("exact concatenated gzip and corrupted/truncated/trailing refusal, writer and cancellation controls")
}
