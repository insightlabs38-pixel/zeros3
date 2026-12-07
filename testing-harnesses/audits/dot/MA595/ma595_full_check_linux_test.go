package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"
)

type ma595Ref struct {
	sum [32]byte
	ln  int64
}

func ma595Items(n int) []ma595Ref {
	ret := make([]ma595Ref, n)
	for i := range ret {
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], uint64(i))
		ret[i] = ma595Ref{sha256.Sum256(b[:]), int64(128 + i%8192)}
	}
	return ret
}
func ma595Build(total, transient []ma595Ref, full bool, primary int) *digestTable {
	t := newDigestTable(actualHint(full, len(total), primary, 0, len(transient)))
	if full {
		for _, a := range total {
			t.put(a.sum, a.ln)
		}
	} else {
		for _, a := range total[:primary] {
			t.put(a.sum, a.ln)
		}
	}
	for _, a := range transient {
		t.put(a.sum, a.ln)
	}
	return t
}
func TestMA595ExactDigestGeometry(t *testing.T) {
	items := ma595Items(65536)
	checked := 0
	for _, n := range []int{0, 1, 16, 256, 4096, 32768} {
		for _, over := range []int{0, 2, 31} {
			for _, full := range []bool{false, true} {
				primary := min(n, 3)
				trs := append([]ma595Ref{}, items[:min(n, over)]...)
				for i := range trs {
					trs[i].ln += 7
				}
				trs = append(trs, items[n:n+over]...)
				got := ma595Build(items[:n], trs, full, primary)
				want := map[[32]byte]int64{}
				used := primary
				if full {
					used = n
				}
				for _, a := range items[:used] {
					want[a.sum] = a.ln
				}
				for _, a := range trs {
					want[a.sum] = a.ln
				}
				if got.len() != len(want) {
					t.Fatal("distinct digest count")
				}
				for d, l := range want {
					i := got.find(d)
					if i < 0 || got.lens[i] != l {
						t.Fatal("exact digest or length differs")
					}
					checked++
				}
				if got.has(items[n+over+1].sum) {
					t.Fatal("absent digest misclassified")
				}
			}
		}
	}
	t.Logf("MA595 exact=%d", checked)
}

var ma595Sink *digestTable

func BenchmarkMA595CheckReserve(b *testing.B) {
	digestSeed = 0x595fac
	items := ma595Items(65536 + 16)
	for _, n := range []int{256, 4096, 65536} {
		for _, scenario := range []string{"steady", "full-only", "full", "full-plus-overlap"} {
			full := scenario != "steady"
			trs := items[n : n+12]
			if scenario == "full-only" {
				trs = nil
			}
			if scenario == "full-plus-overlap" {
				trs = append(append([]ma595Ref{}, items[:96]...), trs...)
			}
			b.Run(fmt.Sprintf("%d/%s", n, scenario), func(b *testing.B) {
				b.ReportAllocs()
				for range b.N {
					ma595Sink = ma595Build(items[:n], trs, full, 0)
				}
			})
		}
	}
}
