package main

import (
	"bytes"
	"crypto/sha256"
	"math/bits"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"unsafe"
)

func TestBacklogMatchedLit450Equivalence(t *testing.T) {
	r := rand.New(rand.NewSource(450))
	e := newLZRCEncoder()
	for trial := 0; trial < 3; trial++ {
		for i := range e.p.lit {
			e.p.lit[i] = uint16(1 + r.Intn((1<<rcProbBits)-1))
		}
		for ctx := 0; ctx < 8; ctx++ {
			for c := 0; c < 256; c++ {
				var first [9]uint32
				var seen [9]bool
				for m := 0; m < 256; m++ {
					k := bits.LeadingZeros8(byte(c ^ m))
					p := e.litPrice(7, byte(ctx<<5), byte(c), byte(m))
					if seen[k] && first[k] != p {
						t.Fatal("prefix equivalence", trial, ctx, c, m, k)
					}
					seen[k] = true
					first[k] = p
				}
			}
		}
	}
	// Simulate the exact native parse generation wrap logic.
	e.litGen = ^uint32(0)
	e.matched450 = make([]backlogMatched450Entry, 1024)
	e.matched450[0] = backlogMatched450Entry{tag: 1 << 32, price: 99999}
	e.win = append(make([]byte, 16), make([]byte, 8)...)
	e.opts = make([]lzrcOpt, lzrcSegment+lzrcMaxMatch+1)
	// Native encode path exercises wrap and model reset.
	e.win = nil
	backlogMatched450Mode = 1
	data := bytes.Repeat([]byte("abcde"), 300)
	out, ok := e.encodeBlock(nil, data, len(data))
	if !ok {
		t.Fatal("wrap codec")
	}
	dst := make([]byte, len(data))
	var m lzrcModel
	m.reset()
	if err := lzrcDecode(dst, 0, out, &m); err != nil || !bytes.Equal(dst, data) {
		t.Fatal("wrap decode", err)
	}
	backlogMatched450Mode = 0
}
func TestBacklogMatchedLit450Actual(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	wheels, err := filepath.Glob(filepath.Join(root, "reference51", "holdout", "*", "*.whl"))
	if err != nil || len(wheels) == 0 {
		t.Fatal("wheel", err)
	}
	families := []struct{ name, file string }{
		{"real-json", filepath.Join(root, "ingest84", "corpus", "real-cldr-crd-concat")},
		{"real-source", filepath.Join(root, "wholetrace47", "corpus", "6a8f18084021014b79f5b379c56c77554baa746e.go.txt")},
		{"scientific", filepath.Join(root, "arrays108", "fixtures", "ersst-sst-hold-4-180.bin")},
		{"compressed-wheel", wheels[0]},
	}
	for _, f := range families {
		t.Run(f.name, func(t *testing.T) {
			raw, err := os.ReadFile(f.file)
			if err != nil || len(raw) < 96<<10 {
				t.Fatal("fixture", err, len(raw))
			}
			t.Logf("fixture=%s len=%d SHA256=%x", f.name, len(raw), sha256.Sum256(raw))
			dict := raw[:32<<10]
			var data [][]byte
			for i := 0; i < 4; i++ {
				o := (32 << 10) + i*(len(raw)-(96<<10))/3
				data = append(data, raw[o:o+(64<<10)])
			}
			for _, useDict := range []bool{false, true} {
				type output struct {
					bytes []byte
					ok    bool
				}
				var expected []output
				for rep := 0; rep < 5; rep++ {
					modes := []int{0, 1}
					if rep%2 == 1 {
						modes = []int{1, 0}
					}
					if rep == 4 {
						modes = []int{2}
					}
					for _, mode := range modes {
						backlogMatched450Mode = mode
						e := newLZRCEncoder()
						if useDict {
							e.setDict(dict, nil)
						}
						runtime.GC()
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						var outputs []output
						var coded, fallback int
						for _, b := range data {
							out, ok := e.encodeBlock(nil, b, len(b)-1)
							outputs = append(outputs, output{append([]byte(nil), out...), ok})
							if ok {
								coded += len(out)
							} else {
								fallback++
								coded += len(b)
							}
						}
						elapsed := time.Since(start)
						runtime.ReadMemStats(&z)
						if expected == nil {
							expected = outputs
						}
						for i, x := range outputs {
							if x.ok != expected[i].ok || !bytes.Equal(x.bytes, expected[i].bytes) {
								t.Fatal("different native code bytes", mode, i)
							}
							if x.ok {
								base := 0
								if useDict {
									base = len(dict)
								}
								dst := make([]byte, base+len(data[i]))
								if useDict {
									copy(dst, dict)
								}
								var m lzrcModel
								m.reset()
								if err = lzrcDecode(dst, base, x.bytes, &m); err != nil || !bytes.Equal(dst[base:], data[i]) {
									t.Fatal("decode", err)
								}
							}
						}
						t.Logf("dict=%t rep=%d mode=%d wall=%s alloc=%d bytes=%d fallback=%d cache=%d hits=%d misses=%d", useDict, rep, mode, elapsed, z.TotalAlloc-a.TotalAlloc, coded, fallback, len(e.matched450)*int(unsafe.Sizeof(backlogMatched450Entry{})), e.matched450Hits, e.matched450Misses)
					}
				}
			}
		})
	}
	backlogMatched450Mode = 0
}
