package main

import (
	"encoding/binary"
	"reflect"
	"testing"
)

func TestMA3648ExactRetireSides(t *testing.T) {
	digest := func(i int) (sha [32]byte) { binary.LittleEndian.PutUint64(sha[:], uint64(i)); return }
	for _, n := range []int{0, 1, 4, 1024} {
		kept := make([]*historyVersionEntry, n)
		for i := range kept {
			kept[i] = &historyVersionEntry{manifestSHA256: digest(i + 1)}
		}
		for _, current := range []*objectEntry{nil, {manifestSHA256: digest(10020)}} {
			for _, gone := range [][][32]byte{
				nil, {digest(0)}, {digest(1)}, {digest(10020)}, {digest(10010)},
				{digest(0), digest(10020), digest(10021), digest(10021), digest(1), digest(n + 1)},
			} {
				orig := append([][32]byte(nil), gone...)
				expected := append([][32]byte(nil), gone...)[:0]
				for _, id := range orig {
					if id == ([32]byte{}) {
						expected = append(expected, id)
						continue
					}
					protected := current != nil && current.manifestSHA256 == id
					for _, h := range kept {
						if id == h.manifestSHA256 {
							protected = true
						}
					}
					if !protected {
						expected = append(expected, id)
					}
				}
				got := historyRetiringDigests(kept, gone, current)
				if !reflect.DeepEqual(got, expected) {
					t.Fatal("changed digest, duplicate ordering or current protection")
				}
			}
		}
	}
	t.Log("MA3648 exact: singleton/smaller/dense sides preserve current, duplicates and zero sentinel")
}
