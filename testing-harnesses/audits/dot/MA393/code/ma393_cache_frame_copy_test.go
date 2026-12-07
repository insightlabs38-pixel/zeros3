package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA393ExactCacheFrame(t *testing.T) {
	defer func() { ma393Frame = false }()
	for _, shape := range []string{"short", "mixed", "random"} {
		raw := make([]byte, 512)
		if shape != "short" {
			raw = make([]byte, 4<<20)
		}
		rng := rand.New(rand.NewSource(393))
		rng.Read(raw)
		if shape == "mixed" {
			for i := 0; i < len(raw); i += 32 {
				for j := 0; j < 24; j++ {
					raw[i+j] = byte(i >> 5)
				}
			}
		}
		k := sha256.Sum256([]byte(shape))
		var expect []byte
		for i, mode := range []bool{false, true, true, false, false, true} {
			ma393Frame = mode
			dir := filepath.Join(t.TempDir(), rgPlanCacheDir)
			c := &rgPlanCache{dir: dir, budget: 64 << 20, start: time.Now(), used: map[string]bool{}}
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			at := time.Now()
			c.put('P', k, raw)
			us := time.Since(at).Microseconds()
			runtime.ReadMemStats(&b)
			wire, e := os.ReadFile(c.path('P', k))
			if e != nil || c.st.Written != 1 || c.st.WrittenBytes != int64(len(wire)) {
				t.Fatal(shape, mode, e, c.st)
			}
			if i == 0 {
				expect = wire
			}
			if !bytes.Equal(wire, expect) || !bytes.Equal(c.get('P', k), raw) {
				t.Fatal("cache frame identity/equivalence lost", shape, mode)
			}
			t.Logf("MA393 shape %s single_frame %t i %d input_B %d stored_B %d elapsed_us %d alloc_B %d", shape, mode, i, len(raw), len(wire), us, b.TotalAlloc-a.TotalAlloc)
		}
	}
	// A failed budget must not commit any entry in either path.
	for _, mode := range []bool{false, true} {
		ma393Frame = mode
		dir := filepath.Join(t.TempDir(), rgPlanCacheDir)
		c := &rgPlanCache{dir: dir, budget: 0, start: time.Now(), used: map[string]bool{}}
		c.put('P', [32]byte{}, []byte(fmt.Sprint(mode)))
		if c.st.Written != 0 || c.st.Skipped != 1 {
			t.Fatal("budget control", mode, c.st)
		}
	}
}
