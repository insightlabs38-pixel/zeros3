package main

import (
	"bytes"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func rows124Price(c *packCompressor, b []byte) int64 {
	p, _ := c.encode(b)
	return int64(len(p)) + packRecordBytesMin + 34
}
func rows124Field(b []byte, w, j, k int) []byte {
	n := len(b) / w
	out := make([]byte, n*k)
	for i := 0; i < n; i++ {
		copy(out[i*k:], b[i*w+j:i*w+j+k])
	}
	return out
}
func rows124Sample(b []byte, w, num, den int) []byte {
	step := (64 << 10) / w * w
	if len(b) < step {
		return b[:len(b)/w*w]
	}
	maxOff := (len(b) - step) / w * w
	from := maxOff * num / den / w * w
	return b[from : from+step]
}
func rows124DP(a, b []byte, w int) []int {
	c := newPackCompressor()
	c.static = true
	c.num = true
	dp := make([]int64, w+1)
	prev := make([]int, w+1)
	for i := 1; i <= w; i++ {
		dp[i] = 1 << 62
	}
	for i := 1; i <= w; i++ {
		for _, k := range []int{1, 2, 3, 4, 6, 8, 12, 16, 24, 32} {
			j := i - k
			if j < 0 {
				continue
			}
			p := rows124Price(c, rows124Field(a, w, j, k)) + rows124Price(c, rows124Field(b, w, j, k))
			if dp[j]+p < dp[i] {
				dp[i] = dp[j] + p
				prev[i] = k
			}
		}
	}
	var f []int
	for i := w; i > 0; {
		k := prev[i]
		if k <= 0 {
			panic("dp")
		}
		f = append(f, k)
		i -= k
	}
	slices.Reverse(f)
	return f
}
func rows124LayoutPrice(c *packCompressor, b []byte, w int, f []int, planes bool) int64 {
	parts := rows122Split(b, w, f)
	if planes {
		return rows124Price(c, bytes.Join(parts, nil))
	}
	var p int64
	seen := map[string]bool{}
	for _, part := range parts {
		if len(part) > 0 && !seen[string(part)] {
			p += rows124Price(c, part)
			seen[string(part)] = true
		}
	}
	return p
}
func rows124Run(t *testing.T, s *Store, b []byte) {
	t.Helper()
	if len(b) < 64<<10 {
		t.Log("small control: raw fallback by geometry")
		return
	}
	at, cpu := time.Now(), heat93CPU()
	w := rows122Infer(b)
	v := rows122Infer(b[len(b)/2:])
	if w != v {
		t.Logf("unstable strides=%d/%d: raw", w, v)
		rows122Pack(t, s, b, rows122Layout{}, "raw")
		return
	}
	a, z, validation := rows124Sample(b, w, 0, 1), rows124Sample(b, w, 1, 3), rows124Sample(b, w, 2, 3)
	f := rows124DP(a, z, w)
	ones := make([]int, w)
	for i := range ones {
		ones[i] = 1
	}
	comp := newPackCompressor()
	comp.static = true
	comp.num = true
	// Choose only on an independent validation window and retain a margin for
	// extra representation metadata/geometry. Original exact full result below.
	raw := rows124Price(comp, validation)
	plane := rows124LayoutPrice(comp, validation, w, ones, true)
	field := rows124LayoutPrice(comp, validation, w, f, false)
	mode := "raw"
	lay := rows122Layout{}
	best := raw
	if plane*100 < best*97 {
		mode = "planes"
		lay = rows122Layout{w, ones}
		best = plane
	}
	if field*100 < best*97 {
		mode = "native-price-fields"
		lay = rows122Layout{w, f}
	}
	t.Logf("stride=%d fields=%v validation_raw=%d plane=%d fields=%d auto=%s analysis_cpu=%s analysis_wall=%s", w, f, raw, plane, field, mode, heat93CPU()-cpu, time.Since(at))
	rows122Pack(t, s, b, rows122Layout{}, "raw")
	// The full (unselected) numeric-priced representation is recorded for
	// evidence even when validation rejects it.
	rows122Pack(t, s, b, rows122Layout{w, f}, "native-price-fields")
	if mode == "planes" {
		rows122Pack(t, s, b, lay, "planes")
	}
}
func TestBacklogRows124(t *testing.T) {
	root := os.Getenv("ZEROS3_ROWS122_ROOT")
	files, e := filepath.Glob(filepath.Join(root, "*.bin"))
	if e != nil || len(files) < 3 {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, p := range files {
		t.Run(filepath.Base(p), func(t *testing.T) {
			b, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			rows124Run(t, s, b)
		})
	}
	for _, p := range strings.Split(os.Getenv("ZEROS3_ROWS124_CONTROLS"), ":") {
		if p == "" {
			continue
		}
		t.Run(filepath.Base(p), func(t *testing.T) {
			b, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			if len(b) > 1<<20 {
				b = b[:1<<20]
			}
			rows124Run(t, s, b)
		})
	}
	t.Run("uniform-control", func(t *testing.T) {
		b := make([]byte, 1<<20)
		r := rand.New(rand.NewPCG(124, 2))
		for i := range b {
			b[i] = byte(r.Uint32())
		}
		rows124Run(t, s, b)
	})
}
