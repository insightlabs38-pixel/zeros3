package main

import "math"

// Minimize source bytes first, then number of switch transitions. This is
// exact tie-breaking, NOT a general cardinality-constrained closure solver.
// If the unweighted objective improvement cannot fit, leave baseline intact.
func (p lr39Problem) fewest(signed bool, scans, transitions int64) (lr39Answer, error) {
	scale := int64(len(p.switchCost) + 1)
	if scale <= 0 || transitions < 0 {
		return lr39Answer{}, lr39Range
	}
	q := lr39Problem{switchCost: make([]int64, len(p.switchCost)), terms: append([]lr39Term(nil), p.terms...)}
	for i, c := range p.switchCost {
		if c < (math.MinInt64+1)/scale || c > (math.MaxInt64-1)/scale {
			return lr39Answer{}, lr39Range
		}
		q.switchCost[i] = c*scale + 1
	}
	for i, t := range q.terms {
		if t.bytes < 0 || t.bytes > math.MaxInt64/scale {
			return lr39Answer{}, lr39Range
		}
		q.terms[i].bytes = t.bytes * scale
	}
	a, err := q.solve(signed, scans)
	if err != nil {
		return a, err
	}
	count := int64(0)
	for _, x := range a.switches {
		if x {
			count++
		}
	}
	if count > transitions/2 {
		a.switches = nil
		a.delta = 0
		return a, lr39Work
	}
	a.delta = p.cost(a.switches) - p.cost(make([]bool, len(a.switches)))
	return a, nil
}
