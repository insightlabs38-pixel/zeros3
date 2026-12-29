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
	"strings"
	"testing"
)

type shortXZ3771 struct{}

func (shortXZ3771) Write(p []byte) (int, error) { return len(p) / 2, nil }
func TestBacklogNativeStreamingXZLeads3771(t *testing.T) {
	var rows []struct {
		Name, Path string
		Size       int64
		WireSHA    string `json:"wire_sha"`
		RawSHA     string `json:"raw_sha"`
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3771/out/producers.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			wire, e := os.ReadFile(r.Path)
			if e != nil {
				t.Fatal(e)
			}
			if fmt.Sprintf("%x", sha256.Sum256(wire)) != r.WireSHA {
				t.Fatal("producer hash")
			}
			ctx := context.Background()
			h := sha256.New()
			q, e := DecodeXZSingleStream(ctx, bytes.NewReader(wire), int64(len(wire)), r.Size, 4<<20, patchMaxDict, r.RawSHA, h)
			if r.Name == "x86" {
				if e == nil {
					t.Fatal("unsupported streaming x86")
				}
				return
			}
			if e != nil || q.Decoded != r.Size || fmt.Sprintf("%x", q.SHA256) != r.RawSHA || fmt.Sprintf("%x", h.Sum(nil)) != r.RawSHA {
				t.Fatal(q, e)
			}
			if strings.HasPrefix(r.Name, "multi-") && q.Blocks < 2 {
				t.Fatal("expected multiple blocks")
			}
			if strings.HasPrefix(r.Name, "multi-") {
				if _, e = DecodeXZSingleStream(ctx, bytes.NewReader(wire), int64(len(wire)), r.Size, 4<<20, patchMaxDict, r.RawSHA, shortXZ3771{}); !errors.Is(e, io.ErrShortWrite) {
					t.Fatal("short sink", e)
				}
				c, cancel := context.WithCancel(ctx)
				cancel()
				if _, e = DecodeXZSingleStream(c, bytes.NewReader(wire), int64(len(wire)), r.Size, 4<<20, patchMaxDict, r.RawSHA, io.Discard); !errors.Is(e, context.Canceled) {
					t.Fatal("cancel", e)
				}
				if _, e = DecodeXZSingleStream(ctx, bytes.NewReader(wire), int64(len(wire)), r.Size, 4<<20, patchMaxDict, fmt.Sprintf("%064x", 0), io.Discard); e == nil {
					t.Fatal("expected detached SHA mismatch")
				}
				if r.Name == "multi-none" {
					if _, e = DecodeXZSingleStream(ctx, bytes.NewReader(wire), int64(len(wire)), r.Size, 4<<20, patchMaxDict, "", io.Discard); e == nil {
						t.Fatal("unchecked stream without expected SHA")
					}
				}
			}
			t.Logf("real wire=%d expanded=%d blocks=%d window=%d check=%d", len(wire), q.Decoded, q.Blocks, q.MaxWindow, q.Check)
		})
	}
}
