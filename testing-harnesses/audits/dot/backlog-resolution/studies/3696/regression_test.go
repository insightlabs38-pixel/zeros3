package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"
)

type shortXZ3597 struct{}

func (shortXZ3597) Write(p []byte) (int, error) { return len(p) / 2, nil }
func TestBacklogNativeCheckedXZStream3597(t *testing.T) {
	type row struct {
		Name, Path string
		Raw, Wire  int64
		RawSHA     string `json:"raw_sha"`
		Blocks     []struct{ Offset, Header, Coded int64 }
	}
	ctx := context.Background()
	var rows []row
	for _, p := range []string{"/tmp/zs-resume/studies/3559/out/result.json", "/tmp/zs-resume/studies/3576/out/producers.json"} {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		var q []row
		if e = json.Unmarshal(b, &q); e != nil {
			t.Fatal(e)
		}
		rows = append(rows, q...)
	}
	for _, x := range rows {
		f, e := os.Open(x.Path)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.New()
		q, e := DecodeXZSingleStream(ctx, f, x.Wire, x.Raw, 4<<20, patchMaxDict, x.RawSHA, h)
		if e != nil || q.Decoded != x.Raw || q.Blocks != int64(len(x.Blocks)) || fmt.Sprintf("%x", q.SHA256) != x.RawSHA || fmt.Sprintf("%x", h.Sum(nil)) != x.RawSHA || q.MaxWindow > patchMaxDict+3+(4<<20) {
			t.Fatal(x.Name, q, e)
		}
		f.Close()
		wire, e := os.ReadFile(x.Path)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = DecodeXZSingleStream(ctx, bytes.NewReader(wire), x.Wire, x.Raw, 4, patchMaxDict, x.RawSHA, io.Discard); e == nil {
			t.Fatal("index budget")
		}
		if _, e = DecodeXZSingleStream(ctx, bytes.NewReader(wire), x.Wire, x.Raw, 4<<20, 4096, x.RawSHA, io.Discard); e == nil {
			t.Fatal("dictionary budget")
		}
		for _, at := range []int64{0, 8, x.Wire - 12, x.Wire - 16} {
			z := bytes.Clone(wire)
			z[at] ^= 1
			if _, e = DecodeXZSingleStream(ctx, bytes.NewReader(z), x.Wire, x.Raw, 4<<20, patchMaxDict, x.RawSHA, io.Discard); e == nil {
				t.Fatal("changed stream metadata", x.Name, at)
			}
		}
		if _, e = DecodeXZSingleStream(ctx, bytes.NewReader(wire), x.Wire, x.Raw+1, 4<<20, patchMaxDict, x.RawSHA, io.Discard); e == nil {
			t.Fatal("decoded size")
		}
		if x.Name == "actual-none" {
			var z bytes.Buffer
			if _, e = DecodeXZSingleStream(ctx, bytes.NewReader(wire), x.Wire, x.Raw, 4<<20, patchMaxDict, "", &z); e == nil || z.Len() != 0 {
				t.Fatal("unchecked stream missing expected SHA")
			}
		}
		if x.Name == "nix-dependent" {
			if _, e = DecodeXZSingleStream(ctx, bytes.NewReader(wire), x.Wire, x.Raw, 4<<20, patchMaxDict, fmt.Sprintf("%064x", 0), io.Discard); e == nil {
				t.Fatal("wrong expanded SHA")
			}
			if _, e = DecodeXZSingleStream(ctx, bytes.NewReader(wire), x.Wire, x.Raw, 4<<20, patchMaxDict, x.RawSHA, shortXZ3597{}); !errors.Is(e, io.ErrShortWrite) {
				t.Fatal("short sink", e)
			}
			c, cancel := context.WithCancel(ctx)
			cancel()
			var b bytes.Buffer
			if _, e = DecodeXZSingleStream(c, bytes.NewReader(wire), x.Wire, x.Raw, 4<<20, patchMaxDict, x.RawSHA, &b); e != context.Canceled || b.Len() != 0 {
				t.Fatal("cancel", e)
			}
		}
		t.Logf("actual %s blocks=%d wire=%d expanded=%d retained=%d check=%d", x.Name, q.Blocks, x.Wire, x.Raw, q.MaxWindow, q.Check)
	}
}
