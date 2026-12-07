package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"
)

func keys602(n int) [][32]byte {
	ret := make([][32]byte, n)
	for i := range ret {
		var head [8]byte
		binary.LittleEndian.PutUint64(head[:], uint64(i))
		ret[i] = sha256.Sum256(head[:])
	}
	return ret
}
func TestMA602Exact(t *testing.T) {
	k := keys602(32768)
	checks := 0
	for _, base := range []int{0, 7, 8, 9, 255, 256, 257, 4096, 8192, 16384} {
		tab := newDigestTable(base)
		m := map[[32]byte]int64{}
		for i := range base + 129 {
			tab.put(k[i], int64(i))
			m[k[i]] = int64(i)
		}
		for j := range 3072 {
			i := (j * 103) % (base + 178)
			if j&1 == 0 {
				tab.put(k[i], int64(j))
				m[k[i]] = int64(j)
			} else {
				at, insert := tab.add(k[i], int64(j))
				v, ok := m[k[i]]
				if insert == ok || at < 0 || tab.keys[at] != k[i] {
					t.Fatal("wrong exact add")
				}
				if !ok {
					m[k[i]] = int64(j)
					v = int64(j)
				}
				if tab.lens[at] != v {
					t.Fatal("wrong duplicate length")
				}
			}
		}
		if len(m) != tab.len() {
			t.Fatal("wrong unique count")
		}
		for id, v := range m {
			j := tab.find(id)
			if j < 0 || v != tab.lens[j] {
				t.Fatal("wrong exact digest or length")
			}
			checks++
		}
		if tab.has(k[len(k)-1]) {
			t.Fatal("absent key returned as present")
		}
	}
	t.Logf("MA602 exact=%d", checks)
}

var ma602keep *digestTable
var ma602sum int

func BenchmarkMA602Growth(b *testing.B) {
	digestSeed = 6020
	all := keys602(65536 + 33)
	for _, n := range []int{256, 4096, 65536} {
		for _, m := range []string{"full-duplicate", "full-insert", "steady-query"} {
			b.Run(fmt.Sprintf("%d/%s", n, m), func(b *testing.B) {
				b.ReportAllocs()
				h := newDigestTable(n)
				for i := range n {
					h.put(all[i], int64(i))
				}
				for j := 0; b.Loop(); j++ {
					if m == "steady-query" {
						_, _ = h.add(all[j%n], int64(j))
						ma602sum = h.find(all[(j*103)%n])
						continue
					}
					x := newDigestTable(n)
					for i := range n {
						x.put(all[i], int64(i))
					}
					for i := range 32 {
						at := i * 37 % n
						if m == "full-insert" {
							at = n + i
						}
						x.put(all[at], int64(i))
					}
					ma602keep = x
				}
			})
		}
	}
}
