package resume

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

var escapeSHA81 [32]byte

func BenchmarkLR81HashPages(b *testing.B) {
	for _, n := range []int{128 << 10, 2 << 20, 8 << 20} {
		data := make([]byte, n)
		for i := range data {
			data[i] = byte((i*19 + i/823) % 251)
		}
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.SetBytes(int64(n))
			b.ReportAllocs()
			for range b.N {
				var a [32]byte
				for off := 0; off < n; off += page81 {
					h := sha256.Sum256(data[off : off+page81])
					for j := range h {
						a[j] ^= h[j]
					}
				}
				escapeSHA81 = a
			}
		})
	}
}
