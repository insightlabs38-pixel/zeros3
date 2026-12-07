package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"slices"
	"testing"
)

type lr205ExactPage struct {
	sum    [32]byte
	length int
	level  byte
}
type lr205ExactRoot []lr205ExactPage

func lr205History(t *testing.T, shape, mutation, seedID int) []lr205ExactRoot {
	t.Helper()
	rows := slices.Clone(lr202Rows(shape)[:8192])
	seed := sha256.Sum256([]byte(fmt.Sprintf("LR205 native page history %d", seedID)))
	rng := rand.New(rand.NewSource(int64(2050 + seedID)))
	var history []lr205ExactRoot
	for gen := 0; gen < 24; gen++ {
		if gen > 0 {
			switch mutation {
			case 0:
				j := 2048 + (gen%5)*16
				for i := j; i < j+192; i++ {
					rows[i].value.seq = uint64(gen)
				}
			case 1:
				for i := 0; i < 192; i++ {
					rows[rng.Intn(len(rows))].value.seq = uint64(gen)
				}
			case 2:
				high := len(rows)
				for i := 0; i < 24; i++ {
					key := fmt.Sprintf("zz-add/%08d", high+i)
					rows = append(rows, lr202Row{key, rows[i].value})
				}
			}
		}
		all := map[[32]byte][]byte{}
		b := newMetadataTree(seed, func(h [32]byte, p []byte) error { all[h] = bytes.Clone(p); return nil })
		for _, r := range rows {
			if e := b.add([]byte(r.key), &r.value); e != nil {
				t.Fatal(e)
			}
		}
		root, e := b.finish()
		if e != nil {
			t.Fatal(e)
		}
		var order lr205ExactRoot
		i := 0
		n, _, e := walkMetadataTree(root.sum, func(h [32]byte) ([]byte, error) {
			b := all[h]
			if b == nil {
				return nil, fmt.Errorf("page missing")
			}
			order = append(order, lr205ExactPage{h, len(b), b[4]})
			return b, nil
		}, func(k []byte, v *objectEntry) error {
			if i >= len(rows) || string(k) != rows[i].key || *v != rows[i].value {
				return fmt.Errorf("tree row differs")
			}
			i++
			return nil
		})
		if e != nil || n != uint64(len(rows)) || i != len(rows) {
			t.Fatal(e, n, i)
		}
		history = append(history, order)
	}
	return history
}

type lr205Pack struct {
	pages []lr205ExactPage
	bytes int
}

func lr205Allocated(bytes int) int { return (bytes + 4095) / 4096 * 4096 }
func lr205Caps(h []lr205ExactRoot, target, order int) ([]lr205Pack, map[[32]byte]int) {
	var packs []lr205Pack
	loc := map[[32]byte]int{}
	for _, root := range h {
		var novel []lr205ExactPage
		for _, p := range root {
			if _, ok := loc[p.sum]; !ok {
				novel = append(novel, p)
			}
		}
		if order == 0 {
			slices.SortFunc(novel, func(a, b lr205ExactPage) int { return bytes.Compare(a.sum[:], b.sum[:]) })
		}
		if order == 2 {
			slices.SortStableFunc(novel, func(a, b lr205ExactPage) int { return int(a.level) - int(b.level) })
		}
		var b lr205Pack
		flush := func() {
			if len(b.pages) > 0 {
				packs = append(packs, b)
				b = lr205Pack{}
			}
		}
		for _, p := range novel {
			record := p.length + packRecordBytes
			if len(b.pages) > 0 && ((target != 0 && b.bytes+record > target) || (order == 2 && b.pages[0].level != p.level)) {
				flush()
			}
			if len(b.pages) == 0 {
				b.bytes = packFixedBytes
			}
			loc[p.sum] = len(packs)
			b.pages = append(b.pages, p)
			b.bytes += record
		}
		flush()
	}
	return packs, loc
}

func lr205Opens(root lr205ExactRoot, loc map[[32]byte]int, cap int) int {
	ring := make([]int, cap)
	for i := range ring {
		ring[i] = -1
	}
	next, miss := 0, 0
	for _, p := range root {
		v, ok := loc[p.sum]
		if !ok {
			panic("root page unplaced")
		}
		if slices.Contains(ring, v) {
			continue
		}
		ring[next] = v
		next = (next + 1) % cap
		miss++
	}
	return miss
}

func TestLR205Retention(t *testing.T) {
	defer func() { lr202Cut = 0 }()
	lr202Cut = 7
	for _, shape := range []int{0, 1} {
		for _, mutation := range []int{0, 1, 2} {
			for seed := range 2 {
				h := lr205History(t, shape, mutation, seed)
				for _, cap := range []int{0, 64 << 10, 256 << 10, 1 << 20} {
					for order := range 3 {
						packs, loc := lr205Caps(h, cap, order)
						for _, roots := range []int{1, 4, 16, 24} {
							live := map[[32]byte]bool{}
							for _, r := range h[len(h)-roots:] {
								for _, p := range r {
									live[p.sum] = true
								}
							}
							liveDisk, dead, release, rewrite, reclaim := 0, 0, 0, 0, 0
							for _, p := range packs {
								n := 0
								for _, r := range p.pages {
									if live[r.sum] {
										n += r.length + packRecordBytes
									}
								}
								if n == 0 {
									release++
									continue
								}
								data := p.bytes - packFixedBytes
								liveDisk += lr205Allocated(p.bytes)
								dead += data - n
								if (data-n)*10 >= data*4 {
									charge := lr205Allocated(n + packFixedBytes)
									rewrite += charge
									reclaim += lr205Allocated(p.bytes) - charge
								}
							}
							t.Logf("LR205 shape %d mutation %d seed %d cap %d order %d roots %d packs %d pure_free %d pinned %d dead %d one_fd %d eight_fd %d rewrite %d reclaim %d",
								shape, mutation, seed, cap, order, roots, len(packs), release, liveDisk, dead, lr205Opens(h[len(h)-1], loc, 1), lr205Opens(h[len(h)-1], loc, 8), rewrite, reclaim)
						}
					}
				}
			}
		}
	}
}
