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

func TestMA316DistanceMinimum(t *testing.T) {
	defer func() { ma316MinFar = 0 }()
	r := rand.New(rand.NewSource(316))
	read := func(path string, off int) []byte {
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		return b[off:min(len(b), off+(64<<10))]
	}
	random := make([]byte, 64<<10)
	_, _ = r.Read(random)
	base := read(filepath.Join(runtime.GOROOT(), "src", "runtime", "proc.go"), 0)
	mixed := bytes.Clone(random)
	for i := 0; i < len(mixed); i += 673 {
		copy(mixed[i:], base[i:i+min(len(mixed)-i, 274)])
	}
	tool := filepath.Join(runtime.GOROOT(), "bin", "go")
	corpus := [][]byte{
		random, base, bytes.Repeat([]byte("archive index storage range metadata catalog\n"), 1300),
		read("testdata/p7/pa_lz4_raw.parquet", 0), read("testdata/p7/rocksdb_lz4_small.sst", 0),
		mixed, read(tool, 64<<10), read(tool, 1<<20), read("zeros3.go", 900<<10),
	}
	arms := []int{0, 1, 0, 2}
	for f, data := range corpus {
		for prime := 0; prime < 2; prime++ {
			e := newLZRCEncoder()
			var dict []byte
			if prime == 1 {
				dict = base[len(base)-32768:]
			}
			e.setDict(dict, nil)
			body := make([]byte, len(dict)+len(data))
			copy(body, dict)
			limit := len(data) + len(data)/4 + 128
			var stock []byte
			for round := 0; round < 5; round++ {
				for k := 0; k < 4; k++ {
					arm := (k + round) % 4
					ma316MinFar = arms[arm]
					ts := time.Now()
					got, ok := e.encodeBlock(nil, data, limit)
					enc := time.Since(ts).Nanoseconds()
					if !ok {
						t.Fatal(f, prime, arm)
					}
					if arm == 0 && stock == nil {
						stock = bytes.Clone(got)
					}
					if arm == 2 && stock != nil && !bytes.Equal(stock, got) {
						t.Fatal("A/A bytes differ", f, prime)
					}
					var m lzrcModel
					ts = time.Now()
					for j := 0; j < 9; j++ {
						m.reset()
						if err := lzrcDecode(body, len(dict), got, &m); err != nil {
							t.Fatal(f, prime, arm, err)
						}
					}
					dec := time.Since(ts).Nanoseconds() / 9
					if !bytes.Equal(body[len(dict):], data) {
						t.Fatal("native recovery differs", f, prime, arm)
					}
					fmt.Printf("MA316 %d %d %d %d %d %d %d %x\n", f, prime, round, arm, len(got), enc, dec, sha256.Sum256(got))
				}
			}
		}
	}
}
