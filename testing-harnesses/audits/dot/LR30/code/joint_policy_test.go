//go:build linux

package main

import (
	"fmt"
	"testing"
)

type lr30Edge struct {
	a, b lr30Key
	gain float64
}

func lr30Joint(cs []lr30Cell, solo map[lr30Key]float64, edges []lr30Edge, budget int64) (map[lr30Key]bool, int64) {
	cost := map[lr30Key]int64{}
	for _, c := range cs {
		cost[c.k] = c.packed
	}
	sel := map[lr30Key]bool{}
	var sum int64
	for {
		best := float64(0)
		var keys []lr30Key
		var extra int64
		try := func(add []lr30Key) {
			var d int64
			var v float64
			for _, k := range add {
				if sel[k] {
					return
				}
				d += cost[k]
				v += solo[k]
			}
			if sum+d > budget {
				return
			}
			in := func(k lr30Key) bool {
				if sel[k] {
					return true
				}
				for _, kk := range add {
					if kk == k {
						return true
					}
				}
				return false
			}
			for _, e := range edges {
				if in(e.a) && in(e.b) && !(sel[e.a] && sel[e.b]) {
					v += e.gain
				}
			}
			if rank := v / float64(max(1, d)); rank > best {
				keys, extra, best = append([]lr30Key(nil), add...), d, rank
			}
		}
		for _, c := range cs {
			try([]lr30Key{c.k})
		}
		for _, e := range edges {
			try([]lr30Key{e.a, e.b})
		}
		if len(keys) == 0 {
			break
		}
		for _, k := range keys {
			sel[k] = true
		}
		sum += extra
	}
	return sel, sum
}

// Compare independent credit for both blocks with credit only when both
// become explicit. Calibrate on an 8 KiB straddle, then evaluate the frozen
// 4 KiB alignment/straddle tape. No candidate observes held-read outcomes.
func TestLR30JointPolicy(t *testing.T) {
	for _, family := range []string{"lua", "zstd-src-fragment", "lua-next"} {
		t.Run(family, func(t *testing.T) {
			wire := lr29Load(t, family+".tar.zst")
			plain := lr29Load(t, family+".tar")
			cs, qs, budget := lr30Prior(t, wire, plain)
			origin := map[lr30Key]int64{}
			w := map[lr30Key]int64{}
			for _, q := range qs {
				if q.shape == "held-aligned" {
					origin[q.key] = q.off
				}
			}
			for _, c := range cs {
				w[c.k] = c.wire
			}
			var edges []lr30Edge
			for _, c := range cs {
				a, b := c.k, lr30Key{c.k.frame, c.k.block + 1}
				off, ok := origin[b]
				if !ok || off != origin[a]+c.wire {
					continue
				}
				n := min(int64(3072), c.wire)
				id := fmt.Sprintf("%d.%d.cross-train", a.frame, a.block)
				qs = append(qs, lr30Query{id, "calibrate-cross", a, off - n, min(8192, int64(len(wire))-off+n)})
				edges = append(edges, lr30Edge{a, b, 0})
			}
			stock := lr30Build(t, family, "joint-stock", wire, qs, false, nil)
			alt := lr30Build(t, family, "joint-explicit", wire, qs, true, nil)
			if !stock.ok || !alt.ok {
				t.Log("joint not compared without both endpoints")
				return
			}
			solo, linear := map[lr30Key]float64{}, map[lr30Key]float64{}
			for _, c := range cs {
				q := fmt.Sprintf("%d.%d.calibrate", c.k.frame, c.k.block)
				solo[c.k] = float64(max(0, stock.hits[q].rec-alt.hits[q].rec)) * float64(c.wire)
				linear[c.k] = solo[c.k]
			}
			for i := range edges {
				e := &edges[i]
				q := fmt.Sprintf("%d.%d.cross-train", e.a.frame, e.a.block)
				e.gain = float64(max(0, stock.hits[q].rec-alt.hits[q].rec)) * float64(min(w[e.a], w[e.b]))
				linear[e.a] += e.gain / 2
				linear[e.b] += e.gain / 2
			}
			for _, pct := range []int64{5, 12} {
				for _, alg := range []string{"linear", "both"} {
					var selected map[lr30Key]bool
					var charge int64
					if alg == "linear" {
						selected, charge = lr30Select(cs, linear, budget*pct/100)
					} else {
						selected, charge = lr30Joint(cs, solo, edges, budget*pct/100)
					}
					if len(selected) == 0 {
						continue
					}
					name := fmt.Sprintf("joint-%s-%d", alg, pct)
					observed := lr30Build(t, family, name, wire, qs, false, selected)
					if observed.ok {
						t.Logf("LR30POLICY family=%s lane=%s pct=%d selected=%d nominal=%d budget=%d allocatedDelta=%d edges=%d", family, name, pct, len(selected), charge, budget*pct/100, observed.footprint-stock.footprint, len(edges))
					}
				}
			}
		})
	}
}
