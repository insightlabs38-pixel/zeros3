package main

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"testing"
)

func ma424Keys(n int) []winKey {
	out := make([]winKey, n)
	for i := range out {
		binary.LittleEndian.PutUint64(out[i].rep[:], uint64(i)*0xe4ee124572d792a7)
	}
	return out
}
func TestMA424GhostRingExact(t *testing.T) {
	a, b := newWinCache(128<<20), newWinCache(128<<20)
	keys := ma424Keys(180000)
	r := rand.New(rand.NewPCG(424, 9))
	for i, k := range keys {
		if a.ma424Old(k) != b.want(k) {
			t.Fatal("admission differs", i)
		}
		if i%3 == 0 {
			v := keys[r.IntN(i+1)]
			if a.ma424Old(v) != b.want(v) {
				t.Fatal("repeat differs", i)
			}
		}
	}
	if a.st.bypass.Load() != b.st.bypass.Load() {
		t.Fatal("bypass count differs")
	}
	for i := range a.sh {
		x, y := &a.sh[i], &b.sh[i]
		if len(x.ghost) != len(y.ghost) || len(x.ghostQ) != len(y.ghostQ) {
			t.Fatal("ghost size differs")
		}
		for q, k := range x.ghostQ {
			if k != y.ghostQ[(y.ghostNext+q)%len(y.ghostQ)] {
				t.Fatal("FIFO order differs", i, q)
			}
			if _, ok := y.ghost[k]; !ok {
				t.Fatal("lost ghost key")
			}
		}
	}
}
func BenchmarkMA424WindowGhost(b *testing.B) {
	keys := ma424Keys(250000)
	for _, v := range []bool{false, true} {
		b.Run(fmt.Sprintf("ring%t", v), func(b *testing.B) {
			c := newWinCache(128 << 20)
			run := c.ma424Old
			if v {
				run = c.want
			}
			for _, k := range keys[:120000] {
				run(k)
			}
			i := 120000
			b.ReportAllocs()
			for b.Loop() {
				run(keys[i])
				i++
				if i >= len(keys) {
					i = 0
				}
			}
		})
	}
}
