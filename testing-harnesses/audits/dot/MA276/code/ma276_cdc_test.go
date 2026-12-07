package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"testing"
	"time"
)

func scan276(d []byte, i, end int, h, mask uint64, mode int) (int, uint64) {
	for ; i+4 <= end; i += 4 {
		b := d[i : i+4 : i+4]
		a, g, c, e := gearTable[b[0]], gearTable[b[1]], gearTable[b[2]], gearTable[b[3]]
		var h0, h1, h2, h3 uint64
		h0 = (h << 1) + a
		if mode&1 != 0 {
			pair := (a << 1) + g
			h1 = (h << 2) + pair
			h2 = (h1 << 1) + c
			h3 = (h << 4) + (pair << 2) + (c << 1) + e
		} else {
			h1 = (h0 << 1) + g
			h2 = (h1 << 1) + c
			h3 = (h2 << 1) + e
		}
		if mode&2 == 0 || (((h0&mask)-1)|((h1&mask)-1)|((h2&mask)-1)|((h3&mask)-1))>>63 != 0 {
			if h0&mask == 0 {
				return i, h0
			}
			if h1&mask == 0 {
				return i + 1, h1
			}
			if h2&mask == 0 {
				return i + 2, h2
			}
			if h3&mask == 0 {
				return i + 3, h3
			}
		}
		h = h3
	}
	for ; i < end; i++ {
		h = (h << 1) + gearTable[d[i]]
		if h&mask == 0 {
			return i, h
		}
	}
	return -(end + 1), h
}
func TestMA276FrozenGearScanPanel(t *testing.T) {
	src, e := os.ReadFile("zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	r := rand.New(rand.NewPCG(3281, 1723))
	gate := [4]uint64{cdcMaskS, cdcMaskL, 0, 65535}
	random := make([]byte, 512<<10)
	for i := range random {
		random[i] = byte(r.Uint32())
	}
	decks := [][]byte{random, make([]byte, len(random)), src[:512<<10], make([]byte, len(random))}
	for i := range decks[3] {
		decks[3][i] = byte(i%17 + i/127%3)
	}
	for n := range 100000 {
		b := decks[(n/4)%len(decks)]
		lo := r.IntN(len(b) - 1024)
		end := lo + r.IntN(1024)
		hash := r.Uint64()
		mask := gate[n%len(gate)]
		a, z := cdcScanStock276(b, lo, end, hash, mask)
		y, w := cdcScan(b, lo, end, hash, mask)
		if y != a || w != z {
			t.Fatal("selected engine differs", n, y, w, a, z)
		}
		for k := 1; k <= 3; k++ {
			q, s := scan276(b, lo, end, hash, mask, k)
			if q != a || s != z {
				t.Fatal(n, lo, end, k, a, z, q, s)
			}
		}
	}
	for family, b := range decks {
		for _, size := range []int{4096, 65536, 262144} {
			for _, mask := range gate[:2] {
				at := make([]int, 64)
				for i := range at {
					at[i] = r.IntN(len(b) - size + 1)
				}
				var stock int64
				for rep := range 7 {
					for j := range 5 {
						a := (rep + j) % 5
						var sig int64
						start := time.Now()
						for _, i := range at {
							if a == 0 || a == 4 {
								p, h := cdcScanStock276(b, i, i+size, 0, mask)
								sig += int64(p) ^ int64(h)
							} else if a == 1 {
								p, h := cdcScan(b, i, i+size, 0, mask)
								sig += int64(p) ^ int64(h)
							} else {
								p, h := scan276(b, i, i+size, 0, mask, a)
								sig += int64(p) ^ int64(h)
							}
						}
						ns := time.Since(start).Nanoseconds()
						if a == 0 {
							stock = sig
						}
						fmt.Printf("MA276 %d %d %d %d %d %d %d\n", family, size, mask, rep, a, ns, sig)
					}
				}
				runtime.KeepAlive(stock)
			}
		}
	}
}
