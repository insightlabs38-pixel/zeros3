package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"math/rand"
	"testing"
)

func TestLR68IntegratedGate(t *testing.T) {
	r := rand.New(rand.NewSource(6868))
	for _, n := range []int{0, 1, 511, 512, 818, 8192, 65536} {
		for _, width := range []int{0, 2, 4, 8, 24, 31, 32} {
			ids := make([]repIXIdentity, n)
			for i := range ids {
				var in [8]byte
				binary.LittleEndian.PutUint64(in[:], uint64(i))
				ids[i] = sha256.Sum256(in[:])
				clear(ids[i][:width])
			}
			for k := 1; k <= 4; k++ {
				a, b := repIXNewPrefixIndex(ids, k), repIXNewPrefixIndex(ids, k)
				want := n >= 512
				for _, w := range a.widths {
					want = want && w <= 4
				}
				if b.compactCLR() != want || a.Len() != b.Len() {
					t.Fatal(n, width, k, "gate")
				}
				if want && (b.ids != nil || len(b.clrWords.keys) != n) {
					t.Fatal("full keys were retained")
				}
				for i := 0; i < min(n, 1024); i++ {
					old, e := a.Put(nil, uint32(i))
					new, f := b.Put(nil, uint32(i))
					if !bytes.Equal(old, new) || (e == nil) != (f == nil) {
						t.Fatal(n, width, k, "Put", i)
					}
					var buf [40]byte
					r.Read(buf[:])
					for trial := 0; trial < 5; trial++ {
						probe := buf[:trial]
						if e == nil && trial%2 == 1 {
							probe = append(append([]byte(nil), old...), buf[:trial]...)
						}
						x, xr, xe := a.Get(probe)
						y, yr, ye := b.Get(probe)
						if x != y || !bytes.Equal(xr, yr) || (xe == nil) != (ye == nil) || (xe != nil && xe.Error() != ye.Error()) {
							t.Fatal(n, width, k, i, trial, "Get", x, y, xe, ye)
						}
					}
				}
			}
		}
	}
}
