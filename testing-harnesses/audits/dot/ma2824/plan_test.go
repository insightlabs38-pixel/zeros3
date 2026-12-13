package main

import (
	"crypto/sha256"
	"encoding/binary"
	"os"
	"reflect"
	"runtime"
	"testing"
)

func ma2820Equal(t *testing.T, c []compactCandidate, goal, minSize int64) {
	t.Helper()
	want, tail := ma2820PlanCopies(c, goal, minSize)
	got, d := planPackBatches(c, goal, minSize)
	if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(d, tail) {
		t.Fatalf("batch plan differs for n=%d target=%d min=%d", len(c), goal, minSize)
	}
	if !ma2820Views {
		return
	}
	for _, g := range got {
		if cap(g) != len(g) {
			t.Fatal("batch view can overwrite neighbor")
		}
	}
	if cap(d) != len(d) {
		t.Fatal("deferred view has spare capacity")
	}
}

func TestMA2820Views(t *testing.T) {
	// Deterministic exhaustive small-case geometry, varied record sizes,
	// including exact closing, empty, tail deferral and last-batch merging.
	var input [32]compactCandidate
	for i := range input {
		input[i] = compactCandidate{sum: [32]byte{byte(i + 1)}, size: int64(1 + (i*17)%127)}
	}
	for n := 0; n <= len(input); n++ {
		for _, goal := range []int64{1, 44, 193, 427, 1024, 8192} {
			for _, minSize := range []int64{0, 44, 199, 512, 8192} {
				ma2820Equal(t, input[:n], goal, minSize)
			}
		}
	}
}

func TestMA2820PlannerCosts(t *testing.T) {
	if os.Getenv("MA2820_SHAPE") == "" {
		t.Skip("planner diagnostic")
	}
	raw := ma2777SourceCorpus(t, os.Getenv("MA2777_ARCHIVES"))
	var unique []compactCandidate
	seen := map[[32]byte]bool{}
	for len(raw) > 0 {
		n := findCDCBoundary(raw)
		d := sha256.Sum256(raw[:n])
		if !seen[d] {
			seen[d] = true
			unique = append(unique, compactCandidate{sum: d, size: int64(n)})
		}
		raw = raw[n:]
	}
	if len(unique) < 32 {
		t.Fatal("insufficient source-derived boundaries", len(unique))
	}
	var c []compactCandidate
	switch os.Getenv("MA2820_SHAPE") {
	case "archive":
		c = unique
	case "replicated-widths", "spare-cap":
		n := 65536
		capacity := n + n/8
		if os.Getenv("MA2820_SHAPE") == "spare-cap" {
			capacity = 2 * n
		}
		c = make([]compactCandidate, n, capacity)
		for i := range c {
			x := unique[i%len(unique)]
			binary.LittleEndian.PutUint64(x.sum[24:], uint64(i))
			c[i] = x
		}
	default:
		t.Fatal("unknown shape")
	}
	const target, minSize int64 = 8 << 20, 1 << 20
	ma2820Equal(t, c, target, minSize)
	reps := 64
	if len(c) > 10000 {
		reps = 12
	}
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	cpu0 := df72CPU()
	var res [][]compactCandidate
	var rest []compactCandidate
	for i := 0; i < reps; i++ {
		res, rest = planPackBatches(c, target, minSize)
	}
	cpu := df72CPU() - cpu0
	runtime.ReadMemStats(&z)
	n := len(rest)
	footprint := cap(rest)
	for _, b := range res {
		n += len(b)
		footprint += cap(b)
	}
	if n != len(c) {
		t.Fatal("row count", n, len(c))
	}
	// Compare row slots kept by the plan alone if the input dies; not RSS or total lifetime.
	if ma2820Views {
		footprint = cap(c)
		if ma2824Trim && cap(c)-len(c) > max(64, len(c)/8) {
			footprint = len(c)
		}
	}
	t.Logf("MA2824 shape=%s arm=%s pair=%s rows=%d batches=%d tail=%d reps=%d slots=%d alloc=%d cpu=%d", os.Getenv("MA2820_SHAPE"), os.Getenv("MA2820_MODE"), os.Getenv("MA2820_PAIR"), len(c), len(res), len(rest), reps, footprint, z.TotalAlloc-a.TotalAlloc, cpu.Nanoseconds())
}
