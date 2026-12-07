package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"testing"
)

func ma345Digest(i int) [32]byte {
	return sha256.Sum256(binary.AppendUvarint(nil, uint64(i)))
}

func TestMA345DigestExact(t *testing.T) {
	for _, estimate := range []int{0, 7, 8, 32, 4096} {
		tab := newDigestTable(estimate)
		where := map[[32]byte]int{}
		var ordered [][32]byte
		var length []int64
		r := rand.New(rand.NewPCG(33, uint64(estimate)))
		for i := 0; i < 16384; i++ {
			k := ma345Digest(r.IntN(2048))
			v := int64(i) - 9
			pos, existed := where[k]
			if !existed {
				pos = len(ordered)
				where[k] = pos
				ordered = append(ordered, k)
				length = append(length, v)
			}
			if i%2 == 0 {
				tab.put(k, v)
				length[pos] = v
			} else {
				actual, fresh := tab.add(k, v)
				if pos != actual || fresh == existed {
					t.Fatal(i, pos, actual, fresh, existed)
				}
			}
			if tab.find(k) != pos || tab.len() != len(ordered) || !tab.has(k) || tab.lens[pos] != length[pos] {
				t.Fatal("oracle mismatch", i, pos)
			}
		}
		for i, k := range ordered {
			if tab.keys[i] != k || tab.lens[i] != length[i] {
				t.Fatal("ordering", i)
			}
		}
		if tab.find(ma345Digest(90000)) != -1 {
			t.Fatal("out-of-set lookup")
		}
	}
}

func BenchmarkMA345DigestBoundary(b *testing.B) {
	for _, n := range []int{1024, 4096, 65536} {
		old := make([][32]byte, n)
		newer := make([][32]byte, n)
		for i := range old {
			old[i] = ma345Digest(i)
			newer[i] = ma345Digest(i + n)
		}
		for _, scale := range []int{1, 2} {
			for _, pattern := range []string{"duplicates", "growth", "mixed"} {
				b.Run(fmt.Sprintf("%d/%d/%s", n, scale, pattern), func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						tab := newDigestTable(n * scale)
						for i, k := range old {
							tab.put(k, int64(i))
						}
						for i, k := range old {
							if pattern == "growth" || pattern == "mixed" && i%16 == 0 {
								k = newer[i]
							}
							if i%2 == 0 {
								tab.put(k, int64(i+1))
							} else {
								tab.add(k, int64(i+1))
							}
						}
						if tab.len() < n {
							b.Fatal("missing")
						}
					}
				})
			}
		}
	}
}
