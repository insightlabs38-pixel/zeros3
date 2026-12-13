package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA2747GroupFrameBorrow(t *testing.T) {
	shape := os.Getenv("MA2747_SHAPE")
	if shape == "" {
		t.Skip("paired native fixture only")
	}
	var n, g int
	switch shape {
	case "single":
		n, g = 768, 1
		b9Grouped(t, 256<<10)
	case "mixed":
		n, g = 384, 0
		b9Grouped(t, 48<<10)
	default:
		t.Fatal("unknown shape", shape)
	}
	f, expect := ma2744Records(t, n, g)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.ensureFeature(agFeature))
	ma2747Borrowed.Store(0)
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	c0, start := df72CPU(), time.Now()
	add := func(g [][]byte) { s.auth.pubMu.Lock(); defer s.auth.pubMu.Unlock(); mustOK(t, s.agAppend(g, nil)) }
	if shape == "single" {
		for i := range f {
			add(f[i : i+1])
		}
	} else {
		add(f)
	}
	wall, cpu := time.Since(start), df72CPU()-c0
	runtime.ReadMemStats(&b)
	count := ma2747Borrowed.Load()
	if ma2747Borrow && ((shape == "single" && int(count) != len(f)) || (shape == "mixed" && count == 0)) {
		t.Fatal("missing borrow coverage", shape, count, len(f))
	}
	mustOK(t, s.Close())
	p := filepath.Join(dir, "bodies", agDirName)
	ds, e := os.ReadDir(p)
	mustOK(t, e)
	h := sha256.New()
	nb := 0
	ng := 0
	for _, d := range ds {
		if d.IsDir() {
			continue
		}
		raw, e := os.ReadFile(filepath.Join(p, d.Name()))
		mustOK(t, e)
		if len(raw) >= agHeaderLen && string(raw[:4]) == agMagic {
			io.WriteString(h, d.Name())
			h.Write(raw)
			nb += len(raw)
			ng++
		}
	}
	re, e := OpenStore(dir)
	mustOK(t, e)
	defer re.Close()
	for i := 0; i < n; i++ {
		k := ma2744Digest(i)
		body, known, e := re.agLoadRecord(k)
		mustOK(t, e)
		if !known || !bytes.Equal(body, expect[k]) {
			t.Fatal("frame/tomb changed", i)
		}
	}
	t.Logf("MA2747 shape=%s arm=%s pair=%s borrowed=%d frames=%d groups=%d bytes=%d elapsed_ns=%d cpu_ns=%d alloc=%d alloc_calls=%d sha256=%x",
		shape, os.Getenv("MA2747_MODE"), os.Getenv("MA2747_PAIR"), count, len(f), ng, nb, wall.Nanoseconds(), cpu.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, h.Sum(nil))
}
