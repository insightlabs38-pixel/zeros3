package main

import (
	"bytes"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA421RestartStreamExact(t *testing.T) {
	r := rand.New(rand.NewPCG(421, 72))
	for i := range 90 {
		n := int64(1+i%10)*exeBlock + int64(i)
		var xs [][2]int64
		p := int64(0)
		for p < n {
			q := min(n, p+1+int64(r.Uint64()%11))
			xs = append(xs, [2]int64{p, q})
			p = q + int64(r.Uint64()%uint64(1+i%50))
		}
		nw := newExeRestartStream(n)
		for _, v := range xs {
			nw.add(v[0], v[1])
		}
		if !slices.Equal(exeRestarts(xs, n), nw.finish()) {
			t.Fatal("restart stream differs", i)
		}
	}
}
func TestMA421ActualExe(t *testing.T) {
	file := os.Getenv("MA421_TOOL_BINARY")
	if file == "" {
		var e error
		file, e = os.Executable()
		if e != nil {
			t.Fatal(e)
		}
	}
	base, e := os.ReadFile(file)
	if e != nil {
		t.Fatal(e)
	}
	image, e := exeParse(base)
	if e != nil {
		t.Fatal(e)
	}
	ref := slices.Clone(base)
	old, e := ma421NormalizeOld(ref, image)
	if e != nil {
		t.Fatal(e)
	}
	for j, v := range []bool{false, true, true, false, false, true} {
		run := ma421NormalizeOld
		if v {
			run = exeNormalize
		}
		scratch := slices.Clone(base)
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		ts := time.Now()
		out, e := run(scratch, image)
		el := time.Since(ts)
		runtime.ReadMemStats(&b)
		if e != nil || !bytes.Equal(old.marshal(), out.marshal()) || !bytes.Equal(scratch, ref) {
			t.Fatal("canonical bytes or restart table differs", e, j)
		}
		t.Logf("MA421 binary_B %d regions %d streamed_restart %t trial %d normalize_alloc_B %d elapsed_us %d", len(base), len(image.regions), v, j, b.TotalAlloc-a.TotalAlloc, el.Microseconds())
	}
}
