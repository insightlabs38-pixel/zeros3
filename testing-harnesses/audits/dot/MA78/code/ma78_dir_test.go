package main

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

func ma78Dir(n int, coefficients bool) *ncNumcoreObject {
	w := 4096
	out := &ncNumcoreObject{FileLen: int64(n * w * 2), Bases: []ncNumcoreBaseInfo{{ID: ncNumcoreID{1}, Len: int64(n * w * 2)}}, Aux: []ncNumcoreID{{2}}}
	o := int64(0)
	for i := range 4 {
		count := n / 4
		if i == 3 {
			count = n - 3*count
		}
		t := ncNumcoreTDir{DT: ncNumcoreDBF16, Off: o, Len: int64(count * w * 2), Cols: 512, Win: int64(w)}
		o += t.Len
		t.Ref = &ncNumcoreRef{Slot: 0, TIdx: uint32(i)}
		if coefficients {
			m := 3072 + i*127
			prec := uint8(2)
			if i%2 > 0 {
				prec = 4
			}
			t.P = &ncNumcoreParams{Kind: ncNumcoreKLow, Res: ncNumcoreRKey, NB: 1, Rank: uint16(4 + i), Prec: prec, Coef: make([]float32, m)}
			for j := range m {
				t.P.Coef[j] = float32(j%712-32) / 15
			}
		}
		t.W = make([]ncNumcoreWDir, count)
		for k := range count {
			t.W[k] = ncNumcoreWDir{Mode: ncNumcoreMPred, Coder: ncNumcoreCNRC, PLen: int64(200 + (k*459)%65000), Sum: [16]byte{byte(k), byte(i)}}
		}
		out.T = append(out.T, t)
	}
	return out
}
func TestMA78DirectoryBytes(t *testing.T) {
	for _, n := range []int{0, 3, 63, 64, 128, 16384, 65536} {
		for _, with := range []bool{false, true} {
			z := ma78Dir(n, with)
			raw := z.marshalDir()
			fmt.Printf("ma78-exact directory n=%d coeff=%v bytes=%d sha=%x\n", n, with, len(raw), sha256.Sum256(raw))
		}
	}
}

var ma78Sink []byte

func BenchmarkMA78Directory(b *testing.B) {
	for _, n := range []int{16, 128, 16384, 65536} {
		for _, c := range []bool{false, true} {
			z := ma78Dir(n, c)
			b.Run(fmt.Sprintf("%d/%v", n, c), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					ma78Sink = z.marshalDir()
				}
			})
		}
	}
}
