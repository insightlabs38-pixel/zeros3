package main

import (
	"bytes"
	"encoding/binary"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA423DenseSlots(t *testing.T) {
	r := rand.New(rand.NewPCG(423, 9))
	for i := range 70 {
		raw := make([]byte, 128+11*i)
		for k := range raw {
			raw[k] = byte(r.Uint32())
		}
		const va = 4096
		units := []exeUnit{{va + 72, 0x8b050fe8}, {va + 75, 0x0f85c5c4}}
		for k := 0; k+5 <= len(raw); k += 5 {
			raw[k] = 0xe8
			at := units[k%len(units)].va
			binary.LittleEndian.PutUint32(raw[k+1:], uint32(int64(at)-int64(va+k+5)))
		}
		im := &exeImage{regions: []exeRegion{{0, int64(len(raw)), va, true}}, units: units}
		a, b := slices.Clone(raw), slices.Clone(raw)
		x, e := ma421NormalizeOld(a, im)
		if e != nil {
			t.Fatal(e)
		}
		y, e := exeNormalize(b, im)
		if e != nil || !bytes.Equal(a, b) || !bytes.Equal(x.marshal(), y.marshal()) {
			t.Fatal("dense candidate differs", i, e)
		}
	}
}

func TestMA423RealSlots(t *testing.T) {
	path := os.Getenv("MA423_TOOL_BINARY")
	if path == "" {
		var e error
		path, e = os.Executable()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	im, e := exeParse(raw)
	if e != nil {
		t.Fatal(e)
	}
	ref := slices.Clone(raw)
	expect, e := ma421NormalizeOld(ref, im)
	if e != nil {
		t.Fatal(e)
	}
	for j, mode := range []bool{false, true, true, false, false, true} {
		setup := slices.Clone(raw)
		run := ma421NormalizeOld
		if mode {
			run = exeNormalize
		}
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		start := time.Now()
		v, e := run(setup, im)
		wall := time.Since(start)
		runtime.ReadMemStats(&b)
		if e != nil || !bytes.Equal(setup, ref) || !bytes.Equal(v.marshal(), expect.marshal()) {
			t.Fatal("native recipes differ", j, e)
		}
		t.Logf("MA423 executable_B %d deferred %t trial %d allocation_B %d elapsed_us %d", len(raw), mode, j, b.TotalAlloc-a.TotalAlloc, wall.Microseconds())
	}
}
