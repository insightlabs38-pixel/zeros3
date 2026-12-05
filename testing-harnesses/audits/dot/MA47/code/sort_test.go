package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"slices"
	"sort"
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

// The controls isolate comparator short-circuiting from the typed sorter.
func BenchmarkMA47OrderAblations(b *testing.B) {
	for _, shape := range []string{"unique", "ties", "mixed"} {
		data := ma47Order(32768, shape)
		for _, mode := range []string{"reflect-eager", "reflect-gated", "typed-eager", "typed-gated"} {
			b.Run(shape+"/"+mode, func(b *testing.B) {
				a := make([]*authObj, len(data))
				eager := func(x, y *authObj) int { return -cmp.Or(x.t.Compare(y.t), bytes.Compare(x.sha[:], y.sha[:])) }
				gated := func(x, y *authObj) int {
					c := x.t.Compare(y.t)
					if c == 0 {
						c = bytes.Compare(x.sha[:], y.sha[:])
					}
					return -c
				}
				b.ReportAllocs()
				for b.Loop() {
					copy(a, data)
					switch mode {
					case "reflect-eager":
						sort.Slice(a, func(i, j int) bool { return eager(a[i], a[j]) < 0 })
					case "reflect-gated":
						sort.Slice(a, func(i, j int) bool { return gated(a[i], a[j]) < 0 })
					case "typed-eager":
						slices.SortFunc(a, eager)
					default:
						slices.SortFunc(a, gated)
					}
				}
			})
		}
	}
}
