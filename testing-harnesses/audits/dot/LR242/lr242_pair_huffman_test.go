package main

import (
	"bytes"
	"fmt"
	"testing"
)

// A fixed existing canonical-table width. This emits one symbol when a
// second complete code will not fit, not a new stream representation.
func lr242Pairs(t *repZShuffTable) []uint32 {
	mb := t.maxBits
	mask := len(t.dec) - 1
	tab := make([]uint32, len(t.dec))
	for i, a := range t.dec {
		n := int(a.nb)
		entry := uint32(a.sym) | uint32(n)<<16
		b := t.dec[(i<<n)&mask]
		if n+int(b.nb) <= mb {
			entry = uint32(a.sym) | uint32(b.sym)<<8 | uint32(n+int(b.nb))<<16 | 1<<24
		}
		tab[i] = entry
	}
	return tab
}

func lr242Decode(t *repZShuffTable, tab []uint32, data, out []byte) (int, error) {
	r, err := repZSnewRevReader(data)
	if err != nil {
		return 0, err
	}
	mb := t.maxBits
	mask := uint64(len(t.dec) - 1)
	pos, base := r.pos, r.pos
	var word uint64
	p, two := 0, 0
	for p+1 < len(out) && pos >= mb {
		if pos-base < mb {
			base = max(0, pos-56) &^ 7
			word = r.load(base >> 3)
		}
		z := tab[word>>uint(pos-base-mb)&mask]
		out[p] = byte(z)
		p++
		if z>>24 != 0 {
			out[p] = byte(z >> 8)
			p++
			two++
		}
		pos -= int(byte(z >> 16))
	}
	r.pos = pos
	for ; p < len(out); p++ {
		e := t.dec[r.peek(mb)]
		if !r.skip(int(e.nb)) {
			return 0, repZScorrupt("huffman stream overrun")
		}
		out[p] = e.sym
	}
	if r.pos != 0 {
		return 0, repZScorrupt("huffman stream has %d unused bits", r.pos)
	}
	return two, nil
}

func TestLR242PairHuffman(t *testing.T) {
	ma455Each(func(family string, level int) {
		t.Run(fmt.Sprintf("%s/%d", family, level), func(t *testing.T) {
			_, parts, _ := ma455Corpus(t, family, level)
			trees := map[*repZShuffTable][]uint32{}
			doubles, symbols, built := 0, 0, 0
			for _, x := range parts {
				table := trees[x.tree]
				if table == nil {
					table = lr242Pairs(x.tree)
					trees[x.tree] = table
					built += 4 * len(table)
				}
				for _, n := range []int{0, 1, x.n - 1, x.n, x.n + 1} {
					a, b := make([]byte, n), make([]byte, n)
					ea := ma455Stock(x.tree, x.data, a)
					count, eb := lr242Decode(x.tree, table, x.data, b)
					if fmt.Sprint(ea) != fmt.Sprint(eb) || !bytes.Equal(a, b) {
						t.Fatalf("length %d of %d: %v %v", n, x.n, ea, eb)
					}
					if n == x.n {
						doubles += count
						symbols += n
					}
				}
			}
			t.Logf("literals=%d pairs=%d unique_trees=%d extra_entry_B=%d symbol_elided_lookups=%.3f", symbols, doubles, len(trees), built, float64(doubles)/float64(symbols))
		})
	})
}

func BenchmarkLR242PairHuffman(b *testing.B) {
	ma455Each(func(family string, level int) {
		_, parts, _ := ma455Corpus(b, family, level)
		for _, mode := range []string{"stock", "pairs", "pairs-plus-build"} {
			b.Run(fmt.Sprintf("%s/%s/%d", mode, family, level), func(b *testing.B) {
				table := map[*repZShuffTable][]uint32{}
				total, maxN := 0, 0
				for _, x := range parts {
					total += x.n
					maxN = max(maxN, x.n)
					if table[x.tree] == nil {
						table[x.tree] = lr242Pairs(x.tree)
					}
				}
				out := make([]byte, maxN)
				b.SetBytes(int64(total))
				for b.Loop() {
					if mode == "pairs-plus-build" {
						for tree := range table {
							table[tree] = lr242Pairs(tree)
						}
					}
					for _, x := range parts {
						var err error
						if mode == "stock" {
							err = x.tree.decodeStream(x.data, out[:x.n])
						} else {
							_, err = lr242Decode(x.tree, table[x.tree], x.data, out[:x.n])
						}
						if err != nil {
							b.Fatal(err)
						}
					}
				}
			})
		}
	})
}
