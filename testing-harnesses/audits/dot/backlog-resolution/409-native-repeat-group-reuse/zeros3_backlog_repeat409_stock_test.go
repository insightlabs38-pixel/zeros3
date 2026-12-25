package main

import "math"

func repeatGroup409Stock(costs []map[uint64]float64, dead, size []int64, fixed []bool) (in []bool, gain []float64) {
	in, gain = make([]bool, len(costs)), make([]float64, len(costs))
	n := 0
	for i := range in {
		in[i], n = true, n+b2i(!fixed[i])
	}
	for n > 0 {
		// For each segment the largest and second largest cost, and who holds the largest: a segment's whole cost but
		// the largest is saved, so a pack adds its own cost, or the second largest if it holds the largest.
		type top struct {
			a, b float64
			who  int
		}
		tops := map[uint64]top{}
		var saved, freed, read float64
		for i, m := range costs {
			if !in[i] {
				continue
			}
			for h, c := range m {
				t, ok := tops[h]
				switch {
				case !ok:
					t = top{c, 0, i}
				case c > t.a:
					t = top{c, t.a, i}
				default:
					t.b = max(t.b, c)
				}
				if ok {
					saved += min(c, tops[h].a)
				}
				tops[h] = t
			}
		}
		worst, least := -1, math.MaxFloat64
		for i, m := range costs {
			if !in[i] {
				continue
			}
			gain[i] = float64(dead[i])
			for h, c := range m {
				if t := tops[h]; t.who == i {
					gain[i] += t.b
				} else {
					gain[i] += c
				}
			}
			if fixed[i] {
				continue
			}
			freed, read = freed+float64(dead[i]), read+float64(size[i])
			if r := gain[i] / float64(size[i]); r < least {
				worst, least = i, r
			}
		}
		if least >= sketchMinGain && saved+freed >= archiveMinBenefit*read && saved >= sketchMinRepeats*read {
			break
		}
		in[worst], n = false, n-1
	}
	return in, gain
}
