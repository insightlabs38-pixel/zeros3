//go:build backloglab && linux

package main

import (
	"bytes"
	"compress/flate"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type backlogCacheSample struct {
	kind   byte
	raw    []byte
	stored int
}

func backlogCacheInflate(payload []byte) ([]byte, error) {
	r := flate.NewReader(bytes.NewReader(payload))
	defer r.Close()
	return io.ReadAll(io.LimitReader(r, rgPlanCacheEntry+1))
}
func backlogCacheCompressionScreen(t *testing.T, root string) {
	t.Helper()
	dir := filepath.Join(root, rgPlanCacheDir)
	c := &rgPlanCache{dir: dir}
	c.loadSmall()
	var samples []backlogCacheSample
	add := func(kind byte, p []byte) {
		raw, e := backlogCacheInflate(p)
		if e != nil || len(raw) > rgPlanCacheEntry {
			t.Fatalf("cache sample: %v", e)
		}
		samples = append(samples, backlogCacheSample{kind, raw, len(p)})
	}
	names := make([]string, 0, len(c.small))
	for key := range c.small {
		names = append(names, key)
	}
	slices.Sort(names)
	for _, key := range names {
		add(key[0], c.small[key].payload)
	}
	files, e := os.ReadDir(dir)
	if e != nil {
		t.Fatal(e)
	}
	for _, f := range files {
		name := f.Name()
		if len(name) != 65 {
			continue
		}
		k, e := decodeHexSHA256(name[1:])
		if e != nil {
			continue
		}
		data, e := os.ReadFile(filepath.Join(dir, name))
		if e != nil {
			t.Fatal(e)
		}
		p, ok := rgPlanCacheOpen(data, name[0], k)
		if !ok {
			continue
		}
		add(name[0], p)
	}
	if len(samples) == 0 {
		t.Fatal("no cache samples")
	}
	type stat struct {
		raw, stored, small, large, smallrows, largerows int64
		ns                                              int64
	}
	for _, level := range []int{1, 3, 6, 9} {
		var total stat
		by := map[byte]stat{}
		for _, x := range samples {
			start := time.Now()
			p := xdDeflate(x.raw, level)
			ns := time.Since(start).Nanoseconds()
			out, e := backlogCacheInflate(p)
			if e != nil || !bytes.Equal(x.raw, out) {
				t.Fatal("compression roundtrip", e)
			}
			if level == 1 && len(p) != x.stored {
				t.Fatal("native best-speed representation size differs", len(p), x.stored)
			}
			update := func(s *stat) {
				s.raw += int64(len(x.raw))
				s.stored += int64(len(p))
				s.ns += ns
				if len(p) <= rgPlanSmallEntry {
					s.small += int64(len(p) + 37)
					s.smallrows++
				} else {
					s.large += (int64(len(p)+45) + 4095) &^ 4095
					s.largerows++
				}
			}
			update(&total)
			v := by[x.kind]
			update(&v)
			by[x.kind] = v
		}
		floor := total.large
		if total.smallrows > 0 {
			floor += (total.small + 8 + 4095) &^ 4095
		}
		t.Logf("cache-level=%d entries=%d raw=%d compressed=%d small=%d large=%d compacted-block-floor=%d encode_ns=%d", level, len(samples), total.raw, total.stored, total.smallrows, total.largerows, floor, total.ns)
		for k, v := range by {
			t.Logf("kind=%c level=%d raw=%d compressed=%d small=%d large=%d encode_ns=%d", k, level, v.raw, v.stored, v.smallrows, v.largerows, v.ns)
		}
	}
}
