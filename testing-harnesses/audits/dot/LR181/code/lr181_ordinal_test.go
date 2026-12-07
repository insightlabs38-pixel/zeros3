package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash/maphash"
	"math/bits"
	"reflect"
	"testing"
)

const lr181OrdinalMask = uint32((1 << 24) - 1)

func lr181Mark(rows []syncChunkDescriptor, slots []uint32, i int, key uint64, limit int, tagged bool) int {
	tag := uint32(key>>56) << 24
	if !tagged {
		tag = 0
	}
	mask := len(slots) - 1
	pos := int(key) & mask
	for probes := 0; probes < limit; probes++ {
		s := slots[pos]
		if s == 0 {
			slots[pos] = tag | uint32(i+1)
			return 1
		}
		if (s & ^lr181OrdinalMask) == tag && rows[int(s&lr181OrdinalMask)-1].SHA256 == rows[i].SHA256 {
			return 0
		}
		pos = (pos + 1) & mask
	}
	return -1
}

func lr181Unique(rows []syncChunkDescriptor, tagged, lazy bool) ([]syncChunkDescriptor, bool) {
	return lr181UniqueLimit(rows, tagged, lazy, 48)
}

func lr181UniqueLimit(rows []syncChunkDescriptor, tagged, lazy bool, limit int) ([]syncChunkDescriptor, bool) {
	if len(rows) == 0 || len(rows) > 1<<20 {
		return uniqueRelayChunks329(rows), false
	}
	n := 1 << bits.Len(uint((len(rows)*3+1)/2-1)) // at most 2/3 loaded
	slots := make([]uint32, n)
	seed := maphash.MakeSeed()
	var out []syncChunkDescriptor
	for i, r := range rows {
		switch lr181Mark(rows, slots, i, maphash.String(seed, r.SHA256), limit, tagged) {
		case -1:
			return uniqueRelayChunks329(rows), true
		case 0:
			if lazy && out == nil {
				out = append(make([]syncChunkDescriptor, 0, min(len(rows)-1, max(i*2, 8))), rows[:i]...)
			}
		default:
			if !lazy || out != nil {
				out = append(out, r)
			}
		}
	}
	if lazy && out == nil {
		return rows[:len(rows):len(rows)], false
	}
	return out, false
}

func lr181Rows(n int, mode string) []syncChunkDescriptor {
	rows := make([]syncChunkDescriptor, n)
	pool := make([]syncChunkDescriptor, max(1, n))
	for i := range pool {
		d := sha256.Sum256(fmt.Appendf(nil, "ZeroS3 LR181 deterministic digest fixture %d", i))
		pool[i] = syncChunkDescriptor{SHA256: hex.EncodeToString(d[:]), Length: int64(i%41 + 1)}
	}
	for i := range rows {
		j := i
		switch mode {
		case "repeat16":
			j = i % max(1, n/16)
		case "half":
			j = i % max(1, n/2)
		case "one":
			j = 0
		case "late":
			if i == n-1 {
				j = 0
			}
		case "early":
			if i == 1 {
				j = 0
			}
		}
		rows[i] = pool[j]
	}
	return rows
}

func TestLR181OrdinalExact(t *testing.T) {
	for _, n := range []int{0, 1, 7, 16, 32, 65, 255, 256, 1024, 4096, 16384, 131072} {
		for _, mode := range []string{"unique", "repeat16", "half", "one", "late", "early"} {
			rows := lr181Rows(n, mode)
			old := append([]syncChunkDescriptor(nil), rows...)
			want := uniqueRelayChunks329(rows)
			for _, tagged := range []bool{false, true} {
				for _, lazy := range []bool{false, true} {
					got, _ := lr181Unique(rows, tagged, lazy)
					if !reflect.DeepEqual(got, want) || (n > 0 && !reflect.DeepEqual(old, rows)) {
						t.Fatal(n, mode, tagged, lazy, len(want), len(got))
					}
				}
			}
		}
	}
	// The identical 64-bit test hash and same digest prefix can never turn
	// unequal rows into duplicates. The third exact key must hit the bound.
	rows := []syncChunkDescriptor{{SHA256: "prefixA", Length: 1}, {SHA256: "prefixB", Length: 2}, {SHA256: "prefixC", Length: 3}, {SHA256: "prefixB", Length: 100}}
	if got, fallback := lr181UniqueLimit(rows, true, true, 0); !fallback || !reflect.DeepEqual(got, uniqueRelayChunks329(rows)) {
		t.Fatal("bounded fallback changed first occurrence", got, fallback)
	}
	h := uint64(0xff) << 56
	slots := make([]uint32, 8)
	if a, b, c, d := lr181Mark(rows, slots, 0, h, 2, true), lr181Mark(rows, slots, 1, h, 2, true), lr181Mark(rows, slots, 2, h, 2, true), lr181Mark(rows, slots, 3, h, 2, true); a != 1 || b != 1 || c != -1 || d != 0 {
		t.Fatal(a, b, c, d)
	}
}

var lr181Sink []syncChunkDescriptor

func BenchmarkLR181Ordinal(b *testing.B) {
	for _, n := range []int{256, 4096, 16384, 131072, 174762, 174763} {
		for _, mode := range []string{"unique", "half", "repeat16", "one", "late"} {
			rows := lr181Rows(n, mode)
			for _, arm := range []string{"stock", "untagged", "tagged", "tagged-lazy", "stock-repeat"} {
				b.Run(fmt.Sprintf("rows=%d/%s/%s", n, mode, arm), func(b *testing.B) {
					b.ReportAllocs()
					fell := 0
					for range b.N {
						if arm == "stock" || arm == "stock-repeat" {
							lr181Sink = uniqueRelayChunks329(rows)
							continue
						}
						var f bool
						lr181Sink, f = lr181Unique(rows, arm != "untagged", arm == "tagged-lazy")
						if f {
							fell++
						}
					}
					b.ReportMetric(float64(fell)/float64(b.N), "fallback/op")
				})
			}
		}
	}
}
