package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA1462CompactStorePutAllocation(t *testing.T) {
	defer func() { ma1462Exact = false }()
	cases := []struct {
		name           string
		size           int
		rich, distinct bool
	}{
		{"single-shared", 1024, false, false},
		{"single-distinct", 3072, false, true},
		{"metadata", 4096, true, true},
		{"multi", 192 << 10, false, true},
	}
	for ci, g := range cases {
		n := 64
		if g.size > 100<<10 {
			n = 16
		}
		bodies := make([][]byte, n)
		for i := range bodies {
			seed := 8000 + ci
			if g.distinct {
				seed += i * 13
			}
			bodies[i] = df72Text(seed, g.size)
		}
		meta := map[string]string{}
		if g.rich {
			for i := 0; i < 20; i++ {
				meta[fmt.Sprintf("field-%02d", i)] = strings.Repeat("data", 1+i%9)
			}
		}
		root := t.TempDir()
		for p := 0; p < 5; p++ {
			for j := 0; j < 2; j++ {
				arm := (p + j) % 2
				ma1462Exact = arm == 1
				s, e := OpenStore(filepath.Join(root, fmt.Sprintf("store%d-%d", p, arm)))
				mustOK(t, e)
				mustOK(t, s.CreateBucket("native"))
				// Warm both the feature fence and the segment paths before timing.
				_, e = s.PutObject("native", "warmup", bodies[0], "text/plain", meta)
				mustOK(t, e)
				keys := make([]string, n)
				for i := range keys {
					keys[i] = fmt.Sprintf("obj-%d", i)
				}
				var pre, post runtime.MemStats
				runtime.ReadMemStats(&pre)
				start := time.Now()
				for i, k := range keys {
					_, e = s.PutObject("native", k, bodies[i], "text/plain", meta)
					mustOK(t, e)
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&post)
				for _, i := range []int{0, n / 2, n - 1} {
					bin := df71ManifestBytes(t, s, "native", keys[i])
					m, e := decodeBinaryManifest(bin)
					mustOK(t, e)
					stock, e := encodeCompactManifest(m)
					mustOK(t, e)
					if !bytes.Equal(stock, bin) {
						t.Fatal("native write digest differs")
					}
					_, data, e := s.GetObject("native", keys[i])
					mustOK(t, e)
					if !bytes.Equal(data, bodies[i]) {
						t.Fatal("native object differs")
					}
				}
				mustOK(t, s.Close())
				t.Logf("MA1462 timed cohort=%s pair=%d arm=%d n=%d ns=%d alloc=%d count=%d", g.name, p, arm, n, elapsed.Nanoseconds()/int64(n), (post.TotalAlloc-pre.TotalAlloc)/uint64(n), (post.Mallocs-pre.Mallocs)/uint64(n))
			}
		}
	}
}
