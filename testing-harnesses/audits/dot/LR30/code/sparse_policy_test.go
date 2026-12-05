//go:build linux

package main

import (
	"fmt"
	"testing"
)

// When all-explicit is refused, a sparse real mixed store can still calibrate
// the pack objective. Calibration uses selected bins only, and evaluates
// independent aligned/crossing geometries.
func TestLR30SparsePilot(t *testing.T) {
	const family = "nginx"
	wire := lr29Load(t, family+".tar.zst")
	plain := lr29Load(t, family+".tar")
	cs, qs, base := lr30Prior(t, wire, plain)
	model := lr30Build(t, family, "joint-sparse-model", wire, qs, false, nil)
	if !model.ok {
		t.Fatal("ordinary model refused")
	}
	sample := map[lr30Key]bool{}
	var bins []lr30Key
	// The first fixed stripe matches the archived 1-in-7 admission proof.
	for _, c := range cs {
		if (c.k.frame+c.k.block)%7 == 0 {
			sample[c.k] = true
			bins = append(bins, c.k)
		}
	}
	if len(bins) < 5 {
		t.Fatalf("thin sample: %d", len(bins))
	}
	probe := lr30Build(t, family, "joint-sparse-probe", wire, qs, false, sample)
	if !probe.ok {
		t.Fatal("sparse probe was refused")
	}
	var prices = map[lr30Key]float64{}
	for _, k := range bins {
		id := fmt.Sprintf("%d.%d.calibrate", k.frame, k.block)
		prices[k] = float64(max(0, model.hits[id].rec-probe.hits[id].rec))
	}
	sparse, reach := map[lr30Key]float64{}, map[lr30Key]float64{}
	for _, c := range cs {
		v, ok := prices[c.k]
		if !ok {
			d := 1 << 30
			for _, k := range bins {
				q := max(c.k.block-k.block, k.block-c.k.block)
				if k.frame == c.k.frame && q < d {
					d, v = q, prices[k]
				}
			}
		}
		sparse[c.k] = v * float64(c.wire)
		reach[c.k] = float64(c.wire) * float64(c.reach)
	}
	t.Logf("LR30SPARSE family=%s sampled=%d of=%d", family, len(bins), len(cs))
	for _, p := range []int64{5, 12} {
		for _, v := range []string{"reach", "trial"} {
			value := map[string]map[lr30Key]float64{"reach": reach, "trial": sparse}[v]
			mask, charged := lr30Select(cs, value, base*p/100)
			if len(mask) == 0 {
				continue
			}
			label := fmt.Sprintf("joint-sparse-%s-%d", v, p)
			data := lr30Build(t, family, label, wire, qs, false, mask)
			if data.ok {
				t.Logf("LR30POLICY family=%s lane=%s pct=%d selected=%d nominal=%d budget=%d allocatedDelta=%d", family, label, p, len(mask), charged, base*p/100, data.footprint-model.footprint)
			}
		}
	}
}
