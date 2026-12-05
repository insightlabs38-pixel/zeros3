package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"slices"
	"testing"
	"time"
)

func ma47Order(n int, shape string) []*authObj {
	r := rand.New(rand.NewSource(475141))
	data := make([]authObj, n)
	list := make([]*authObj, n)
	for i := range data {
		t := int64(i)
		switch shape {
		case "ties":
			t = 7
		case "mixed":
			t = int64(i / 17)
		case "two":
			t = int64(i % 2)
		}
		d := binary.LittleEndian.AppendUint64(nil, uint64(i))
		data[i].t = time.Unix(t, 771)
		data[i].sha = sha256.Sum256(d)
		list[i] = &data[i]
	}
	if shape != "ordered" {
		r.Shuffle(n, func(i, j int) { list[i], list[j] = list[j], list[i] })
	}
	return list
}
func TestMA47OrderExact(t *testing.T) {
	for _, s := range []string{"unique", "ties", "mixed", "ordered", "two"} {
		for _, newest := range []bool{false, true} {
			g := ma47Order(12891, s)
			stock := slices.Clone(g)
			// Independent two-pass stable oracle: exact digest tie order, then
			// timestamp. Reverse all keys for the newest strategy.
			slices.SortStableFunc(stock, func(a, b *authObj) int { return slices.Compare(a.sha[:], b.sha[:]) })
			slices.SortStableFunc(stock, func(a, b *authObj) int { return a.t.Compare(b.t) })
			if newest {
				slices.Reverse(stock)
			}
			ma47Sort(g, newest)
			if !slices.Equal(g, stock) {
				t.Fatalf("order mismatch %s newest=%t", s, newest)
			}
			h := sha256.New()
			for _, v := range g {
				h.Write(v.sha[:])
			}
			t.Logf("MA47ORDER shape=%s newest=%t checked=%d sha=%x", s, newest, len(g), h.Sum(nil))
		}
	}
}

func BenchmarkMA47Order(b *testing.B) {
	for _, s := range []string{"unique", "ties", "mixed", "ordered"} {
		for _, n := range []int{4096, 65536} {
			g := ma47Order(n, s)
			b.Run(fmt.Sprintf("%s/%d", s, n), func(b *testing.B) {
				row := make([]*authObj, n)
				b.ReportAllocs()
				for b.Loop() {
					copy(row, g)
					ma47Sort(row, true)
				}
			})
		}
	}
}
