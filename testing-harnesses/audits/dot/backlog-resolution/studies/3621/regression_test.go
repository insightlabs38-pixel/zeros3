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

func TestBacklogNativeZstdExpectedBound3621(t *testing.T) {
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
	b, e = os.ReadFile("/tmp/zs-resume/studies/3621/out/producers.json")
	if e != nil {
		t.Fatal(e)
	}
	var extra []row
	if e = json.Unmarshal(b, &extra); e != nil {
		t.Fatal(e)
	}
	panel.Rows = append(panel.Rows, extra...)
	ctx := context.Background()
	type m struct {
		Wall    time.Duration
		Alloc   uint64
		History int
	}
	for _, x := range panel.Rows {
		p, e := os.ReadFile(x.Path)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(p)) != x.WireSHA {
			t.Fatal("actual source", x.Name, e)
		}
		run := func(new bool) m {
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			h := sha256.New()
			start := time.Now()
			var q zstdStreamDecodeStats
			var e error
			if new {
				q, e = decodeZstdStream(ctx, bytes.NewReader(p), h, x.Logical, repZSDefaultLimits())
			} else {
				q, e = decodeZstdStreamStock3621(ctx, bytes.NewReader(p), h, x.Logical, repZSDefaultLimits())
			}
			if e != nil || q.Decoded != x.Logical || q.Consumed != x.Wire || fmt.Sprintf("%x", h.Sum(nil)) != x.PlainSHA {
				t.Fatal(x.Name, q, e)
			}
			elapsed := time.Since(start)
			runtime.ReadMemStats(&b)
			return m{elapsed, b.TotalAlloc - a.TotalAlloc, q.HistoryCap}
		}
		var old, new []m
		for i := 0; i < 3; i++ {
			if i%2 == 0 {
				old = append(old, run(false))
				new = append(new, run(true))
			} else {
				new = append(new, run(true))
				old = append(old, run(false))
			}
		}
		if x.Logical < 4096 {
			for _, q := range new {
				if int64(q.History) > x.Logical {
					t.Fatal("tiny history follows explicit output bound", x.Name, q)
				}
			}
		}
		if x.Logical > 0 {
			var dst bytes.Buffer
			if _, e := decodeZstdStream(ctx, bytes.NewReader(p), &dst, x.Logical-1, repZSDefaultLimits()); e == nil || int64(dst.Len()) > x.Logical-1 {
				t.Fatal("smaller expected output bound", x.Name, dst.Len(), e)
			}
		}
		if _, e := decodeZstdStream(ctx, bytes.NewReader(p[:len(p)-1]), io.Discard, x.Logical, repZSDefaultLimits()); e == nil {
			t.Fatal("truncated actual", x.Name)
		}
		t.Logf("actual %s expected=%d old=%+v expected-bound=%+v", x.Name, x.Logical, old, new)
	}
}
