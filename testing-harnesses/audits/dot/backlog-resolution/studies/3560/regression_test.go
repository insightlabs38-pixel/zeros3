package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeLZMA2Stream3560(t *testing.T) {
	// RawSize has an underscored field in the producer receipt.
	var rows []struct {
		Name, Path string
		RawSHA     string `json:"raw_sha"`
		Raw, Wire  int64
		Blocks     []struct {
			Offset, Header, Coded int64
			RawSize               int64 `json:"raw_size"`
			Dictionary            int
			RawSHA                string `json:"raw_sha"`
			Chunks                []struct {
				Control    int
				Raw, Coded int64
			}
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3559/out/result.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	for _, x := range rows {
		f, e := os.Open(x.Path)
		if e != nil {
			t.Fatal(e)
		}
		whole := sha256.New()
		var capPeak int
		var total int64
		var chunks int
		var direct, baseline time.Duration
		var allocDirect, allocBaseline uint64
		for i, q := range x.Blocks {
			pos := q.Offset + q.Header
			wire := make([]byte, q.Coded)
			if n, e := f.ReadAt(wire, pos); e != nil || int64(n) != q.Coded {
				t.Fatal("raw stage extent", e)
			}
			run := func(stream bool) {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				h := sha256.New()
				if stream {
					res, e := backlogLZMA2Stream3560(io.NewSectionReader(f, pos, q.Coded), io.MultiWriter(h, whole), q.RawSize, q.Dictionary)
					if e != nil || res.Decoded != q.RawSize || res.Chunks != len(q.Chunks) || res.WindowCap > q.Dictionary+3+(4<<20) {
						t.Fatal("stream", x.Name, i, res, e)
					}
					chunks += res.Chunks
					total += res.Decoded
					capPeak = max(capPeak, res.WindowCap)
					direct += time.Since(start)
					runtime.ReadMemStats(&b)
					allocDirect += b.TotalAlloc - a.TotalAlloc
				} else {
					out, e := backlogLZMA2Default3522(wire, int(q.RawSize), q.Dictionary)
					if e != nil {
						t.Fatal("full stage", x.Name, i, e)
					}
					h.Write(out)
					baseline += time.Since(start)
					runtime.ReadMemStats(&b)
					allocBaseline += b.TotalAlloc - a.TotalAlloc
				}
				if fmt.Sprintf("%x", h.Sum(nil)) != q.RawSHA {
					t.Fatal("independent liblzma raw stage SHA", x.Name, i)
				}
			}
			if i%2 == 0 {
				run(false)
				run(true)
			} else {
				run(true)
				run(false)
			}
			if i == 0 {
				if _, e := backlogLZMA2Stream3560(bytes.NewReader(wire[:len(wire)-1]), io.Discard, q.RawSize, q.Dictionary); e == nil {
					t.Fatal("missing end accepted")
				}
				if _, e := backlogLZMA2Stream3560(bytes.NewReader(append(bytes.Clone(wire), 0)), io.Discard, q.RawSize, q.Dictionary); e == nil {
					t.Fatal("trailing bytes accepted")
				}
			}
		}
		f.Close()
		if total != x.Raw || fmt.Sprintf("%x", whole.Sum(nil)) != x.RawSHA {
			t.Fatal(total, x.Raw)
		}
		t.Logf("actual %s blocks=%d controls=%d logical=%d history-cap=%d whole-stage=%s/%d allocated rolling=%s/%d allocated", x.Name, len(x.Blocks), chunks, total, capPeak, baseline, allocBaseline, direct, allocDirect)
	}
}
