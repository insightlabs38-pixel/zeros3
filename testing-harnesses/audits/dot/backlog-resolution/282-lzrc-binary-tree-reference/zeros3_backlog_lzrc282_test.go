package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

var backlogLZRC282BT bool

func TestBacklogLZRC282BinaryTree(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	wheels, e := filepath.Glob(filepath.Join(root, "reference51", "holdout", "*", "*.whl"))
	if e != nil || len(wheels) == 0 {
		t.Fatal("wheel", e)
	}
	for _, c := range []struct{ name, file string }{
		{"real-json", filepath.Join(root, "ingest84", "corpus", "real-cldr-crd-concat")},
		{"real-source", filepath.Join(root, "wholetrace47", "corpus", "6a8f18084021014b79f5b379c56c77554baa746e.go.txt")},
		{"scientific", filepath.Join(root, "arrays108", "fixtures", "ersst-sst-hold-4-180.bin")},
		{"compressed-wheel", wheels[0]},
	} {
		t.Run(c.name, func(t *testing.T) {
			raw, e := os.ReadFile(c.file)
			if e != nil || len(raw) < 64<<10 {
				t.Fatal(e)
			}
			var blocks [][]byte
			for i := 0; i < 4; i++ {
				off := i * (len(raw) - (64 << 10)) / 3
				blocks = append(blocks, raw[off:off+(64<<10)])
			}
			for rep := 0; rep < 2; rep++ {
				for _, depth := range []int{16, 32} {
					for _, bt := range []bool{rep%2 == 1, rep%2 == 0} {
						backlogLZRC282BT = bt
						enc := newLZRCEncoder()
						enc.Depth = depth
						runtime.GC()
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						var coded int
						fallback := 0
						for _, data := range blocks {
							out, ok := enc.encodeBlock(nil, data, len(data)-1)
							if !ok {
								if len(out) != 0 {
									t.Fatal("partial output")
								}
								coded += len(data)
								fallback++
								continue
							}
							dst := make([]byte, len(data))
							var m lzrcModel
							m.reset()
							if e = lzrcDecode(dst, 0, out, &m); e != nil || !bytes.Equal(dst, data) {
								t.Fatal("native exact decode", depth, bt, e)
							}
							coded += len(out)
						}
						wall := time.Since(at)
						runtime.ReadMemStats(&z)
						t.Logf("family=%s depth=%d bt=%t rep=%d exact_bytes=%d raw=%d wall=%s alloc=%d objects=%d tree_backing=%d", c.name, depth, bt, rep, coded, fallback, wall, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, 4*(cap(enc.bt282Head)+cap(enc.bt282Left)+cap(enc.bt282Right)))
					}
				}
			}
			backlogLZRC282BT = false
		})
	}
}
