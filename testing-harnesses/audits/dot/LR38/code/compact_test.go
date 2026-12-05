package main

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
)

func TestLR38CompactSlots(t *testing.T) {
	sizes := []int{0, 1, 15, 16, 31, 511, 1023, 65535, 65536, 65537, 99 << 10, 512 << 10, 2 << 20}
	for _, n := range sizes {
		for _, kind := range []string{"random", "text", "zero"} {
			t.Run(fmt.Sprintf("%s/%d", kind, n), func(t *testing.T) {
				b := make([]byte, n)
				switch kind {
				case "random":
					b = genRandomBytes(int64(n+38), n)
				case "text":
					if n > 16 {
						b = b5Text(uint64(n+3801), n)
					}
				}
				// Exercise both wide and low-pos boundaries and multiple sampling rates.
				for _, bits := range []int{0, 2, 5} {
					p := dwDcoreDefaultParams()
					p.MinSampleBits = bits
					plain, e := dwDcoreBuildIndex([][]byte{b}, p)
					mustOK(t, e)
					compact, e := dwDcoreBuildIndexLayout([][]byte{b}, p, true)
					mustOK(t, e)
					if compact.packed == nil || compact.tableBytes() >= plain.tableBytes() || plain.tmask != compact.tmask || plain.nbits != compact.nbits || plain.Anchors != compact.Anchors || plain.Dropped != compact.Dropped {
						t.Fatal("compact mode altered index geometry, decisions or counters")
					}
					for i, w := range plain.table {
						if z := compact.slotAt(uint64(i)); z != w {
							t.Fatalf("slot %d: %016x != %016x", i, z, w)
						}
					}
					for j := range 3 {
						target := slices.Clone(b)
						if len(target) > 0 {
							target[len(b)*(j+1)/4] ^= byte(j + 19)
						}
						for _, loc := range []int{0, 32, 256} {
							if a, c := plain.MatchLocal(target, loc), compact.MatchLocal(target, loc); !reflect.DeepEqual(a, c) {
								t.Fatalf("changed exact program: bits=%d j=%d loc=%d", bits, j, loc)
							}
						}
					}
				}
			})
		}
	}
	for _, n := range []int{(1 << 24) - 1, 1 << 24} {
		b := make([]byte, n)
		p := dwDcoreDefaultParams()
		p.MaxAnchors = 64
		compact, e := dwDcoreBuildIndexLayout([][]byte{b}, p, true)
		mustOK(t, e)
		if (compact.packed != nil) != (n < 1<<24) {
			t.Fatalf("packed offset boundary mismatch: %d", n)
		}
		if compact.packed != nil {
			// The last table entry and its two-byte pad must load all 48 bits exactly.
			compact.slotPut(compact.tmask, 0xffffff, 0xffffff)
			if compact.slotAt(compact.tmask) != (uint64(0xffffff)<<dwDcore_posBits | 0xffffff) {
				t.Fatal("last slot high-bit roundtrip")
			}
		}
	}
	p := dwDcoreDefaultParams()
	x, e := dwDcoreBuildIndexLayout([][]byte{[]byte("history a"), []byte("history b")}, p, true)
	mustOK(t, e)
	if x.packed != nil {
		t.Fatal("multiple bases should use the original representation")
	}
}
func BenchmarkLR38CompactIndex(b *testing.B) {
	for _, n := range []int{48 << 10, 99 << 10, 2 << 20} {
		source := b5Text(uint64(3803+n), n)
		target := b5Mutate(source, uint64(3804+n), 32)
		for _, compact := range []bool{false, true} {
			name := fmt.Sprintf("%d-%t", n, compact)
			b.Run("build/"+name, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					x, e := dwDcoreBuildIndexLayout([][]byte{source}, dwDcoreDefaultParams(), compact)
					mustOKTB(b, e)
					lr38IndexSink = x
				}
			})
			b.Run("match/"+name, func(b *testing.B) {
				x, e := dwDcoreBuildIndexLayout([][]byte{source}, dwDcoreDefaultParams(), compact)
				mustOKTB(b, e)
				b.ReportAllocs()
				for b.Loop() {
					lr38OpSink = x.MatchLocal(target, 32)
				}
			})
		}
	}
}

var lr38IndexSink *dwDcoreIndex
var lr38OpSink []dwDcoreOp
