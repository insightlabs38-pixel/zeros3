//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

const lr5Block = 64 << 10

// All training and holdout choices are fixed in FROZEN.md.
func lr5Inputs(b testing.TB, split string) []struct {
	name string
	data []byte
} {
	var out []struct {
		name string
		data []byte
	}
	add := func(n string, data []byte) {
		if len(data) > 384<<10 {
			data = data[:384<<10]
		}
		out = append(out, struct {
			name string
			data []byte
		}{n, data})
	}
	var names []string
	if split == "dev" {
		names = []string{"zeros3.go", "testdata.dev.c"}
	} else {
		names = []string{"net.http.server.go", "go.tool.elf", "tz.zoneinfo.zip", "fixed.sst"}
	}
	for _, n := range names {
		p := filepath.Join(os.Getenv("LR5_CORPUS"), n)
		f, err := os.Open(p)
		if err != nil {
			b.Fatal(err)
		}
		buf := make([]byte, 384<<10)
		off := int64(0)
		if n == "go.tool.elf" {
			off = 1 << 20
		}
		k, err := f.ReadAt(buf, off)
		f.Close()
		if err != nil && k == 0 {
			b.Fatal(err)
		}
		add(n, buf[:k])
	}
	if split == "dev" {
		r := rand.New(rand.NewPCG(59, 83))
		x := make([]byte, 384<<10)
		for i := range x {
			x[i] = byte(r.Uint32())
		}
		add("random", bytes.Clone(x))
		// Stress a common prefix with many unrelated continuations.
		copy(x, bytes.Repeat([]byte("abcd"), len(x)/4))
		for i := 4; i < len(x); i += 8 {
			x[i] = byte(i >> 11)
			x[i+1] = byte(i >> 7)
			x[i+2] = byte(i >> 3)
			x[i+3] = byte(r.Uint32())
		}
		add("same-prefix-stress", x)
	}
	return out
}

func lr5FrameRows(x []byte, preceding bool) [][]byte {
	var out [][]byte
	if preceding {
		x = x[min(len(x), lr5Block):]
	}
	for i := 0; i < len(x); i += lr5Block {
		out = append(out, x[i:min(i+lr5Block, len(x))])
	}
	return out
}

func TestLR5NativeMatchMatrix(t *testing.T) {
	for _, split := range []string{"dev", "holdout"} {
		for _, f := range lr5Inputs(t, split) {
			for _, preceding := range []bool{false, true} {
				if preceding && len(f.data) <= lr5Block {
					continue
				}
				var dict []byte
				if preceding {
					dict = f.data[:lr5Block]
				}
				e := newLZRCEncoder()
				e.setDict(dict, nil)
				rows := lr5FrameRows(f.data, preceding)
				var total, packed, raw int
				h := sha256.New()
				for _, row := range rows {
					enc, ok := e.encodeBlock(nil, row, len(row)*2+64)
					if !ok {
						t.Fatalf("expanded beyond receipt envelope: %s", f.name)
					}
					w := make([]byte, len(dict)+len(row))
					copy(w, dict)
					var model lzrcModel
					model.reset()
					if err := lzrcDecode(w, len(dict), enc, &model); err != nil || !bytes.Equal(w[len(dict):], row) {
						t.Fatalf("exactness %s: %v", f.name, err)
					}
					total += len(row)
					packed += min(len(enc), len(row)) + 16
					if len(enc) >= len(row) {
						raw++
					}
					h.Write(enc)
				}
				t.Logf("SIZE %s %s dict=%t logical=%d frame_bytes=%d raw=%d compressed_sha=%x source_sha=%x", split, f.name, preceding, total, packed, raw, h.Sum(nil), sha256.Sum256(f.data))
			}
		}
	}
}

func BenchmarkLR5NativeMatch(b *testing.B) {
	for _, split := range []string{"dev", "holdout"} {
		for _, f := range lr5Inputs(b, split) {
			for _, preceding := range []bool{false, true} {
				if preceding && len(f.data) <= lr5Block {
					continue
				}
				b.Run(fmt.Sprintf("%s/%s/dict-%t", split, f.name, preceding), func(b *testing.B) {
					var dict []byte
					if preceding {
						dict = f.data[:lr5Block]
					}
					e := newLZRCEncoder()
					e.setDict(dict, nil)
					rows := lr5FrameRows(f.data, preceding)
					var out []byte
					b.ReportAllocs()
					b.ResetTimer()
					for i := range b.N {
						var ok bool
						row := rows[i%len(rows)]
						out, ok = e.encodeBlock(out[:0], row, len(row)*2+64)
						if !ok {
							b.Fatal("length envelope")
						}
					}
				})
			}
		}
	}
}
