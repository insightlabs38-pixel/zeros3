package main

import (
	"bytes"
	"crypto/sha256"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogLitPrefix461Exact(t *testing.T) {
	r := rand.New(rand.NewSource(461))
	e := newLZRCEncoder()
	for trial := 0; trial < 3; trial++ {
		for i := range e.p.lit {
			e.p.lit[i] = uint16(1 + r.Intn((1<<rcProbBits)-1))
		}
		for ctx := 0; ctx < 8; ctx++ {
			for cur := 0; cur < 256; cur++ {
				prev, c := byte(ctx<<5), byte(cur)
				plain := e.litPrice(0, prev, c, 0)
				for match := 0; match < 256; match++ {
					m := byte(match)
					want := e.litPrice(7, prev, c, m)
					if got := e.litCorrection461(prev, c, m, plain); got != want {
						t.Fatal("exact price", trial, ctx, cur, match, got, want)
					}
				}
			}
		}
	}
}
func TestBacklogLitPrefix461Actual(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	wheels, e := filepath.Glob(filepath.Join(root, "reference51", "holdout", "*", "*.whl"))
	if e != nil || len(wheels) < 2 {
		t.Fatal(e)
	}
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
					for j := 0; j < 3; j++ {
						mode := (j + rep) % 3
						backlogLit461Mode = mode
						backlogLit461Measure = rep == 4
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
						t.Logf("dict=%t mode=%d rep=%d wall=%s alloc=%d bytes=%d fallback=%d normal_price_hit=%d normal_price_miss=%d corrected_bits=%d", useDict, mode, rep, wall, z.TotalAlloc-a.TotalAlloc, coded, fall, enc.lit461Hit, enc.lit461Miss, enc.lit461Bits)
					}
				}
			}
		})
	}
	backlogLit461Mode = 0
	backlogLit461Measure = false
}
