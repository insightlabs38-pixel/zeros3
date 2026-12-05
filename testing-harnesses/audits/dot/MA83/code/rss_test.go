package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
)

func TestMA83Prepare(t *testing.T) {
	if os.Getenv("MA83_RECIPE") == "" {
		t.Skip("recipe path unset")
	}
	data := ma83Read(t, os.Getenv("MA83_CASE"))
	decoded, rec, _, e := hcLz4z3AnalyzeFrames(data, hcLz4z3Limits{})
	if e != nil || !bytes.Equal(decoded, ma83Read(t, "checker.plain")) {
		t.Fatal(e)
	}
	if e = os.WriteFile(os.Getenv("MA83_RECIPE"), rec, 0600); e != nil {
		t.Fatal(e)
	}
}
func TestMA83Isolated(t *testing.T) {
	name := os.Getenv("MA83_RECIPE")
	if name == "" {
		t.Skip("recipe not set")
	}
	rec, e := os.ReadFile(name)
	if e != nil {
		t.Fatal(e)
	}
	plain := ma83Read(t, "checker.plain")
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	for i := 0; i < 12; i++ {
		if e = hcLz4z3ReplayFrames(io.Discard, rec, bytes.NewReader(plain), hcLz4z3Limits{}); e != nil {
			t.Fatal(e)
		}
	}
	runtime.ReadMemStats(&b)
	fmt.Printf("replays=12 logical_bytes_each=%d bytes_allocated=%d\n", len(plain), b.TotalAlloc-a.TotalAlloc)
}
