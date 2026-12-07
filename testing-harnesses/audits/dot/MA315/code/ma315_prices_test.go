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

func TestMA315PriceEdges(t *testing.T) {
	read := func(path string) []byte {
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		return b[:min(len(b), 64<<10)]
	}
	r := rand.New(rand.NewSource(315))
	random := make([]byte, 64<<10)
	_, _ = r.Read(random)
	source := read(filepath.Join(runtime.GOROOT(), "src", "runtime", "proc.go"))
	mixed := bytes.Clone(random)
	for i := 0; i < len(mixed); i += 421 {
		copy(mixed[i:], source[i:i+min(120, len(mixed)-i)])
	}
	files := [][]byte{random, source, bytes.Repeat([]byte("text body repeated in archive value\n"), 1700), read("testdata/p7/pa_lz4_raw.parquet"), read("testdata/p7/rocksdb_lz4_small.sst"), mixed, read(filepath.Join(runtime.GOROOT(), "bin", "go"))}
	for mode, data := range files {
		for primed := 0; primed < 2; primed++ {
			var dict []byte
			if primed == 1 {
				dict = source[:min(len(source), 32<<10)]
			}
			e := newLZRCEncoder()
			e.setDict(dict, nil)
			limit := len(data)*2 + 256
			want, ok := e.ma315EncodeStock(nil, data, limit)
			if !ok {
				t.Fatal(mode, primed)
			}
			ma315All, ma315Used = 0, 0
			v, ok := e.ma315EncodeCount(nil, data, limit)
			if !ok || !bytes.Equal(v, want) {
				t.Fatal("counter changes stream", mode, primed)
			}
			fmt.Printf("MA315C %d %d %d %d %d %x\n", mode, primed, ma315All, ma315Used, len(want), sha256.Sum256(want))
			w := make([]byte, len(dict)+len(data))
			copy(w, dict)
			var m lzrcModel
			m.reset()
			if e := lzrcDecode(w, len(dict), want, &m); e != nil || !bytes.Equal(w[len(dict):], data) {
				t.Fatal(mode, primed, e)
			}
			f := []func([]byte, []byte, int) ([]byte, bool){e.ma315EncodeStock, e.encodeBlock, e.ma315EncodeStock, e.ma315EncodeNarrow}
			for _, ceiling := range []int{1, len(want) / 2, len(want), len(want) + 4} {
				for _, g := range f {
					a, sa := e.ma315EncodeStock(nil, data, ceiling)
					b, sb := g(nil, data, ceiling)
					if sa != sb || !bytes.Equal(a, b) {
						t.Fatal(mode, primed, ceiling)
					}
				}
			}
			for round := 0; round < 5; round++ {
				for i := 0; i < 4; i++ {
					arm := (round + i) % 4
					var got []byte
					at := time.Now()
					for j := 0; j < 2; j++ {
						got, ok = f[arm](got[:0], data, limit)
						if !ok {
							t.Fatal(mode)
						}
					}
					ns := time.Since(at).Nanoseconds()
					if !bytes.Equal(got, want) {
						t.Fatal(mode, primed, round, arm, "encoded bytes differ")
					}
					fmt.Printf("MA315 %d %d %d %d %d\n", mode, primed, round, arm, ns)
				}
			}
		}
	}
}
