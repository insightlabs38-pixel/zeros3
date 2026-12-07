package main

import (
	"fmt"
	"sort"
	"testing"
)

func TestMA456Inverse(t *testing.T) {
	ma455Each(func(family string, level int) {
		t.Run(fmt.Sprintf("%s/%d", family, level), func(t *testing.T) {
			_, _, tables := ma455Corpus(t, family, level)
			dense, planned, states, empty, single, multi := 0, 0, 0, 0, 0, 0
			for tab := range tables {
				q := *tab
				q.initEnc()
				q.initInv()
				n := len(q.dec)
				dense += 2 * n * len(q.counts)
				planned += 2 * len(q.counts)
				for sym := range q.counts {
					seg := q.byBase[q.symOff[sym]:q.symOff[sym+1]]
					switch len(seg) {
					case 0:
						empty++
					case 1:
						single++
					default:
						multi++
						planned += 2 * n
					}
					for next := 0; next < n; next++ {
						states++
						i := sort.Search(len(seg), func(i int) bool { return int(q.dec[seg[i]].base) > next }) - 1
						want, wn := 0, 0
						var wb uint32
						wok := false
						if i >= 0 {
							u := int(seg[i])
							d := q.dec[u]
							if v := next - int(d.base); v < 1<<d.nb {
								want, wb, wn, wok = u, uint32(v), int(d.nb), true
							}
						}
						u, b, nb, ok := q.prev(sym, next)
						if u != want || b != wb || nb != wn || ok != wok {
							t.Fatalf("sym=%d next=%d got %d/%d/%d/%v want %d/%d/%d/%v", sym, next, u, b, nb, ok, want, wb, wn, wok)
						}
					}
				}
			}
			t.Logf("oracle_cells=%d empty=%d single=%d multi=%d dense_B=%d compact_B=%d", states, empty, single, multi, dense, planned)
		})
	})
}

func BenchmarkMA456Build(b *testing.B) {
	ma455Each(func(family string, level int) {
		_, _, tables := ma455Corpus(b, family, level)
		all := make([]repZSfseTable, 0, len(tables))
		for f := range tables {
			c := *f
			c.initEnc()
			all = append(all, c)
		}
		b.Run(fmt.Sprintf("%s/%d", family, level), func(b *testing.B) {
			for b.Loop() {
				for _, f := range all {
					q := f
					q.initInv()
					ma456Keep = &q
				}
			}
		})
	})
}

var ma456Keep *repZSfseTable
