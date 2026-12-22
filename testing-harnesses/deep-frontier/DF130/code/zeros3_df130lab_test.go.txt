//go:build df130lab

package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"sync"
	"testing"
)

// BenchmarkDF130Put: ingest+commit below HTTP, concurrently, for profiles.
func BenchmarkDF130Put(b *testing.B) {
	for _, c := range []struct{ kib, cl int }{{1024, 4}, {4096, 4}, {16384, 2}} {
		b.Run(fmt.Sprintf("%dKiB/c%d", c.kib, c.cl), func(b *testing.B) {
			s, err := OpenStore(b.TempDir())
			if err != nil {
				b.Fatal(err)
			}
			defer s.Close()
			s.CreateBucket("b")
			r := rand.New(rand.NewPCG(1, 2))
			bs := make([][]byte, 64<<20/(c.kib<<10))
			for i := range bs {
				bs[i] = make([]byte, c.kib<<10)
				for j := 0; j < len(bs[i]); j += 8 {
					v := r.Uint64()
					for k := range 8 {
						bs[i][j+k] = byte(v >> (8 * k))
					}
				}
			}
			b.SetBytes(int64(c.kib) << 10)
			b.ResetTimer()
			var wg sync.WaitGroup
			ch := make(chan int)
			for range c.cl {
				wg.Go(func() {
					for i := range ch {
						d := bytes.Clone(bs[i%len(bs)])
						for k := 0; k < len(d); k += 8192 { // new content per op
							d[k] ^= byte(i/len(bs) + 1)
							d[k+1] ^= byte((i / len(bs)) >> 8)
						}
						ing, err := s.ingestStream(bytes.NewReader(d), true, ingestOptions{size: int64(len(d)), overlapFlush: true})
						if err == nil {
							_, err = s.commitIngested("b", fmt.Sprint(i), ing, "x", nil, putCondition{})
						}
						if err != nil {
							panic(err)
						}
					}
				})
			}
			for i := range b.N {
				ch <- i
			}
			close(ch)
			wg.Wait()
		})
	}
}
