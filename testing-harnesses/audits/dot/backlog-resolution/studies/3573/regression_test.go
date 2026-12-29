package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

type shortZstd3552 struct{}

func (shortZstd3552) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	return len(p) - 1, nil
}
func TestBacklogNativeZstdDecoder3573(t *testing.T) {
	type row struct {
		Name, Path    string
		Wire, Logical int64
		WireSHA       string `json:"wire_sha"`
		PlainSHA      string `json:"plain_sha"`
	}
	var panel struct{ Rows []row }
	b, e := os.ReadFile("/tmp/zs-resume/studies/3551/out/result.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &panel); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := decodeZstdStream(ctx, bytes.NewReader(nil), io.Discard, 0, repZSDefaultLimits()); e != context.Canceled {
		t.Fatal("cancelled decode", e)
	}
	for _, x := range panel.Rows {
		c, e := os.ReadFile(x.Path)
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(c)) != x.WireSHA || int64(len(c)) != x.Wire {
			t.Fatal("actual compressed input")
		}
		type receipt struct {
			Wall           time.Duration
			Alloc          uint64
			History        int
			Frames, Blocks int
		}
		var stream, whole []receipt
		run := func(direct bool) receipt {
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			h := sha256.New()
			start := time.Now()
			r := receipt{}
			if direct {
				v, e := decodeZstdStream(context.Background(), bytes.NewReader(c), h, x.Logical, repZSDefaultLimits())
				if e != nil || v.Decoded != x.Logical || v.Consumed != x.Wire {
					t.Fatal(x.Name, v, e)
				}
				r.History, r.Frames, r.Blocks = v.HistoryCap, v.Frames, v.Blocks
			} else {
				v, e := pqUnzstdCheck(c, int(x.Logical), nil, true)
				if e != nil || int64(len(v)) != x.Logical {
					t.Fatal(x.Name, e)
				}
				h.Write(v)
				r.History = cap(v)
			}
			r.Wall = time.Since(start)
			runtime.ReadMemStats(&b)
			r.Alloc = b.TotalAlloc - a.TotalAlloc
			if fmt.Sprintf("%x", h.Sum(nil)) != x.PlainSHA {
				t.Fatal("external SHA", x.Name)
			}
			return r
		}
		for i := 0; i < 3; i++ {
			if i%2 == 0 {
				whole = append(whole, run(false))
				stream = append(stream, run(true))
			} else {
				stream = append(stream, run(true))
				whole = append(whole, run(false))
			}
		}
		t.Logf("actual %s wire=%d logical=%d stock=%+v streamed=%+v", x.Name, x.Wire, x.Logical, whole, stream)
		if x.Name == "nix-source" || x.Name == "concat" {
			h := sha256.New()
			start := time.Now()
			v, e := repZSParse(bytes.NewReader(c), h, io.Discard, repZSOptions{repZSLimits: repZSDefaultLimits(), NoSeqModel: true})
			if e != nil || v.Stats.PlainBytes != x.Logical || fmt.Sprintf("%x", h.Sum(nil)) != x.PlainSHA {
				t.Fatal("existing streaming recipe reference", e)
			}
			t.Logf("actual %s full recipe parse wall=%s exact output", x.Name, time.Since(start))
		}
		if _, e := decodeZstdStream(context.Background(), bytes.NewReader(c), io.Discard, x.Logical-1, repZSDefaultLimits()); e == nil {
			t.Fatal("declared output bound accepted")
		}
		if _, e := decodeZstdStream(context.Background(), bytes.NewReader(c[:len(c)-1]), io.Discard, x.Logical, repZSDefaultLimits()); e == nil {
			t.Fatal("truncated input accepted")
		}
		if _, e := decodeZstdStream(context.Background(), bytes.NewReader(c), shortZstd3552{}, x.Logical, repZSDefaultLimits()); e != io.ErrShortWrite {
			t.Fatal("short sink", e)
		}
		if x.Name == "holdout-check" || x.Name == "elf" {
			bad := bytes.Clone(c)
			bad[len(bad)-1] ^= 1
			if _, e := decodeZstdStream(context.Background(), bytes.NewReader(bad), io.Discard, x.Logical, repZSDefaultLimits()); e == nil {
				t.Fatal("frame checksum mismatch accepted")
			}
		}
	}
}
