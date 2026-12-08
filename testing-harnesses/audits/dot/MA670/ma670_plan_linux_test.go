package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func TestMA670WriteNativePlanPayloads(t *testing.T) {
	lab := df24Lab(t)
	df24Optimize(t, lab, OptimizePolicy{})
	dir := filepath.Join(lab.s.root, rgPlanCacheDir)
	source, e := os.ReadDir(dir)
	mustOK(t, e)
	var raw [][]byte
	for _, entry := range source {
		if entry.IsDir() {
			continue
		}
		v, e := os.ReadFile(filepath.Join(dir, entry.Name()))
		mustOK(t, e)
		if len(v) < 45 {
			continue
		}
		var k [32]byte
		copy(k[:], v[5:37])
		dry, ok := rgPlanCacheOpen(v, v[4], k)
		if !ok {
			t.Fatal("invalid native plan receipt")
		}
		rd := flate.NewReader(bytes.NewReader(dry))
		payload, e := io.ReadAll(rd)
		mustOK(t, e)
		mustOK(t, rd.Close())
		raw = append(raw, payload)
	}
	if len(raw) < 8 {
		t.Fatalf("only %d native payloads", len(raw))
	}
	expected := make([][]byte, len(raw))
	for i, b := range raw {
		expected[i] = planDeflate670(b)
	}
	poolPlan670 = os.Getenv("MA670_MODE") == "pooled"
	defer func() { poolPlan670 = false }()
	d := filepath.Join(t.TempDir(), rgPlanCacheDir)
	c := &rgPlanCache{dir: d, budget: 256 << 20, start: time.Now(), used: map[string]bool{}}
	var b, a runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&b)
	started := time.Now()
	const n = 320
	for i := range n {
		j := i % len(raw)
		k := sha256.Sum256(strconv.AppendInt(nil, int64(i), 10))
		c.put('S', k, raw[j])
	}
	elapsed := time.Since(started)
	runtime.ReadMemStats(&a)
	if c.st.Written != n {
		t.Fatalf("short writes: %+v", c.st)
	}
	h := sha256.New()
	for i := range n {
		k := sha256.Sum256(strconv.AppendInt(nil, int64(i), 10))
		out, e := os.ReadFile(c.path('S', k))
		mustOK(t, e)
		payload, ok := rgPlanCacheOpen(out, 'S', k)
		if !ok || !bytes.Equal(payload, expected[i%len(raw)]) {
			t.Fatalf("persistent compressed bytes changed at %d", i)
		}
		if !bytes.Equal(c.get('S', k), raw[i%len(raw)]) {
			t.Fatalf("data changed at %d", i)
		}
		h.Write(out)
	}
	t.Logf("MA670 mode=%s seed_entries=%d writes=%d bytes=%d digest=%x alloc=%d mallocs=%d ns=%d", os.Getenv("MA670_MODE"), len(raw), n, c.st.WrittenBytes, h.Sum(nil), a.TotalAlloc-b.TotalAlloc, a.Mallocs-b.Mallocs, elapsed.Nanoseconds())
}
