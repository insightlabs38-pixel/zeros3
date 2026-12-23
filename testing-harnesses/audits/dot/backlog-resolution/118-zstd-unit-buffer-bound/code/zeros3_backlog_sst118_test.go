package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogSST118(t *testing.T) {
	root := os.Getenv("ZEROS3_SST117_ROOT")
	files, e := filepath.Glob(filepath.Join(root, "*.sst"))
	if e != nil || len(files) != 6 {
		t.Fatal("fixtures", e)
	}
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			b, e := os.ReadFile(f)
			if e != nil {
				t.Fatal(e)
			}
			lim := repStructuredSSTLimits()
			comps := map[repSSID][]byte{}
			raw, _, st, e := repSSEncode(bytes.NewReader(b), int64(len(b)), repSSOptions{Form: repSSFormUKV, Cutter: &repSSHashCutter{Target: 16 << 10, Max: 64 << 10}, Limits: lim}, func(_ string, id repSSID, p []byte) error { comps[id] = append([]byte(nil), p...); return nil })
			if e != nil {
				t.Fatal(e)
			}
			get := func(id repSSID) ([]byte, error) {
				p, ok := comps[id]
				if !ok || sha256.Sum256(p) != [32]byte(id) {
					return nil, fmt.Errorf("missing component")
				}
				return p, nil
			}
			var a, z runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&a)
			at, cpu := time.Now(), heat93CPU()
			for range 3 {
				var out bytes.Buffer
				if e = repSSDecode(&out, raw, get, lim); e != nil || !bytes.Equal(out.Bytes(), b) {
					t.Fatal("whole exact", e)
				}
			}
			runtime.ReadMemStats(&z)
			t.Logf("input=%x recipe=%x blocks=%d codecs=%v whole_alloc_per=%.1f whole_allocs_per=%.1f CPU=%s wall=%s", sha256.Sum256(b), sha256.Sum256(raw), st.Blocks, st.CompBlocks, float64(z.TotalAlloc-a.TotalAlloc)/3, float64(z.Mallocs-a.Mallocs)/3, heat93CPU()-cpu, time.Since(at))
			rng := rand.New(rand.NewPCG(118, 3))
			runtime.GC()
			runtime.ReadMemStats(&a)
			at, cpu = time.Now(), heat93CPU()
			for range 64 {
				n := min(4096, int64(len(b)))
				off := rng.Int64N(int64(len(b)) - n + 1)
				var out bytes.Buffer
				if _, e = repSSDecodeRange(&out, raw, get, off, n, lim); e != nil || !bytes.Equal(out.Bytes(), b[off:off+n]) {
					t.Fatal("range proof", e)
				}
			}
			runtime.ReadMemStats(&z)
			t.Logf("range_alloc_per=%.1f range_allocs_per=%.1f CPU=%s wall=%s", float64(z.TotalAlloc-a.TotalAlloc)/64, float64(z.Mallocs-a.Mallocs)/64, heat93CPU()-cpu, time.Since(at))
		})
	}
}
