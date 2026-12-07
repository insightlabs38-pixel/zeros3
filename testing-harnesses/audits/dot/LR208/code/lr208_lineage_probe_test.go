package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"slices"
	"testing"
)

type lr208Base struct {
	data        []byte
	family, age int
}

func lr208Inputs(seed uint64, shape string) ([]byte, []lr208Base) {
	if shape == "entropy-trap" {
		head := bytes.Repeat([]byte("regular data uses exactly the same sentence here\n"), 1024)
		secret := b7Rand(seed+4500, 28<<10)
		tail := b7Rand(seed+499, 5<<10)
		target := slices.Concat(head, secret, tail)
		var rows []lr208Base
		for i := range 19 {
			rows = append(rows, lr208Base{slices.Concat(head, secret[:10<<10], b7Rand(seed+uint64(i)+202, 20<<10)), i + 1, i})
		}
		for i := range 4 {
			h := bytes.Repeat([]byte("different, similarly compressible header material\n"), 1000)
			rows = append(rows, lr208Base{slices.Concat(h, secret[:(14+3*i)<<10], b7Rand(seed+uint64(i)+553, 8<<10)), 0, i})
		}
		return target, rows
	}
	hdr := b5Text(seed+111, 18<<10)
	first := b7Rand(seed+300, 24<<10)
	second := b7Rand(seed+3000, 30<<10)
	target := slices.Concat(hdr, first, second, b7Rand(seed+51, 8<<10))
	var a []lr208Base
	for i := range 19 {
		fake := b5Text(seed+uint64(i)+12, 48<<10)
		copy(fake, first[:min(16<<10, (i%6+1)<<11)])
		v := slices.Concat(hdr, fake, b7Rand(seed+uint64(i)+410, 14<<10))
		if shape == "cross-mosaic" && i == 11 {
			v = slices.Concat(hdr, b7Rand(seed+721, 9<<10), first, second, b7Rand(seed+62, 5<<10))
		}
		a = append(a, lr208Base{v, 100 + i, i})
	}
	for i := range 4 {
		var p []byte
		switch shape {
		case "lineage":
			p = slices.Concat(hdr, first[:4<<10+i<<12], b7Rand(seed+uint64(i)+900, 7<<10), second[:(4+i)<<12], b5Text(seed+852, 23<<10))
		case "stale-lineage":
			p = slices.Concat(hdr, first[:(4-i)<<10], b5Text(seed+uint64(i)+950, 46<<10))
		case "cross-mosaic":
			p = slices.Concat(hdr, first[:(2+i)<<12], b5Text(seed+uint64(i)+960, 44<<10))
		}
		a = append(a, lr208Base{p, 0, i})
	}
	return target, a
}

func TestLR208HistoricalSlot(t *testing.T) {
	for _, seed := range []uint64{208, 2080, 9208, 90208} {
		for _, shape := range []string{"lineage", "stale-lineage", "cross-mosaic", "entropy-trap"} {
			t.Run(fmt.Sprintf("%d/%s", seed, shape), func(t *testing.T) {
				target, all := lr208Inputs(seed, shape)
				p := rsDefaultParams()
				feats := make([][]rsFeat, 1+len(all))
				lvl := make([]uint8, len(feats))
				feats[0], lvl[0] = p.features(target)
				var same []int32
				newest := int32(-1)
				oracle := len(target)
				prices := make(map[int32]int, len(all))
				for i, v := range all {
					u := int32(i + 1)
					feats[u], lvl[u] = p.features(v.data)
					if v.family == 0 {
						same = append(same, u)
						if newest < 0 || v.age > all[newest-1].age {
							newest = u
						}
					}
					blob, _, err := xdEncode([]xdSrc{{sha256.Sum256(v.data), v.data}}, target, 32<<10)
					if err != nil {
						t.Fatal(err)
					}
					restored, err := xdApplyForTest(blob, v.data)
					if err != nil || !bytes.Equal(restored, target) {
						t.Fatal("restore differs", u, err)
					}
					prices[u] = len(blob)
					oracle = min(oracle, len(blob))
				}
				x := newRSIndex(p, feats, lvl)
				rank := x.rank(0, int64(len(target)), func(int32) bool { return true }, same, nil)
				if len(rank) < 8 || newest < 1 {
					t.Fatal("not a shortlist fixture", len(rank))
				}
				baseline := make([]int32, 8)
				for j := range baseline {
					baseline[j] = rank[j].u
				}
				byFeature := int32(-1)
				for _, c := range rank {
					if all[c.u-1].family == 0 {
						byFeature = c.u
						break
					}
				}
				pick := func(ids []int32) int {
					best := len(target)
					for _, u := range ids {
						best = min(best, prices[u])
					}
					return best
				}
				evaluate := func(c int32) (sameB, extraB, adds int) {
					if c < 0 || slices.Contains(baseline, c) {
						v := pick(baseline)
						return v, v, 0
					}
					return min(pick(baseline[:7]), prices[c]), min(pick(baseline), prices[c]), 1
				}
				a, b, ax := evaluate(newest)
				c, d, cx := evaluate(byFeature)
				t.Logf("LR208 %s seed %d candidates %d oracle_B %d base_B %d latest_slot_B %d latest_plus_B %d latest_additional %d related_slot_B %d related_plus_B %d related_additional %d",
					shape, seed, len(rank), oracle, pick(baseline), a, b, ax, c, d, cx)
			})
		}
	}
}
