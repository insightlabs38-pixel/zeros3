package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math/rand"
	"runtime"
	"slices"
	"testing"
	"time"
)

func lr108Compare(a, b bundleChunkDesc) int { return bytes.Compare(a.sha[:], b.sha[:]) }

func lr108Map(in []bundleChunkDesc) ([]bundleChunkDesc, error) {
	seen := make(map[[32]byte]uint32, min(4096, len(in)))
	for _, d := range in {
		if l, ok := seen[d.sha]; ok && l != d.length {
			return nil, bundleErr("contradictory lengths")
		}
		seen[d.sha] = d.length
	}
	out := make([]bundleChunkDesc, 0, len(seen))
	for k, v := range seen {
		out = append(out, bundleChunkDesc{sha: k, length: v})
	}
	slices.SortFunc(out, lr108Compare)
	return out, nil
}

// Exact early fold with a hard distinct-entry ceiling. High-cardinality
// streams switch once to a flat inventory; approximate sampling is unnecessary.
func lr108Capped(in []bundleChunkDesc, partition bool) ([]bundleChunkDesc, error) {
	const limit = 8192
	seen := make(map[[32]byte]uint32, min(256, len(in)))
	for i, d := range in {
		if n, exists := seen[d.sha]; exists {
			if d.length != n {
				return nil, bundleErr("contradictory lengths")
			}
			continue
		}
		if len(seen) == limit {
			tail := in[i:]
			rows := make([]bundleChunkDesc, 0, len(tail)+len(seen))
			for k, n := range seen {
				rows = append(rows, bundleChunkDesc{sha: k, length: n})
			}
			rows = append(rows, tail...)
			if partition {
				return lr108Prefix(rows)
			}
			return planBundleChunks(rows)
		}
		seen[d.sha] = d.length
	}
	rows := make([]bundleChunkDesc, 0, len(seen))
	for k, n := range seen {
		rows = append(rows, bundleChunkDesc{sha: k, length: n})
	}
	slices.SortFunc(rows, lr108Compare)
	return rows, nil
}

func lr108Prefix(in []bundleChunkDesc) ([]bundleChunkDesc, error) {
	var counts, next [64]int
	for _, r := range in {
		counts[r.sha[0]>>2]++
	}
	for i := 1; i < len(next); i++ {
		next[i] = next[i-1] + counts[i-1]
	}
	out := make([]bundleChunkDesc, len(in))
	for _, r := range in {
		k := r.sha[0] >> 2
		out[next[k]] = r
		next[k]++
	}
	from, written := 0, 0
	for _, end := range next {
		run, e := planBundleChunks(out[from:end])
		if e != nil {
			return nil, e
		}
		written += copy(out[written:], run)
		from = end
	}
	return out[:written], nil
}

func lr108Merge(a, b []bundleChunkDesc) ([]bundleChunkDesc, error) {
	if len(a) == 0 {
		return b, nil
	}
	if len(b) == 0 {
		return a, nil
	}
	out := make([]bundleChunkDesc, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		cmp := lr108Compare(a[i], b[j])
		if cmp <= 0 {
			out = append(out, a[i])
			i++
		}
		if cmp >= 0 {
			if cmp == 0 {
				if a[i-1].length != b[j].length {
					return nil, bundleErr("contradictory lengths")
				}
			} else {
				out = append(out, b[j])
			}
			j++
		}
	}
	out = append(out, a[i:]...)
	out = append(out, b[j:]...)
	return out, nil
}

func lr108Runs(in []bundleChunkDesc) ([]bundleChunkDesc, error) {
	const width = 4096
	var slots [16][]bundleChunkDesc
	for base := 0; base < len(in); base += width {
		a, e := planBundleChunks(slices.Clone(in[base:min(base+width, len(in))]))
		if e != nil {
			return nil, e
		}
		i := 0
		for ; slots[i] != nil; i++ {
			a, e = lr108Merge(slots[i], a)
			if e != nil {
				return nil, e
			}
			slots[i] = nil
		}
		slots[i] = a
	}
	var list []bundleChunkDesc
	for _, b := range slots {
		var e error
		list, e = lr108Merge(list, b)
		if e != nil {
			return nil, e
		}
	}
	return list, nil
}

func TestLR108InventoryShapes(t *testing.T) {
	modes := []struct {
		name string
		fn   func([]bundleChunkDesc) ([]bundleChunkDesc, error)
	}{
		{"stock", func(in []bundleChunkDesc) ([]bundleChunkDesc, error) { return planBundleChunks(slices.Clone(in)) }},
		{"map", lr108Map}, {"prefix64", lr108Prefix}, {"runs4096", lr108Runs},
		{"cap-stock", func(in []bundleChunkDesc) ([]bundleChunkDesc, error) { return lr108Capped(in, false) }},
		{"cap-prefix", func(in []bundleChunkDesc) ([]bundleChunkDesc, error) { return lr108Capped(in, true) }},
	}
	for _, c := range []struct {
		name              string
		occ, unique, kind int
	}{
		{"dense-repeat", 1 << 20, 1 << 12, 0}, {"mixed", 1 << 19, 1 << 17, 0},
		{"unique", 1 << 19, 1 << 19, 0}, {"drift-up", 1 << 19, 1 << 18, 1},
		{"drift-down", 1 << 19, 1 << 18, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			list := make([]bundleChunkDesc, c.occ)
			pool := make([]bundleChunkDesc, c.unique)
			for i := range pool {
				var seed [8]byte
				binary.BigEndian.PutUint64(seed[:], uint64(i)+180699)
				pool[i] = bundleChunkDesc{sha: sha256.Sum256(seed[:]), length: uint32(4096 + i%16384)}
			}
			picker := rand.New(rand.NewSource(108204))
			for i := range list {
				pos := i % c.unique
				if c.kind == 0 && c.unique < c.occ {
					pos = picker.Intn(c.unique)
				}
				if c.kind == 1 && i < c.occ/2 || c.kind == 2 && i >= c.occ/2 {
					pos = picker.Intn(128)
				}
				list[i] = pool[pos]
			}
			truth, e := modes[0].fn(list)
			if e != nil {
				t.Fatal(e)
			}
			for rep := range 3 {
				for offset := range len(modes) {
					m := modes[(offset+rep)%len(modes)]
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					actual, e := m.fn(list)
					ns := time.Since(at).Nanoseconds()
					runtime.ReadMemStats(&b)
					if e != nil || !slices.Equal(truth, actual) {
						t.Fatal(m.name, e, len(actual), len(truth))
					}
					fmt.Printf("LR108INV %s %s %d %d %d %d %d %d\n", c.name, m.name, rep, len(list), len(actual), ns, b.TotalAlloc-a.TotalAlloc, cap(actual))
				}
			}
		})
	}
}
func TestLR108ContradictionAcrossWindows(t *testing.T) {
	in := make([]bundleChunkDesc, 9004)
	for i := range in {
		var u [8]byte
		binary.BigEndian.PutUint64(u[:], uint64(i))
		in[i] = bundleChunkDesc{sha: sha256.Sum256(u[:]), length: 4096}
	}
	in[len(in)-1] = in[0]
	in[len(in)-1].length++
	for i, fn := range []func([]bundleChunkDesc) ([]bundleChunkDesc, error){planBundleChunks, lr108Map, lr108Prefix, lr108Runs, func(in []bundleChunkDesc) ([]bundleChunkDesc, error) { return lr108Capped(in, false) }, func(in []bundleChunkDesc) ([]bundleChunkDesc, error) { return lr108Capped(in, true) }} {
		if _, e := fn(slices.Clone(in)); !errors.Is(e, errBundleCorrupt) {
			t.Fatal(i, e)
		}
	}
}
