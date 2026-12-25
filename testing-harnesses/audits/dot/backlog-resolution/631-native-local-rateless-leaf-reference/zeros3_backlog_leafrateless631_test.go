// Local healthy-set mathematical reference, not a peer protocol.
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

// Mapping from the public alpha=1/2 skip CDF, evaluated in an algebraically
// equivalent stable form. Distinct deterministic draws; no security claim.
func mapping631(x symbol624, maxIndex int, emit func(int)) {
	h := symbolHash624(x)
	state := binary.BigEndian.Uint64(h[:8])
	idx := 0
	for idx < maxIndex {
		emit(idx)
		state += 0x9e3779b97f4a7c15
		z := state
		z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
		z = (z ^ (z >> 27)) * 0x94d049bb133111eb
		z ^= z >> 31
		r := float64(z>>11) * 0x1p-53
		a := float64(2*idx + 3)
		den := 1 - r
		root := math.Sqrt((a*a - r) / den)
		skip := r * (a*a - 1) / (2 * den * (root + a))
		if skip >= float64(maxIndex-idx) {
			break
		}
		idx += max(1, int(math.Ceil(skip)))
	}
}
func update631(s sketch624, x symbol624, sign int32, enqueue func(int)) {
	h := symbolHash624(x)
	check := binary.BigEndian.Uint64(h[12:20])
	mapping631(x, len(s), func(i int) {
		c := &s[i]
		c.count += sign
		c.leaf ^= x.leaf
		for j, b := range x.digest {
			c.digest[j] ^= b
		}
		c.check ^= check
		if enqueue != nil {
			enqueue(i)
		}
	})
}
func symbol631(i int, d [32]byte, compact bool) symbol624 {
	if compact {
		clear(d[8:])
	}
	return symbol624{uint16(i), d}
}
func build631(t *projectionTree, m int, compact bool) sketch624 {
	s := make(sketch624, m)
	for i, d := range t.levels[namespaceProjectionDepth] {
		if d != [32]byte{} {
			update631(s, symbol631(i, d, compact), 1, nil)
		}
	}
	return s
}
func decode631(s sketch624) ([]uint16, bool) {
	var ids []uint16
	var q []int
	for i, c := range s {
		if _, ok := pure624(c); ok {
			q = append(q, i)
		}
	}
	for len(q) > 0 {
		i := q[len(q)-1]
		q = q[:len(q)-1]
		x, ok := pure624(s[i])
		if !ok {
			continue
		}
		ids = append(ids, x.leaf)
		update631(s, x, -s[i].count, func(j int) { q = append(q, j) })
	}
	for _, c := range s {
		if c != (cell624{}) {
			return nil, false
		}
	}
	slices.Sort(ids)
	return slices.Compact(ids), true
}
func TestBacklogRatelessLeaf631(t *testing.T) {
	hashes := source624(t, "4.3.2")
	other := source624(t, "4.3.3")
	boundary := sha256.Sum256([]byte("local-owned-native-projection-631"))
	const maxPrefix = 8192
	for _, n := range []int{4096, 65536, 131072} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			rows := make([]projectionRow, n)
			for i := range rows {
				rows[i] = newProjectionRow(boundary, fmt.Sprintf("path/%08d", i), hashes[i%len(hashes)])
			}
			a, e := newProjectionTree(boundary, rows)
			if e != nil {
				t.Fatal(e)
			}
			for _, compact := range []bool{false, true} {
				cellBytes := 46
				if compact {
					cellBytes = 22
				}
				start := time.Now()
				base := build631(a, maxPrefix, compact)
				baseCold := time.Since(start)
				for _, changes := range []int{1, 16, 128, 1024} {
					rng := rand.New(rand.NewPCG(uint64(n), uint64(changes)))
					chosen := rng.Perm(n)[:changes]
					edited := slices.Clone(rows)
					for j, k := range chosen {
						key := rows[k].key
						if j%3 == 1 {
							key = fmt.Sprintf("new/%08d", k)
						}
						edited[k] = newProjectionRow(boundary, key, other[(j+1)%len(other)])
					}
					b, e := newProjectionTree(boundary, edited)
					if e != nil {
						t.Fatal(e)
					}
					var want []uint16
					var symbols int
					for i, d := range a.levels[namespaceProjectionDepth] {
						nd := b.levels[namespaceProjectionDepth][i]
						if d != nd {
							want = append(want, uint16(i))
							if d != [32]byte{} {
								symbols++
							}
							if nd != [32]byte{} {
								symbols++
							}
						}
					}
					strict, strictBytes := nativeDiscover624(a, b, true)
					_, fastBytes := nativeDiscover624(a, b, false)
					if !slices.Equal(strict, want) {
						t.Fatal("exact current projection branch")
					}
					start = time.Now()
					candidate := slices.Clone(base)
					for _, i := range want {
						d := a.levels[namespaceProjectionDepth][i]
						nd := b.levels[namespaceProjectionDepth][i]
						if d != [32]byte{} {
							update631(candidate, symbol631(int(i), d, compact), -1, nil)
						}
						if nd != [32]byte{} {
							update631(candidate, symbol631(int(i), nd, compact), 1, nil)
						}
					}
					warm := time.Since(start)
					coldStart := time.Now()
					gold := build631(b, maxPrefix, compact)
					cold := time.Since(coldStart)
					if !slices.Equal(candidate, gold) {
						t.Fatal("exact incremental coded prefix differs")
					}
					decStart := time.Now()
					var success bool
					var m int
					for _, width := range []int{4, 8, 16, 32, 64, 128, 256, 512, 1024, 2048, 4096, 8192} {
						m = width
						got, ok := decode631(difference624(base[:width], candidate[:width]))
						if !ok {
							continue
						}
						if !slices.Equal(got, want) {
							t.Fatal("independent exact changed leaf set")
						}
						leaves := map[int][]projectionRow{}
						for _, i := range got {
							leaves[int(i)] = b.leaves[int(i)]
						}
						if a.fold(leaves, false) != b.root() {
							t.Fatal("owner full root proof")
						}
						success = true
						break
					}
					if success {
						costStart := time.Now()
						sa, sb := build631(a, m, compact), build631(b, m, compact)
						if !slices.Equal(sa, base[:m]) || !slices.Equal(sb, gold[:m]) {
							t.Fatal("exact universal prefix")
						}
						finalCold := time.Since(costStart)
						t.Logf("rateless_reference compact=%t rows=%d changes=%d exact_leaves=%d symbols=%d prefix=%d both_prefix_bytes=%d branch_hint_bytes=%d branch_strict_bytes=%d cached_update_wall=%s max_base_build=%s max_peer_build=%s final_pair_cold_build=%s repeated_local_decode_plus_proof=%s", compact, n, changes, len(want), symbols, m, m*cellBytes*2, fastBytes, strictBytes, warm, baseCold, cold, finalCold, time.Since(decStart)-finalCold)
					} else {
						t.Logf("held_fallback compact=%t rows=%d changes=%d exact_leaves=%d prefix_limit=%d bytes=%d", compact, n, changes, len(want), m, m*cellBytes*2)
					}
				}
			}
		})
	}
}
