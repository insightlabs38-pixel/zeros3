package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
)

func TestMA82PrepareRecipe(t *testing.T) {
	p := os.Getenv("MA82_RECIPE")
	if p == "" {
		t.Skip("no scratch recipe destination")
	}
	wire := ma82Read(t, "checker.ind.b4.frame.lz4")
	plain, r, _, e := hcLz4z3AnalyzeFrames(wire, hcLz4z3Limits{})
	if e != nil || !bytes.Equal(plain, ma82Read(t, "checker.full")) {
		t.Fatal(e)
	}
	if e = os.WriteFile(p, r, 0600); e != nil {
		t.Fatal(e)
	}
}
func TestMA82IsolatedReplay(t *testing.T) {
	p := os.Getenv("MA82_RECIPE")
	if p == "" {
		t.Skip("no scratch recipe input")
	}
	expected := ma82Read(t, "checker.full")
	r, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for i := 0; i < 12; i++ {
		if e = hcLz4z3ReplayFrames(io.Discard, r, bytes.NewReader(expected), hcLz4z3Limits{}); e != nil {
			t.Fatal(e)
		}
	}
	runtime.ReadMemStats(&after)
	fmt.Printf("independent replays=12 logical bytes each=%d allocated=%d\n", len(expected), after.TotalAlloc-before.TotalAlloc)
}
