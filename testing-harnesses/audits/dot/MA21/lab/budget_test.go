package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"strconv"
	"testing"
)

func BenchmarkMA21Budget(b *testing.B) {
	// 1 MiB is the minimum nonzero environment override, 8 MiB is a low
	// constrained deployment control, 32 MiB is the stock default.
	for _, mib := range []int64{1, 8, 32} {
		for _, size := range []int{48 << 10, 64 << 10, 128 << 10, 256 << 10} {
			b.Run(fmt.Sprintf("%dMiB/%dKiB", mib, size>>10), func(b *testing.B) {
				c := newChunkCache(mib << 20)
				p := bytes.Repeat([]byte{1}, size)
				var keys [1024][32]byte
				for i := range keys {
					keys[i] = sha256.Sum256([]byte(strconv.Itoa(i)))
				}
				i := 0
				epoch := c.epoch.Load()
				b.ReportAllocs()
				for b.Loop() {
					k := &keys[i&1023]
					c.repeat(k)
					c.offer(k, p, epoch)
					i++
				}
			})
		}
	}
}
