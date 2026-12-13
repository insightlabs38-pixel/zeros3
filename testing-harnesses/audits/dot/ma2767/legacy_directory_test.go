package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestMA2767LegacyDirectory(t *testing.T) {
	shape := os.Getenv("MA2767_SHAPE")
	if shape == "" {
		t.Skip("paired native directory fixture only")
	}
	dir := t.TempDir()
	w, e := OpenStore(dir)
	mustOK(t, e)
	defer w.Close()
	n := 0
	switch shape {
	case "empty":
	case "wide":
		n = 24000
	case "compat":
		n = 2048
	default:
		t.Fatal("invalid fixture", shape)
	}
	for i := 0; i < 256; i++ {
		mustOK(t, os.MkdirAll(filepath.Join(w.authDir(), fmt.Sprintf("%02x", i)), 0755))
	}
	var expected [][32]byte
	for i := 0; i < n; i++ {
		id := ma2744Digest(i + 811000)
		path := w.authPath(id)
		mustOK(t, os.WriteFile(path, nil, 0644))
		expected = append(expected, id)
		if shape == "compat" && i%71 == 0 {
			upper := strings.ToUpper(filepath.Base(path)[:64]) + ".body"
			assert := filepath.Join(filepath.Dir(path), upper)
			if assert != path {
				mustOK(t, os.WriteFile(assert, nil, 0644))
				expected = append(expected, id)
			}
		}
	}
	if shape == "compat" {
		mustOK(t, os.MkdirAll(filepath.Join(w.authDir(), "GG"), 0755))
		for i := 0; i < 96; i++ {
			id := ma2744Digest(i + 911000)
			name := filepath.Base(w.authPath(id))
			for _, d := range []string{"GG", fmt.Sprintf("%02x", id[0]^1)} {
				mustOK(t, os.WriteFile(filepath.Join(w.authDir(), d, name), nil, 0644))
			}
			d := filepath.Dir(w.authPath(id))
			mustOK(t, os.Mkdir(filepath.Join(d, name), 0755))
			mustOK(t, os.WriteFile(filepath.Join(d, name[:60]+".body"), nil, 0644))
		}
	}
	slices.SortFunc(expected, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	check := func() [][32]byte {
		k, e := w.authLegacyFiles()
		mustOK(t, e)
		if !slices.Equal(k, expected) {
			t.Fatal("legacy inventory changed", len(k), len(expected))
		}
		return k
	}
	check()
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	c, start := df72CPU(), time.Now()
	var k [][32]byte
	for j := 0; j < 12; j++ {
		k = check()
	}
	dt, cpu := time.Since(start), df72CPU()-c
	runtime.ReadMemStats(&b)
	h := sha256.New()
	for _, id := range k {
		h.Write(id[:])
	}
	t.Logf("MA2767 shape=%s arm=%s pair=%s keys=%d elapsed_ns=%d cpu_ns=%d alloc=%d sha256=%x",
		shape, os.Getenv("MA2767_MODE"), os.Getenv("MA2767_PAIR"), len(k), dt.Nanoseconds(), cpu.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, h.Sum(nil))
}
