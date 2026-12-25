package main

import (
	"bytes"
	"crypto/sha256"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogChain463Exact(t *testing.T) {
	rng := rand.New(rand.NewPCG(463, 151))
	defer func() { backlogChain463Mode = false }()
	for i := 0; i < 32; i++ {
		b := make([]byte, 128+rng.IntN(8192))
		period := 1 + rng.IntN(128)
		for j := range b {
			if i%3 == 0 && j >= period {
				b[j] = b[j%period]
			} else if i%3 == 1 {
				b[j] = byte(rng.Uint32() & 15)
			} else {
				b[j] = byte(rng.Uint32())
			}
		}
		for _, dictN := range []int{0, 127, 256} {
			d := bytes.Repeat([]byte{1, 2, 3, 4, 5, 6, 7, 8, 9}, dictN/9+1)[:dictN]
			backlogChain463Mode = false
			x := newLZRCEncoder()
			x.setDict(d, nil)
			backlogChain463Mode = true
			y := newLZRCEncoder()
			y.setDict(d, nil)
			for rep := 0; rep < 3; rep++ {
				backlogChain463Mode = false
				a, ok := x.encodeBlock(nil, b, len(b)-1)
				backlogChain463Mode = true
				c, q := y.encodeBlock(nil, b, len(b)-1)
				if ok != q || !bytes.Equal(a, c) {
					t.Fatal("exact stream and reuse", i, dictN, rep, ok, q)
				}
			}
		}
	}
}
func TestBacklogChain463Actual(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	wheels, e := filepath.Glob(filepath.Join(root, "reference51", "holdout", "*", "*.whl"))
	if e != nil || len(wheels) < 2 {
		t.Fatal(e)
	}
	defer func() { backlogChain463Mode = false }()
	for _, c := range []struct{ name, file string }{
		{"CLDR", filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat")},
		{"Go", filepath.Join(root, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt")},
		{"scientific", filepath.Join(root, "arrays108/fixtures/ersst-sst-hold-4-180.bin")},
		{"wheel", wheels[len(wheels)-1]},
	} {
		t.Run(c.name, func(t *testing.T) {
			raw, err := os.ReadFile(c.file)
			if err != nil || len(raw) < 96<<10 {
				t.Fatal(err, len(raw))
			}
			t.Logf("fixture=%s bytes=%d sha=%x", c.name, len(raw), sha256.Sum256(raw))
			dict := raw[:32<<10]
			var blocks [][]byte
			for i := 0; i < 4; i++ {
				off := (32 << 10) + i*(len(raw)-(96<<10))/3
				blocks = append(blocks, raw[off:off+(64<<10)])
			}
			for _, useDict := range []bool{false, true} {
				type output struct {
					b  []byte
					ok bool
				}
				var expected []output
				for rep := 0; rep < 5; rep++ {
					for j := 0; j < 2; j++ {
						mode := (j+rep)%2 == 1
						backlogChain463Mode = mode
						enc := newLZRCEncoder()
						if useDict {
							enc.setDict(dict, nil)
						}
						runtime.GC()
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						var actual []output
						var coded, fall int
						for _, b := range blocks {
							wire, ok := enc.encodeBlock(nil, b, len(b)-1)
							actual = append(actual, output{bytes.Clone(wire), ok})
							if ok {
								coded += len(wire)
							} else {
								fall++
								coded += len(b)
							}
						}
						wall := time.Since(at)
						runtime.ReadMemStats(&z)
						if expected == nil {
							expected = actual
						}
						for i, x := range actual {
							if x.ok != expected[i].ok || !bytes.Equal(x.b, expected[i].b) {
								t.Fatal("exact stream", mode, rep, i)
							}
							if x.ok {
								d := 0
								if useDict {
									d = len(dict)
								}
								got := make([]byte, d+len(blocks[i]))
								if useDict {
									copy(got, dict)
								}
								var m lzrcModel
								m.reset()
								if err = lzrcDecode(got, d, x.b, &m); err != nil || !bytes.Equal(got[d:], blocks[i]) {
									t.Fatal("exact decode", err)
								}
							}
						}
						t.Logf("dict=%t packed=%t rep=%d wall=%s alloc=%d bytes=%d fallback=%d retained_chain=%d", useDict, mode, rep, wall, z.TotalAlloc-a.TotalAlloc, coded, fall, cap(enc.chain)*4+cap(enc.chain463)*8)
					}
				}
			}
		})
	}
}
