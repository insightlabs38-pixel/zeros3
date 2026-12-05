package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"testing"
)

var ma63Decoded []byte

func BenchmarkMA63CacheRead(b *testing.B) {
	for _, sz := range []int{64, 4096, 65536, 1048576} {
		for _, kind := range []string{"compressible", "mixed"} {
			b.Run(fmt.Sprintf("%s/%d", kind, sz), func(b *testing.B) {
				c := ma63Cache(b, 1<<29)
				var keys [7][32]byte
				r := rand.New(rand.NewSource(int64(sz)))
				for i := range keys {
					keys[i] = sha256.Sum256([]byte(fmt.Sprint(i)))
					raw := make([]byte, sz)
					if kind == "mixed" {
						r.Read(raw)
					}
					for j := 0; j < len(raw)/2; j++ {
						raw[j] = byte(i + j%67)
					}
					c.put('D', keys[i], raw)
					if got := c.get('D', keys[i]); !bytes.Equal(got, raw) {
						b.Fatal("read benchmark fixture setup failed", i, len(got))
					}
				}
				c.used = map[string]bool{}
				x := 0
				b.ReportAllocs()
				for b.Loop() {
					ma63Decoded = c.get('D', keys[x%len(keys)])
					if len(ma63Decoded) != sz {
						b.Fatal("unexpected read size", len(ma63Decoded), sz)
					}
					x++
				}
			})
		}
	}
}
